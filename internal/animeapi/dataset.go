package animeapi

import (
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/MunifTanjim/stremthru/internal/anilist"
	"github.com/MunifTanjim/stremthru/internal/anime"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/imdb_title"
	"github.com/MunifTanjim/stremthru/internal/kitsu"
	"github.com/MunifTanjim/stremthru/internal/util"
)

type Mapping struct {
	Title            string `json:"title"`
	AniDB            int    `json:"anidb"`
	AniList          int    `json:"anilist"`
	AnimeNewsNetwork string `json:"animenewsnetwork"`
	AnimePlanet      string `json:"animeplanet"`
	AniSearch        int    `json:"anisearch"`
	Annict           int    `json:"annict"`
	Hikka            int    `json:"hikka"`
	IMDB             string `json:"imdb"`
	Kaize            string `json:"kaize"`
	KaizeId          int    `json:"kaize_id"`
	Kitsu            int    `json:"kitsu"`
	LetterboxdLId    string `json:"letterboxd_lid"`
	LiveChart        int    `json:"livechart"`
	MyAnimeList      int    `json:"myanimelist"`
	Nautiljon        string `json:"nautiljon"`
	NautiljonId      int    `json:"nautiljon_id"`
	Notify           string `json:"notify"`
	Otakotaku        int    `json:"otakotaku"`
	Shikimori        int    `json:"shikimori"`
	Shoboi           int    `json:"shoboi"`
	Silveryasha      int    `json:"silveryasha"`
	Simkl            int    `json:"simkl"`
	TMDB             int    `json:"themoviedb"`
	TMDBType         string `json:"themoviedb_type"` // movie / tv
	TMDBSeasonId     int    `json:"themoviedb_season_id"`
	TVDB             int    `json:"thetvdb"`
	TVDBSeasonId     int    `json:"thetvdb_season_id"`
	Trakt            int    `json:"trakt"`
	TraktType        string `json:"trakt_type"` // movies / shows
	TraktSeason      int    `json:"trakt_season"`
}

func parseIntId(input string) int {
	if input == "" {
		return 0
	}
	output, err := strconv.Atoi(input)
	if err != nil {
		return 0
	}
	return output
}

func parseStringId(input string) string {
	if input == "unknown" {
		return ""
	}
	return input
}

func SyncDataset() error {
	Kitsu := kitsu.GetSystemKitsu()

	ds := util.NewTSVDataset(&util.TSVDatasetConfig[Mapping]{
		NoDiff: strings.HasPrefix(config.Version, "0.90") || strings.HasPrefix(config.Version, "0.91"),
		DatasetConfig: util.DatasetConfig{
			DownloadDir: path.Join(config.DataDir, "animeapi"),
			URL:         "https://raw.githubusercontent.com/nattadasu/animeApi/refs/heads/v3/database/animeapi.tsv",
			Log:         datasetLog,
			// animeapi.my.id/updated is gone (402 DEPLOYMENT_DISABLED), so refresh
			// daily like anime-lists instead of asking when the dataset changed.
			IsStale: func(t time.Time) bool {
				return t.Before(time.Now().Add(-24 * time.Hour))
			},
		},
		HasHeaders: true,
		IsValidHeaders: func(headers []string) bool {
			return slices.Equal(headers, []string{
				"title",
				"anidb",
				"anilist",
				"animenewsnetwork",
				"animeplanet",
				"anisearch",
				"annict",
				"hikka",
				"imdb",
				"kaize",
				"kaize_id",
				"kitsu",
				"letterboxd_lid",
				"letterboxd_slug",
				"letterboxd_uid",
				"livechart",
				"myanimelist",
				"nautiljon",
				"nautiljon_id",
				"notify",
				"otakotaku",
				"shikimori",
				"shoboi",
				"silveryasha",
				"simkl",
				"themoviedb",
				"themoviedb_season_id",
				"themoviedb_type",
				"thetvdb",
				"thetvdb_season_id",
				"trakt",
				"trakt_may_invalid",
				"trakt_season",
				"trakt_season_id",
				"trakt_slug",
				"trakt_type",
			})
		},
		GetRowKey: func(row []string) string {
			return row[0]
		},
		ParseRow: func(row []string) (*Mapping, error) {
			m := Mapping{
				Title:            row[0],
				AniDB:            parseIntId(row[1]),
				AniList:          parseIntId(row[2]),
				AnimeNewsNetwork: parseStringId(row[3]),
				AnimePlanet:      parseStringId(row[4]),
				AniSearch:        parseIntId(row[5]),
				Annict:           parseIntId(row[6]),
				Hikka:            parseIntId(row[7]),
				IMDB:             parseStringId(row[8]),
				Kaize:            parseStringId(row[9]),
				KaizeId:          parseIntId(row[10]),
				Kitsu:            parseIntId(row[11]),
				LetterboxdLId:    parseStringId(row[12]),
				LiveChart:        parseIntId(row[15]),
				MyAnimeList:      parseIntId(row[16]),
				Nautiljon:        parseStringId(row[17]),
				NautiljonId:      parseIntId(row[18]),
				Notify:           parseStringId(row[19]),
				Otakotaku:        parseIntId(row[20]),
				Shikimori:        parseIntId(row[21]),
				Shoboi:           parseIntId(row[22]),
				Silveryasha:      parseIntId(row[23]),
				Simkl:            parseIntId(row[24]),
				TMDB:             parseIntId(row[25]),
				TMDBSeasonId:     parseIntId(row[26]),
				TMDBType:         parseStringId(row[27]),
				TVDB:             parseIntId(row[28]),
				TVDBSeasonId:     parseIntId(row[29]),
				Trakt:            parseIntId(row[30]),
				TraktType:        parseStringId(row[35]),
				TraktSeason:      parseIntId(row[32]),
			}

			if traktSeasonMayInvalid := row[30] == "true"; traktSeasonMayInvalid {
				m.TraktSeason = 0
			}
			return &m, nil
		},
		Writer: util.NewDatasetWriter(util.DatasetWriterConfig[Mapping]{
			BatchSize: 500,
			Log:       datasetLog,
			Upsert: func(items []Mapping) error {
				typeByAnilistId := map[int]anime.AnimeIdMapType{}
				typeByIMDBId := map[string]anime.AnimeIdMapType{}
				typeByTraktId := map[int]anime.AnimeIdMapType{}
				typeByTMDBId := map[int]anime.AnimeIdMapType{}
				typeByKitsuId := map[int]anime.AnimeIdMapType{}
				anilistIdsMissingType := []int{}
				kitsuIdsMissingTypes := []int{}
				imdbIdsMissingType := []string{}
				for i := range items {
					item := &items[i]
					if item.TraktType == "movies" {
						typeByTraktId[item.Trakt] = anime.AnimeIdMapTypeMovie
					} else if item.TraktType == "shows" {
						typeByTraktId[item.Trakt] = anime.AnimeIdMapTypeTV
					} else if item.TMDBType == "movie" {
						typeByTMDBId[item.TMDB] = anime.AnimeIdMapTypeMovie
					} else if item.TMDBType == "tv" {
						typeByTMDBId[item.TMDB] = anime.AnimeIdMapTypeTV
					} else if item.AniList != 0 {
						anilistIdsMissingType = append(anilistIdsMissingType, item.AniList)
					} else if Kitsu != nil && item.Kitsu != 0 {
						kitsuIdsMissingTypes = append(kitsuIdsMissingTypes, item.Kitsu)
					} else if item.IMDB != "" {
						imdbIdsMissingType = append(imdbIdsMissingType, item.IMDB)
					}
				}

				if byAnilistId, err := anime.GetTypeByAnilistIds(anilistIdsMissingType); err == nil {
					if count := len(byAnilistId); count > 0 {
						datasetLog.Debug("found anime type by anilist ids", "count", count)
						maps.Copy(typeByAnilistId, byAnilistId)
						anilistIdsMissingType = slices.DeleteFunc(anilistIdsMissingType, func(id int) bool {
							t, ok := byAnilistId[id]
							return ok && t != ""
						})
					}
				}
				if infos, err := anilist.FetchAnimeMediaFormatInfo(anilistIdsMissingType); err == nil {
					if count := len(infos); count > 0 {
						datasetLog.Debug("fetched anime media format from anilist", "count", count)
						for i := range infos {
							info := &infos[i]
							typeByAnilistId[info.Id] = anime.AnimeIdMapType(info.Format)
						}
					}
				} else {
					datasetLog.Error("failed to fetch anime media format from anilist", "error", err, "count", len(anilistIdsMissingType))
				}

				if Kitsu != nil {
					if byKitsuId, err := anime.GetTypeByKitsuIds(kitsuIdsMissingTypes); err == nil {
						if count := len(byKitsuId); count > 0 {
							datasetLog.Debug("found anime type by kitsu ids", "count", count)
							maps.Copy(typeByKitsuId, byKitsuId)
							kitsuIdsMissingTypes = slices.DeleteFunc(kitsuIdsMissingTypes, func(id int) bool {
								t, ok := byKitsuId[id]
								return ok && t != ""
							})
						}
					}
					if byKitsuId, err := Kitsu.GetAnimeTypeByIds(&kitsu.GetAnimeTypeByIdsParams{
						Ids: kitsuIdsMissingTypes,
					}); err == nil {
						if count := len(byKitsuId.Data); count > 0 {
							datasetLog.Debug("fetched anime type from kitsu", "count", count)
							for id, animeType := range byKitsuId.Data {
								switch animeType {
								case kitsu.AnimeSubtypeMovie:
									typeByKitsuId[id] = anime.AnimeIdMapTypeMovie
								case kitsu.AnimeSubtypeMusic:
									typeByKitsuId[id] = anime.AnimeIdMapTypeMusic
								case kitsu.AnimeSubtypeONA:
									typeByKitsuId[id] = anime.AnimeIdMapTypeONA
								case kitsu.AnimeSubtypeOVA:
									typeByKitsuId[id] = anime.AnimeIdMapTypeOVA
								case kitsu.AnimeSubtypeSpecial:
									typeByKitsuId[id] = anime.AnimeIdMapTypeSpecial
								case kitsu.AnimeSubtypeTV:
									typeByKitsuId[id] = anime.AnimeIdMapTypeTV
								}
							}
						}
					} else {
						datasetLog.Error("failed to fetch anime type from kitsu", "error", err, "count", len(kitsuIdsMissingTypes))
					}
				}

				if typeMap, err := imdb_title.GetTypeByIds(imdbIdsMissingType); err == nil {
					if count := len(typeMap); count > 0 {
						datasetLog.Debug("found type for IMDB titles", "count", len(typeMap))
						for imdbId, t := range typeMap {
							if t.IsMovie() {
								typeByIMDBId[imdbId] = anime.AnimeIdMapTypeMovie
							} else if t.IsShow() {
								typeByIMDBId[imdbId] = anime.AnimeIdMapTypeTV
							}
						}
					}
				} else {
					datasetLog.Error("failed to fetch IMDB title types", "error", err, "count", len(imdbIdsMissingType))
				}

				idMapsByAnchor := map[string][]anime.AnimeIdMap{}
				for i := range items {
					item := &items[i]
					anchorColumn := ""
					if item.AniList != 0 {
						anchorColumn = anime.IdMapColumn.AniList
					} else if item.MyAnimeList != 0 {
						anchorColumn = anime.IdMapColumn.MAL
					} else if item.Kitsu != 0 {
						anchorColumn = anime.IdMapColumn.Kitsu
					} else if item.AniDB != 0 {
						anchorColumn = anime.IdMapColumn.AniDB
					} else if item.AniSearch != 0 {
						anchorColumn = anime.IdMapColumn.AniSearch
					} else if item.AnimePlanet != "" {
						anchorColumn = anime.IdMapColumn.AnimePlanet
					} else if item.LiveChart != 0 {
						anchorColumn = anime.IdMapColumn.LiveChart
					} else if item.Notify != "" {
						anchorColumn = anime.IdMapColumn.NotifyMoe
					}
					idMap := anime.AnimeIdMap{
						Type:         "",
						AniList:      strconv.Itoa(item.AniList),
						AniDB:        strconv.Itoa(item.AniDB),
						AniSearch:    strconv.Itoa(item.AniSearch),
						AnimePlanet:  item.AnimePlanet,
						IMDB:         item.IMDB,
						Kitsu:        strconv.Itoa(item.Kitsu),
						Letterboxd:   item.LetterboxdLId,
						LiveChart:    strconv.Itoa(item.LiveChart),
						MAL:          strconv.Itoa(item.MyAnimeList),
						NotifyMoe:    item.Notify,
						TMDB:         strconv.Itoa(item.TMDB),
						TMDBSeasonId: item.TMDBSeasonId,
						TVDB:         strconv.Itoa(item.TVDB),
						TVDBSeasonId: item.TVDBSeasonId,
						Trakt:        strconv.Itoa(item.Trakt),
						TraktSeason:  item.TraktSeason,
					}
					if t, found := typeByTMDBId[item.TMDB]; found {
						idMap.Type = t
					} else if t, found := typeByTraktId[item.Trakt]; found {
						idMap.Type = t
					} else if t, found := typeByAnilistId[item.AniList]; found {
						idMap.Type = t
					} else if t, found := typeByKitsuId[item.Kitsu]; found {
						idMap.Type = t
					} else if t, found := typeByIMDBId[item.IMDB]; found {
						idMap.Type = t
					}
					idMapsByAnchor[anchorColumn] = append(idMapsByAnchor[anchorColumn], idMap)
				}

				for anchorColumn, idMaps := range idMapsByAnchor {
					if anchorColumn == "" {
						datasetLog.Warn("skipping id maps with no anchor column", "count", len(idMaps))
						continue
					}
					err := anime.BulkRecordIdMaps(idMaps, anchorColumn)
					if err != nil {
						datasetLog.Error("failed to record id maps", "error", err, "anchor_column", anchorColumn, "count", len(idMaps))
						continue
					}
					datasetLog.Info("synced id maps", "anchor_column", anchorColumn, "count", len(idMaps))
				}
				return nil
			},
			SleepDuration: 200 * time.Millisecond,
		}),
	})

	if err := ds.Process(); err != nil {
		return err
	}

	return nil
}
