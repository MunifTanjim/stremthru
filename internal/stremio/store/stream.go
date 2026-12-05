package stremio_store

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/MunifTanjim/go-ptt"
	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/anidb"
	"github.com/MunifTanjim/stremthru/internal/anime"
	"github.com/MunifTanjim/stremthru/internal/config"
	logger "github.com/MunifTanjim/stremthru/internal/logger/log"
	"github.com/MunifTanjim/stremthru/internal/server"
	"github.com/MunifTanjim/stremthru/internal/shared"
	stremio_transformer "github.com/MunifTanjim/stremthru/internal/stremio/transformer"
	"github.com/MunifTanjim/stremthru/internal/torrent_stream"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/MunifTanjim/stremthru/stremio"
)

var sampleFileRegex = regexp.MustCompile(`(?i)\bsample\b`)

var streamTemplate = func() *stremio_transformer.StreamTemplate {
	tmplBlob := stremio_transformer.StreamTemplateDefault.Blob
	tmplBlob.Description = "✏️ {{.Title}}\n" + tmplBlob.Description
	tmpl := tmplBlob.MustParse()
	return tmpl
}()

type StreamFileMatcher struct {
	MagnetId       string
	FileLink       string
	FileName       string
	UseLargestFile bool
	Episode        int
	Season         int
	AniDBId        string
	EpisodeMaps    *anidb.AniDBTVDBEpisodeMapsResult

	IdR        *ParsedId
	IdPrefix   string
	Store      store.Store
	StoreToken string
	ClientIP   string
}

func handleStream(w http.ResponseWriter, r *http.Request) {
	if !IsMethod(r, http.MethodGet) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	ud, err := getUserData(r)
	if err != nil {
		SendError(w, r, err)
		return
	}

	log := server.GetReqCtx(r).Log

	videoIdWithLink := getId(r)
	contentType := r.PathValue("contentType")
	isStremThruStoreId := isStoreId(videoIdWithLink)
	isImdbId := strings.HasPrefix(videoIdWithLink, "tt")
	isKitsuId := strings.HasPrefix(videoIdWithLink, "kitsu:")
	isMALId := strings.HasPrefix(videoIdWithLink, "mal:")
	isAnime := isKitsuId || isMALId

	if isStremThruStoreId {
		if contentType != ContentTypeOther {
			shared.ErrorBadRequest(r, "unsupported type: "+contentType).Send(w, r)
			return
		}
	} else if isImdbId {
		if contentType != string(stremio.ContentTypeMovie) && contentType != string(stremio.ContentTypeSeries) {
			shared.ErrorBadRequest(r, "unsupported type: "+contentType).Send(w, r)
			return
		}
	} else if isAnime {
		if contentType != string(stremio.ContentTypeMovie) && contentType != string(stremio.ContentTypeSeries) && contentType != "anime" {
			shared.ErrorBadRequest(r, "unsupported type: "+contentType).Send(w, r)
			return
		}
	} else {
		shared.ErrorBadRequest(r, "unsupported id: "+videoIdWithLink).Send(w, r)
		return
	}

	res := stremio.StreamHandlerResponse{
		Streams: []stremio.Stream{},
	}

	eud := ud.GetEncoded()

	var meta *stremio.Meta
	season, episode := -1, -1

	matchers := []StreamFileMatcher{}

	if isStremThruStoreId {
		idr, err := parseId(videoIdWithLink)
		if err != nil {
			SendError(w, r, err)
			return
		}

		if strings.HasPrefix(videoIdWithLink, getWebDLsMetaId(idr.getStoreCode())) {
			SendResponse(w, r, 200, res)
			return
		}

		ctx, err := ud.GetRequestContext(r, idr)
		if err != nil || ctx.Store == nil {
			if err != nil {
				LogError(r, "failed to get request context", err)
			}
			shared.ErrorBadRequest(r, "").Send(w, r)
			return
		}

		videoId, link, name, err := getVideoIdAndData(videoIdWithLink, idr)
		if err != nil {
			LogError(r, "failed to parse link", err)
			SendError(w, r, err)
			return
		}

		idPrefix := getIdPrefix(idr.getStoreCode())

		matchers = append(matchers, StreamFileMatcher{
			MagnetId: videoId,
			FileLink: link,
			FileName: name,

			IdPrefix:   idPrefix,
			IdR:        idr,
			Store:      ctx.Store,
			StoreToken: ctx.StoreAuthToken,
			ClientIP:   ctx.ClientIP,
		})
	}

	if isImdbId {
		sType, sId := "", ""
		sType, sId, season, episode = parseStremId(videoIdWithLink)
		mres, err := fetchMeta(sType, sId, core.GetRequestIP(r), log)
		if err != nil {
			SendError(w, r, err)
			return
		}
		meta = &mres.Meta

		if meta.Name == "" {
			SendResponse(w, r, 200, res)
			return
		}

		var wg sync.WaitGroup

		idPrefixes := ud.getIdPrefixes()
		errs := make([]error, len(idPrefixes))
		matcherResults := make([][]StreamFileMatcher, len(idPrefixes))

		for idx, idPrefix := range idPrefixes {
			wg.Go(func() {

				idr, err := parseId(idPrefix)
				if err != nil {
					errs[idx] = err
					return
				}
				ctx, err := ud.GetRequestContext(r, idr)
				if err != nil || ctx.Store == nil {
					if err != nil {
						LogError(r, "failed to get request context", err)
					}
					errs[idx] = shared.ErrorBadRequest(r, "")
					return
				}

				items := getCatalogItems(ctx.Store, ctx.StoreAuthToken, ctx.ClientIP, idr, log)
				if meta.Name != "" {
					normalizer := util.NewStringNormalizer()
					normalizedName := normalizer.Normalize(meta.Name)
					filteredItems := []CachedCatalogItem{}
					for i := range items {
						item := &items[i]
						if util.FuzzyTokenSetRatioNormalized(normalizedName, normalizer.Normalize(item.Name)) > 90 {
							filteredItems = append(filteredItems, *item)
						}
					}
					items = filteredItems
				}

				for i := range items {
					item := &items[i]
					id := strings.TrimPrefix(item.Id, idPrefix)
					if sType == "series" {
						matcherResults[idx] = append(matcherResults[idx], StreamFileMatcher{
							MagnetId: id,
							Season:   season,
							Episode:  episode,

							IdPrefix:   idPrefix,
							IdR:        idr,
							Store:      ctx.Store,
							StoreToken: ctx.StoreAuthToken,
							ClientIP:   ctx.ClientIP,
						})
					} else {
						matcherResults[idx] = append(matcherResults[idx], StreamFileMatcher{
							MagnetId:       id,
							UseLargestFile: true,

							IdPrefix:   idPrefix,
							IdR:        idr,
							Store:      ctx.Store,
							StoreToken: ctx.StoreAuthToken,
							ClientIP:   ctx.ClientIP,
						})
					}
				}
			})
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				SendError(w, r, err)
				return
			}
		}
		for i := range matcherResults {
			matchers = append(matchers, matcherResults[i]...)
		}
	}

	if isAnime {
		var anidbId, episode, season string
		var err error

		if isKitsuId {
			kitsuId, kitsuEpisode, _ := strings.Cut(strings.TrimPrefix(videoIdWithLink, "kitsu:"), ":")
			anidbId, season, err = anime.GetAniDBIdByKitsuId(kitsuId)
			episode = kitsuEpisode
		} else if isMALId {
			malId, malEpisode, _ := strings.Cut(strings.TrimPrefix(videoIdWithLink, "mal:"), ":")
			anidbId, season, err = anime.GetAniDBIdByMALId(malId)
			episode = malEpisode
		}
		if err != nil {
			SendError(w, r, err)
			return
		}
		if anidbId == "" {
			SendResponse(w, r, 200, res)
			return
		}

		titles, err := anidb.GetTitlesByIds([]string{anidbId})
		if len(titles) == 0 {
			SendResponse(w, r, 200, res)
			return
		}

		tvdbEpisodeMaps, err := anidb.GetTVDBEpisodeMaps(anidbId, true)
		if err != nil {
			SendError(w, r, err)
			return
		}

		var wg sync.WaitGroup

		idPrefixes := ud.getIdPrefixes()
		errs := make([]error, len(idPrefixes))
		matcherResults := make([][]StreamFileMatcher, len(idPrefixes))

		for idx, idPrefix := range idPrefixes {
			wg.Go(func() {

				idr, err := parseId(idPrefix)
				if err != nil {
					errs[idx] = err
					return
				}
				ctx, err := ud.GetRequestContext(r, idr)
				if err != nil || ctx.Store == nil {
					if err != nil {
						LogError(r, "failed to get request context", err)
					}
					errs[idx] = shared.ErrorBadRequest(r, "")
					return
				}

				items := getCatalogItems(ctx.Store, ctx.StoreAuthToken, ctx.ClientIP, idr, log)

				addedItemIdx := map[int]struct{}{}
				filteredItems := []CachedCatalogItem{}
				normalizer := util.NewStringNormalizer()
				normalizedItemNames := make([]string, len(items))
				for i := range items {
					normalizedItemNames[i] = normalizer.Normalize(items[i].Name)
				}
				for i := range titles {
					normalizedTitle := normalizer.Normalize(titles[i].Value)
					for i := range items {
						if _, added := addedItemIdx[i]; added {
							continue
						}
						if util.FuzzyTokenSetRatioNormalized(normalizedTitle, normalizedItemNames[i]) > 90 {
							filteredItems = append(filteredItems, items[i])
							addedItemIdx[i] = struct{}{}
						}
					}
				}
				items = filteredItems

				for i := range items {
					item := &items[i]
					id := strings.TrimPrefix(item.Id, idPrefix)
					matcherResults[idx] = append(matcherResults[idx], StreamFileMatcher{
						MagnetId:    id,
						Season:      util.SafeParseInt(season, -1),
						Episode:     util.SafeParseInt(episode, -1),
						AniDBId:     anidbId,
						EpisodeMaps: tvdbEpisodeMaps,

						IdPrefix:   idPrefix,
						IdR:        idr,
						Store:      ctx.Store,
						StoreToken: ctx.StoreAuthToken,
						ClientIP:   ctx.ClientIP,
					})
				}
			})
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				SendError(w, r, err)
				return
			}
		}
		for i := range matcherResults {
			matchers = append(matchers, matcherResults[i]...)
		}
	}

	streams, errs := resolveMatcherStreams(matcherStreamsParams{
		clientIP:           core.GetRequestIP(r),
		log:                log,
		streamBaseUrl:      ExtractRequestBaseURL(r).JoinPath("/stremio/store/" + eud + "/_/strem/"),
		isAnime:            isAnime,
		isStremThruStoreId: isStremThruStoreId,
		meta:               meta,
		season:             season,
		episode:            episode,
		getContentInfo: func(m *StreamFileMatcher) (*contentInfo, error) {
			return getStoreContentInfo(m.Store, m.StoreToken, m.MagnetId, m.ClientIP, m.IdR)
		},
	}, matchers)

	if err := errors.Join(errs...); err != nil {
		log.Error("failed to get stream", "error", err)
	}

	for i := range streams {
		if streams[i] != nil {
			res.Streams = append(res.Streams, *streams[i])
		}
	}

	SendResponse(w, r, 200, res)
}

type matcherStreamsParams struct {
	clientIP           string
	log                *logger.Logger
	streamBaseUrl      *url.URL
	isAnime            bool
	isStremThruStoreId bool
	meta               *stremio.Meta
	season             int
	episode            int
	getContentInfo     func(m *StreamFileMatcher) (*contentInfo, error)
}

func resolveMatcherStreams(p matcherStreamsParams, matchers []StreamFileMatcher) ([]*stremio.Stream, []error) {
	log := p.log
	isAnime, isStremThruStoreId := p.isAnime, p.isStremThruStoreId
	streamBaseUrl := p.streamBaseUrl

	var wg sync.WaitGroup
	errs := make([]error, len(matchers))
	streams := make([]*stremio.Stream, len(matchers))
	for i, matcher := range matchers {
		wg.Go(func() {
			// each matcher resolves its own meta/season/episode
			meta, season, episode := p.meta, p.season, p.episode
			cInfo, err := p.getContentInfo(&matcher)
			if err != nil {
				errs[i] = err
				return
			}

			if !isAnime && !matcher.IdR.isUsenet && !matcher.IdR.isWebDL && meta == nil {
				stremIdByHash, err := torrent_stream.GetStremIdByHashes([]string{cInfo.Hash})
				if err != nil {
					log.Error("failed to get strem id by hashes", "error", err)
				}
				if stremId := stremIdByHash.Get(cInfo.Hash); stremId != "" {
					sType, sId, sSeason, sEpisode := parseStremId(stremId)
					if !isStremThruStoreId {
						season, episode = sSeason, sEpisode
					}
					if mRes, err := fetchMeta(sType, sId, p.clientIP, log); err == nil {
						meta = &mRes.Meta
					} else {
						log.Error("failed to fetch meta", "error", err)
					}
				}
			}

			tpttr, err := util.ParseTorrentTitle(cInfo.Name)
			if err != nil {
				pttLog.Warn("failed to parse", "error", err, "title", cInfo.Name)
			}
			tSeason, tEpisode := -1, -1
			if len(tpttr.Seasons) == 1 {
				tSeason = tpttr.Seasons[0]
			}
			if len(tpttr.Episodes) == 1 {
				tEpisode = tpttr.Episodes[0]
			}

			var pttr *ptt.Result
			var file *store.MagnetFile

			for i := range cInfo.Files {
				f := &cInfo.Files[i]
				if !core.HasVideoExtension(f.Name) {
					continue
				}

				if matcher.FileLink != "" && matcher.FileLink == f.Link {
					file = f
					break
				} else if matcher.FileName != "" && matcher.FileName == f.Name {
					file = f
					break
				} else if matcher.Episode > 0 {
					if isAnime {
						if r, err := util.ParseTorrentTitle(f.Name); err == nil {
							pttr = r
							fSeason, fEpisode := tSeason, tEpisode
							if len(r.Seasons) > 0 {
								fSeason = r.Seasons[0]
							} else if tSeason != -1 {
								r.Seasons = append(r.Seasons, tSeason)
							}
							if len(r.Episodes) > 0 {
								fEpisode = r.Episodes[0]
							} else if tEpisode != -1 {
								r.Episodes = append(r.Episodes, tEpisode)
							}
							targetEpisode := matcher.Episode
							if matcher.EpisodeMaps.HasJoinedTVSeasons() {
								tvdbMap := matcher.EpisodeMaps.GetByAniDBId(matcher.AniDBId)
								if tvdbMap != nil && tvdbMap.Part > 0 {
									for i := range tvdbMap.TVDBEpisodeMaps {
										if tvdbMap.TVDBEpisodeMaps[i].TVDBSeason == matcher.Season {
											offset := tvdbMap.TVDBEpisodeMaps[i].Offset
											if offset > 0 {
												targetEpisode += tvdbMap.TVDBEpisodeMaps[i].Offset
											}
											break
										}
									}
								}
							}
							if tSeason == -1 && fEpisode == targetEpisode {
								file = f
								season, episode = fSeason, fEpisode
								break
							} else if fSeason == matcher.Season && fEpisode == targetEpisode {
								file = f
								season, episode = fSeason, fEpisode
								break
							}
						} else {
							pttLog.Warn("failed to parse", "error", err, "title", f.Name)
						}
					} else {
						if r, err := util.ParseTorrentTitle(f.Name); err == nil {
							pttr = r
							fSeason, fEpisode := tSeason, tEpisode
							if len(r.Seasons) > 0 {
								fSeason = r.Seasons[0]
							} else if tSeason != -1 {
								r.Seasons = append(r.Seasons, tSeason)
							}
							if len(r.Episodes) > 0 {
								fEpisode = r.Episodes[0]
							} else if tEpisode != -1 {
								r.Episodes = append(r.Episodes, tEpisode)
							}
							if fSeason == matcher.Season && fEpisode == matcher.Episode {
								file = f
								season, episode = fSeason, fEpisode
								if !sampleFileRegex.MatchString(f.GetName()) {
									break
								}
							}
						} else {
							pttLog.Warn("failed to parse", "error", err, "title", f.Name)
						}
					}
					pttr = nil
				} else if matcher.UseLargestFile {
					if file == nil || file.Size < f.Size {
						file = f
					}
				}
			}

			if file == nil {
				return
			}

			streamId := matcher.IdPrefix + matcher.MagnetId + "::" + file.Link
			streamUrl := streamBaseUrl.JoinPath(url.PathEscape(streamId), "/")
			if file.Name != "" {
				streamUrl = streamUrl.JoinPath(url.PathEscape(file.Name))
			}
			stream := stremio.Stream{
				URL:  streamUrl.String(),
				Name: file.Name,
				BehaviorHints: &stremio.StreamBehaviorHints{
					Filename:  file.Name,
					VideoSize: file.Size,
					VideoHash: file.VideoHash,
				},
			}
			if cInfo.Hash != "" {
				stream.BehaviorHints.BingeGroup = matcher.IdPrefix + cInfo.Hash
			}
			if pttr == nil {
				if r, err := util.ParseTorrentTitle(file.Name); err == nil {
					pttr = r
					if len(pttr.Seasons) > 0 {
						season = pttr.Seasons[0]
					} else {
						season = tSeason
					}
					if len(pttr.Episodes) > 0 {
						episode = pttr.Episodes[0]
					} else {
						episode = tEpisode
					}
				} else {
					pttLog.Warn("failed to parse", "error", err, "title", file.Name)
				}
			}
			if pttr != nil {
				if tpttr.Error() == nil {
					if pttr.Resolution == "" {
						pttr.Resolution = tpttr.Resolution
					}
					if pttr.Quality == "" {
						pttr.Quality = tpttr.Quality
					}
					if pttr.Codec == "" {
						pttr.Codec = tpttr.Codec
					}
					if len(pttr.HDR) == 0 {
						pttr.HDR = tpttr.HDR
					}
					if len(pttr.Audio) == 0 {
						pttr.Audio = tpttr.Audio
					}
					if len(pttr.Channels) == 0 {
						pttr.Channels = tpttr.Channels
					}
					if pttr.Group == "" {
						pttr.Group = tpttr.Group
					}
				}
				pttr.Size = util.ToSize(file.Size)
				if meta != nil && season != -1 && episode != -1 {
					for i := range meta.Videos {
						video := &meta.Videos[i]
						if video.Season.Equal(season) && video.Episode.Equal(episode) {
							pttr.Title = video.Name
							break
						}
					}
				}
				storeName := matcher.Store.GetName()
				data := &stremio_transformer.StreamExtractorResult{
					Result: pttr,
					File: stremio_transformer.StreamExtractorResultFile{
						Name: file.Name,
						Idx:  file.Idx,
						Size: pttr.Size,
					},
					Raw: stremio_transformer.StreamExtractorResultRaw{
						Name: stream.Name,
					},
					Store: stremio_transformer.StreamExtractorResultStore{
						Code:      strings.ToUpper(string(storeName.Code())),
						Name:      string(storeName),
						IsCached:  true,
						IsProxied: matcher.IdR.isST && config.StoreContentProxy.IsEnabled(string(storeName)),
					},
				}
				if !matcher.IdR.isUsenet && !matcher.IdR.isWebDL {
					stremio_transformer.ApplyMediaInfo(data, torrent_stream.GetMediaInfo(cInfo.Hash, file.Path))
				}
				if matcher.IdR.isUsenet {
					data.Addon.Name = "Usenet Store"
					data.Kind = stremio_transformer.StreamExtractorResultKindNewz
				} else if matcher.IdR.isWebDL {
					data.Addon.Name = "WebDL Store"
				} else {
					data.Addon.Name = "Store"
					data.IsPrivate = cInfo.Private
					data.Kind = stremio_transformer.StreamExtractorResultKindTorz
				}
				if _, err := streamTemplate.Execute(&stream, data); err != nil {
					log.Error("failed to execute stream template", "error", err)
				}
			}

			streams[i] = &stream
		})
	}
	wg.Wait()

	return streams, errs
}
