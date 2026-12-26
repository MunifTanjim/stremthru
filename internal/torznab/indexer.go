package torznab

import (
	"cmp"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/MunifTanjim/stremthru/internal/buddy"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/imdb_title"
	"github.com/MunifTanjim/stremthru/internal/imdb_torrent"
	"github.com/MunifTanjim/stremthru/internal/torrent_info"
	torznab_indexer_syncinfo "github.com/MunifTanjim/stremthru/internal/torznab/indexer/syncinfo"
	"github.com/MunifTanjim/stremthru/internal/torznab/jackett"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/internal/znab"
)

type Indexer interface {
	Info() znab.Info
	Search(query Query) ([]FeedItem, error)
	Download(urlStr string) (io.ReadCloser, http.Header, error)
	Capabilities() znab.Caps
}

type stremThruIndexer struct {
	info znab.Info
	caps znab.Caps
}

func (sti stremThruIndexer) Info() znab.Info {
	return sti.info
}

var lastMappedIMDBIdCached struct {
	imdbId  string
	staleAt time.Time
}

func toFeedItem(tInfo torrent_info.TorrentInfo, imdbId string) FeedItem {
	var category Category
	switch tInfo.Category {
	case torrent_info.TorrentInfoCategoryMovie:
		category = CategoryMovies
	case torrent_info.TorrentInfoCategorySeries:
		category = CategoryTV
	case torrent_info.TorrentInfoCategoryXXX:
		category = CategoryXXX
	default:
		category = CategoryOther
	}
	audio := strings.Join(tInfo.Audio, ", ")
	if len(tInfo.Channels) > 0 {
		audio += " | " + strings.Join(tInfo.Channels, ", ")
	}
	return FeedItem{
		Audio:       audio,
		Category:    category,
		Codec:       tInfo.Codec,
		Group:       tInfo.Group,
		IMDB:        imdbId,
		InfoHash:    tInfo.Hash,
		Language:    strings.Join(tInfo.Languages, ", "),
		Leechers:    tInfo.Leechers,
		PublishDate: tInfo.CreatedAt.Time,
		Resolution:  tInfo.Resolution,
		Seeders:     tInfo.Seeders,
		Site:        tInfo.Site,
		Size:        tInfo.Size,
		Title:       tInfo.TorrentTitle,
		Year:        tInfo.Year,
		IndexerName: jackett.GetIndexerName(tInfo.Indexer),
	}
}

// parseTorrentInfos parses rows that were never parsed, or whose title
// changed after the last parse. Rows marked for reparse after a parser upgrade
// have an empty parser input and keep their old parsed fields, so they are
// skipped. The database is not updated.
func parseTorrentInfos(tInfos []torrent_info.TorrentInfo) {
	for i := range tInfos {
		tInfo := &tInfos[i]
		if tInfo.ParserVersion == 0 || (tInfo.ParserInput != "" && !tInfo.IsParsed()) {
			if err := tInfo.Parse(); err != nil {
				log.Debug("failed to parse torrent title", "error", err, "title", tInfo.TorrentTitle)
			}
		}
	}
}

// buildFeedItems orders the torrents and applies offset and limit. The order
// keeps the imdb id order and is stable inside each imdb id, so offset and
// limit page reliably. For season-only queries, packs for the requested season
// go first, then its episodes, then torrents for other seasons, so that season
// packs do not fall past the limit.
func buildFeedItems(tInfos []torrent_info.TorrentInfo, imdbIds []string, imdbIDByHash map[string]string, q Query) []FeedItem {
	season := util.SafeParseInt(q.Season, -1)
	hasSeason := q.Ep == "" && season >= 0

	if hasSeason {
		parseTorrentInfos(tInfos)
	}

	imdbRankById := make(map[string]int, len(imdbIds))
	for i, imdbId := range imdbIds {
		imdbRankById[imdbId] = i
	}
	seasonRank := func(tInfo torrent_info.TorrentInfo) int {
		if !hasSeason {
			return 0
		}
		if len(tInfo.Seasons) > 0 && !slices.Contains(tInfo.Seasons, season) {
			return 2
		}
		if len(tInfo.Episodes) > 0 {
			return 1
		}
		return 0
	}
	slices.SortFunc(tInfos, func(a, b torrent_info.TorrentInfo) int {
		if c := cmp.Compare(imdbRankById[imdbIDByHash[a.Hash]], imdbRankById[imdbIDByHash[b.Hash]]); c != 0 {
			return c
		}
		if c := cmp.Compare(seasonRank(a), seasonRank(b)); c != 0 {
			return c
		}
		if c := cmp.Compare(b.Seeders, a.Seeders); c != 0 {
			return c
		}
		return cmp.Compare(a.Hash, b.Hash)
	})

	if q.Offset > 0 {
		tInfos = tInfos[min(q.Offset, len(tInfos)):]
	}
	if q.Limit > 0 {
		tInfos = tInfos[:min(q.Limit, len(tInfos))]
	}

	if !hasSeason {
		parseTorrentInfos(tInfos)
	}

	items := make([]FeedItem, 0, len(tInfos))
	for _, tInfo := range tInfos {
		items = append(items, toFeedItem(tInfo, imdbIDByHash[tInfo.Hash]))
	}
	return items
}

func (sti stremThruIndexer) Search(q Query) ([]FeedItem, error) {
	imdbIds := []string{}

	if q.IMDBId == "" && q.Q == "" {
		if lastMappedIMDBIdCached.staleAt.Before(time.Now()) {
			imdbId, err := imdb_torrent.GetLastMappedIMDBId()
			if err != nil {
				return nil, err
			}
			lastMappedIMDBIdCached.imdbId = imdbId
			lastMappedIMDBIdCached.staleAt = time.Now().Add(30 * time.Minute)
		}
		if lastMappedIMDBIdCached.imdbId != "" {
			imdbIds = append(imdbIds, lastMappedIMDBIdCached.imdbId)
		}
	} else if q.IMDBId == "" && q.Q != "" {
		category := imdb_title.SearchTitleTypeUnknown
		hasMovieCat, hasTvCat := q.HasMovies(), q.HasTVShows()
		if hasMovieCat && !hasTvCat {
			category = imdb_title.SearchTitleTypeMovie
		} else if !hasMovieCat && hasTvCat {
			category = imdb_title.SearchTitleTypeShow
		}
		ids, err := imdb_title.SearchIds(q.Q, category, q.Year, false, 5)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			log.Debug("no imdb ids found for query", "q", q.Q)
		}
		imdbIds = append(imdbIds, ids...)
	} else {
		imdbIds = append(imdbIds, q.IMDBId)
	}

	if len(imdbIds) == 0 {
		return []FeedItem{}, nil
	}

	sidSuffix := ""
	if q.Season != "" {
		sidSuffix += ":" + q.Season
		if q.Ep != "" {
			sidSuffix += ":" + q.Ep
		}
	}

	var wg sync.WaitGroup
	for _, imdbId := range imdbIds {
		wg.Go(func() {
			torznab_indexer_syncinfo.QueueJob(imdbId + sidSuffix)
			if config.PeerFlag.Lazy {
				go buddy.PullTorrentsByStremId(imdbId, "")
			} else {
				buddy.PullTorrentsByStremId(imdbId, "")
			}
		})
	}
	wg.Wait()

	var mu sync.Mutex
	imdbIDByHash := map[string]string{}
	hashesByIMDBID := map[string][]string{}

	for _, imdbId := range imdbIds {
		wg.Go(func() {
			stremId := imdbId + sidSuffix
			hashes, err := torrent_info.ListHashesByStremId(stremId)
			if err != nil {
				log.Error("failed to list hashes by strem id", "error", err, "stremId", stremId)
				return
			}

			mu.Lock()
			defer mu.Unlock()
			for _, hash := range hashes {
				if _, exists := imdbIDByHash[hash]; !exists {
					imdbIDByHash[hash] = imdbId
					hashesByIMDBID[imdbId] = append(hashesByIMDBID[imdbId], hash)
				}
			}
		})
	}
	wg.Wait()

	allHashes := make([]string, 0, len(imdbIDByHash))
	for _, imdbID := range imdbIds {
		hashes := hashesByIMDBID[imdbID]
		allHashes = append(allHashes, hashes...)
	}

	tInfoByHash, err := torrent_info.GetByHashes(allHashes)
	if err != nil {
		return nil, err
	}

	tInfos := make([]torrent_info.TorrentInfo, 0, len(allHashes))
	for _, hash := range allHashes {
		tInfo, ok := tInfoByHash[hash]
		if !ok || tInfo.Private {
			continue
		}
		tInfos = append(tInfos, tInfo)
	}

	return buildFeedItems(tInfos, imdbIds, imdbIDByHash, q), nil
}

func (sti stremThruIndexer) Download(urlStr string) (io.ReadCloser, http.Header, error) {
	return nil, nil, nil
}

func (sti stremThruIndexer) Capabilities() znab.Caps {
	return sti.caps
}

var StremThruIndexer = stremThruIndexer{
	info: znab.Info{
		Title:       "StremThru",
		Description: "StremThru Torznab",
	},
	caps: znab.Caps{
		Server: &znab.CapsServer{
			Title:     "StremThru",
			Strapline: "StremThru Torznab",
			Image:     "https://emojiapi.dev/api/v1/sparkles/256.png",
			URL:       config.BaseURL.String(),
			Version:   "1.3",
		},
		Searching: &znab.CapsSearching{
			Search: &znab.CapsSearchingItem{
				Available:       true,
				SupportedParams: []string{"q"},
			},
			TVSearch: &znab.CapsSearchingItem{
				Available:       true,
				SupportedParams: []string{"q,imdbid,season,ep"},
			},
			MovieSearch: &znab.CapsSearchingItem{
				Available:       true,
				SupportedParams: []string{"q,imdbid"},
			},
		},
		Categories: []znab.CapsCategory{
			{
				Category: CategoryMovies,
			},
			{
				Category: CategoryTV,
			},
		},
	},
}
