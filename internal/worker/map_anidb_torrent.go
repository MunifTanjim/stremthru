package worker

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MunifTanjim/stremthru/internal/anidb"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/torrent_info"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/agnivade/levenshtein"
	fuzzy "github.com/paul-mannino/go-fuzzywuzzy"
)

type torrentMap struct {
	anidbId      string
	seasonType   anidb.TorrentSeasonType
	season       int
	episodeStart int
	episodeEnd   int
	episodes     []int
}

func sortAniDBTitles(titles anidb.AniDBTitles, tInfo torrent_info.TorrentInfo, tYear string) anidb.AniDBTitles {
	tTitle := strings.ToLower(tInfo.Title)
	tTorrentTitle := strings.ToLower(tInfo.TorrentTitle)
	if len(tInfo.ReleaseTypes) == 1 {
		releaseType := strings.ToLower(tInfo.ReleaseTypes[0])
		if !strings.Contains(tTorrentTitle, releaseType) {
			switch releaseType {
			case "ova":
				releaseType = "oav"
			case "oad":
				releaseType = "oda"
			default:
				releaseType = ""
			}
		}
		if releaseType != "" {
			tTitle += " " + releaseType
		}
	}

	// Precompute each title's edit distance once: an inline comparator would
	// recompute it (and re-lowercase) O(n log n) times.
	type sortItem struct {
		title anidb.AniDBTitle
		dist  int
	}
	items := make([]sortItem, len(titles))
	for i := range titles {
		items[i] = sortItem{
			title: titles[i],
			dist:  levenshtein.ComputeDistance(tTitle, strings.ToLower(titles[i].Value)),
		}
	}

	slices.SortStableFunc(items, func(a, b sortItem) int {
		if tYear != "" && a.title.Year != b.title.Year {
			if a.title.Year == tYear {
				return -1
			}
			if b.title.Year == tYear {
				return 1
			}
		}
		return a.dist - b.dist
	})

	for i := range items {
		titles[i] = items[i].title
	}

	return titles
}

// maxAniDBTitleMatchRatio cleanses tTitle once instead of per candidate;
// otherwise it mirrors fuzzy.UQRatio (cleanse both sides, then Ratio).
func maxAniDBTitleMatchRatio(tTitle string, titles anidb.AniDBTitles) int {
	titleMatchRatio := 0
	tTitleCleansed := fuzzy.Cleanse(tTitle, false)
	if tTitleCleansed == "" {
		return titleMatchRatio
	}
	for i := range titles {
		titleCleansed := fuzzy.Cleanse(titles[i].Value, false)
		if titleCleansed == "" {
			continue
		}
		titleMatchRatio = max(titleMatchRatio, fuzzy.Ratio(tTitleCleansed, titleCleansed))
		if titleMatchRatio >= 85 {
			break
		}
	}
	return titleMatchRatio
}

func prepareAniDBTorrentMaps(tvdbMaps *anidb.AniDBTVDBEpisodeMapsResult, titles anidb.AniDBTitles, tInfo torrent_info.TorrentInfo) ([]torrentMap, error) {
	tSeasonCount, tEpisodeCount := len(tInfo.Seasons), len(tInfo.Episodes)

	tMaps := []torrentMap{}

	tYearThreshold := 0
	if tInfo.Year != 0 {
		tYearThreshold = 1
		if tInfo.YearEnd != 0 {
			tYearThreshold = tInfo.YearEnd - tInfo.Year
		}
		tYearThreshold += 2
	}

	tYear := ""
	if tInfo.Year != 0 {
		tYear = strconv.Itoa(tInfo.Year)
	}

	if tSeasonCount == 0 && tEpisodeCount == 0 {
		if len(titles) == 0 {
			return tMaps, nil
		}

		titles = sortAniDBTitles(titles, tInfo, tYear)

		title := titles[0]

		if tInfo.Category == torrent_info.TorrentInfoCategoryMovie && tYear != "" && title.Year != "" && tYear != title.Year {
			return tMaps, nil
		}

		for _, anidbGroup := range tvdbMaps.GroupByAniDBId() {
			if anidbGroup.AniDBId != title.TId {
				continue
			}

			if tYear != "" && title.Year == "" && anidbGroup.TVDBEpisodeMaps.HasAbsoluteOrder() {
				break
			}

			animeYear := titles.GetYear(anidbGroup.AniDBId)
			if animeYear != 0 && tInfo.Year != 0 {
				diff := animeYear - tInfo.Year
				if max(diff, -diff) > tYearThreshold {
					continue
				}
			}

			aniTMapIdx := -1
			for i := range anidbGroup.TVDBEpisodeMaps {
				tvdbMap := &anidbGroup.TVDBEpisodeMaps[i]

				if title.Year != "" && tYear == title.Year {
					if tvdbMap.HasAbsoluteOrder() {
						tMap := torrentMap{
							anidbId:    title.TId,
							seasonType: anidb.TorrentSeasonTypeAbsolute,
							season:     tvdbMap.TVDBSeason,
						}
						tMap.episodeStart, tMap.episodeEnd = tvdbMap.Start+tvdbMap.Offset, tvdbMap.End+tvdbMap.Offset
						tMaps = append(tMaps, tMap)

						if season := util.SafeParseInt(title.Season, -1); season != -1 {
							tMap = torrentMap{
								anidbId:    title.TId,
								seasonType: anidb.TorrentSeasonTypeAnime,
								season:     season,
							}
							tMap.episodeStart, tMap.episodeEnd = tvdbMap.Start, tvdbMap.End
							tMaps = append(tMaps, tMap)
						}
					} else if tvdbMap.IsAniDBRegularSeason() {
						tvTMap := torrentMap{
							anidbId:    title.TId,
							seasonType: anidb.TorrentSeasonTypeTV,
							season:     tvdbMap.TVDBSeason,
						}
						if tvdbMap.Start != 0 && tvdbMap.End != 0 {
							tvTMap.episodeStart, tvTMap.episodeEnd = tvdbMap.Start+tvdbMap.Offset, tvdbMap.End+tvdbMap.Offset
						}
						tMaps = append(tMaps, tvTMap)
					}
				} else if title.Year == "" {
					if tvdbMap.IsAniDBRegularSeason() {
						var aniTMap *torrentMap
						if aniTMapIdx == -1 {
							aniTMap = &torrentMap{
								anidbId:    title.TId,
								seasonType: anidb.TorrentSeasonTypeAnime,
								season:     util.SafeParseInt(title.Season, -1),
							}
						} else {
							aniTMap = &tMaps[aniTMapIdx]
						}
						tvTMap := torrentMap{
							anidbId:    title.TId,
							seasonType: anidb.TorrentSeasonTypeTV,
							season:     tvdbMap.TVDBSeason,
						}
						if tvdbMap.Start != 0 && tvdbMap.End != 0 {
							tvTMap.episodeStart, tvTMap.episodeEnd = tvdbMap.Start+tvdbMap.Offset, tvdbMap.End+tvdbMap.Offset
						} else if len(tvdbMap.Map) > 0 {
							seenTVEpis := map[int]struct{}{}
							for aniEp, tvEps := range tvdbMap.Map {
								aniTMap.episodes = append(aniTMap.episodes, aniEp)
								for _, tvEp := range tvEps {
									if _, seen := seenTVEpis[tvEp]; !seen {
										tvTMap.episodes = append(tvTMap.episodes, tvEp)
									}
								}
							}
						}

						if aniTMapIdx == -1 {
							tMaps = append(tMaps, *aniTMap)
							aniTMapIdx = len(tMaps) - 1
						}
						tMaps = append(tMaps, tvTMap)
					}
				}
			}
		}
		return tMaps, nil
	}

	// has seasons
	if tSeasonCount != 0 {
		idSeen := map[string]struct{}{}

		hasEpisodes := tEpisodeCount > 0
		tFirstEpisode, tLastEpisode := -1, -1
		hasAbsoluteOrder := tvdbMaps.HasAbsoluteOrder()
		tEpisodesAreAbsolute := false
		if hasEpisodes {
			tFirstEpisode = tInfo.Episodes[0]
			tLastEpisode = tInfo.Episodes[len(tInfo.Episodes)-1]
			if hasAbsoluteOrder {
				tEpisodesAreAbsolute = tvdbMaps.AreAbsoluteEpisode(tInfo.Episodes...)
			}
		}

		minAnimeSeason, maxAnimeSeason := titles.SeasonBoundary()
		canBeAnimeSeason := tEpisodeCount != 1
		if canBeAnimeSeason {
			if !hasEpisodes && hasAbsoluteOrder {
				canBeAnimeSeason = false
			} else {
				for _, season := range tInfo.Seasons {
					if season < minAnimeSeason || maxAnimeSeason < season {
						canBeAnimeSeason = false
						break
					}
				}
			}
		}
		for _, anidbGroup := range tvdbMaps.GroupByAniDBId() {
			animeSeason := titles.GetSeason(anidbGroup.AniDBId)

			animeYear := titles.GetYear(anidbGroup.AniDBId)
			if animeYear != 0 && tInfo.Year != 0 {
				diff := animeYear - tInfo.Year
				if max(diff, -diff) > tYearThreshold {
					continue
				}
			}

			matchedAnimeSeason := canBeAnimeSeason && slices.Contains(tInfo.Seasons, animeSeason)

			absTvdbMap := anidbGroup.TVDBEpisodeMaps.GetAbsoluteOrderSeasonMap()
			animeTMapIdx, absoluteTMapIdx := -1, -1

			for _, tvdbMap := range anidbGroup.TVDBEpisodeMaps {
				isRegularSeason := tvdbMap.AniDBSeason > 0 && tvdbMap.TVDBSeason > 0
				isAnimeSeason := matchedAnimeSeason && isRegularSeason
				isTVSeason := isRegularSeason && slices.Contains(tInfo.Seasons, tvdbMap.TVDBSeason)

				if hasEpisodes {
					isAnimeSeason = isAnimeSeason && tSeasonCount == 1
					if isAnimeSeason {
						if tEpisodesAreAbsolute {
							tvdbMap := anidbGroup.TVDBEpisodeMaps.GetAbsoluteOrderSeasonMap()
							isAnimeSeason = tvdbMap != nil
							if isAnimeSeason {
								tvAbsEpiStart, tvAbsEpiEnd := tvdbMap.TVDBEpisodeBoundary()
								isAnimeSeason = tvAbsEpiStart <= tFirstEpisode && tLastEpisode <= tvAbsEpiEnd
							}
						} else {
							aniEpiStart, aniEpiEnd := tvdbMap.AniDBEpisodeBoundary()
							isAnimeSeason = aniEpiStart == tFirstEpisode && tLastEpisode == aniEpiEnd
						}
					}

					isTVSeason = isTVSeason && tSeasonCount == 1
					if isTVSeason {
						if tEpisodesAreAbsolute {
							tvdbMap := anidbGroup.TVDBEpisodeMaps.GetAbsoluteOrderSeasonMap()
							isTVSeason = tvdbMap != nil
							if isTVSeason {
								tvEpiStart, tvEpiEnd := tvdbMap.TVDBEpisodeBoundary()
								isTVSeason = tvEpiStart <= tFirstEpisode && tLastEpisode <= tvEpiEnd
							}
						} else {
							if tvdbMap.HasEpisodeRange() {
								tvEpiStart, tvEpiEnd := tvdbMap.TVDBEpisodeBoundary()
								if tEpisodeCount == 1 {
									isTVSeason = tvEpiStart <= tFirstEpisode && tLastEpisode <= tvEpiEnd
								} else if tEpisodeCount > 1 {
									isTVSeason = tvEpiStart == tFirstEpisode && tLastEpisode == tvEpiEnd
								}
							} else if tvdbMap.End != 0 {
								tvEpiEnd := tvdbMap.TVDBEpisodeEnd()
								isTVSeason = tLastEpisode <= tvEpiEnd
							} else if tvdbMap.Start != 0 {
								tvEpiStart := tvdbMap.TVDBEpisodeStart()
								isTVSeason = tvEpiStart <= tFirstEpisode
							} else if tvdbMap.Offset != 0 {
								isTVSeason = tvdbMap.TVDBEpisodeStart() < tFirstEpisode
							}
						}
					}
				}

				if isTVSeason {
					if _, seen := idSeen[anidbGroup.AniDBId]; !seen {
						idSeen[anidbGroup.AniDBId] = struct{}{}

						// for absolute and anime season

						var absoluteTMap *torrentMap

						animeTMap := torrentMap{
							anidbId:    anidbGroup.AniDBId,
							seasonType: anidb.TorrentSeasonTypeAnime,
							season:     animeSeason,
						}

						if hasAbsoluteOrder {
							matched := absTvdbMap != nil
							start, end := -1, -1
							if matched {
								absStart, absEnd := absTvdbMap.TVDBEpisodeBoundary()
								if hasEpisodes {
									if tEpisodesAreAbsolute {
										firstEpi, lastEpi := tFirstEpisode, tLastEpisode
										start = max(absStart, firstEpi)
										end = min(absEnd, lastEpi)
										if end == 0 {
											end = lastEpi
										}
										matched = start <= end
									} else {
										firstEpi, lastEpi := anidbGroup.TVDBEpisodeMaps.ToTVDBAbsoluteRange(tInfo.Seasons[0], tFirstEpisode, tLastEpisode)
										start = max(absStart, firstEpi)
										end = min(absEnd, lastEpi)
										if end == 0 {
											end = lastEpi
										}
										matched = start <= end
									}
								} else {
									start, end = absStart, absEnd
								}
							}
							if matched {
								absoluteTMap = &torrentMap{
									anidbId:    anidbGroup.AniDBId,
									seasonType: anidb.TorrentSeasonTypeAbsolute,
									season:     absTvdbMap.TVDBSeason,
								}

								if start > 0 && end > 0 {
									absoluteTMap.episodeStart, absoluteTMap.episodeEnd = start, end
									animeTMap.episodeStart, animeTMap.episodeEnd = start-absTvdbMap.Offset, end-absTvdbMap.Offset
								}
							}
						} else if hasEpisodes {
							if !anidbGroup.TVDBEpisodeMaps.HasSplitedTVSeasons() {
								animeTMap.episodeStart, animeTMap.episodeEnd = tFirstEpisode, tLastEpisode
								if tvdbMap.Offset != 0 {
									animeTMap.episodeStart -= tvdbMap.Offset
									animeTMap.episodeEnd -= tvdbMap.Offset
								}
							}
						}

						if animeTMap.season == -1 && tvdbMap.AniDBSeason == 1 && tvdbMap.TVDBSeason == 1 {
							animeTMap.season = 1
						}

						if absoluteTMap != nil {
							tMaps = append(tMaps, *absoluteTMap)
							absoluteTMapIdx = len(tMaps) - 1
						}
						if animeTMap.season != -1 {
							tMaps = append(tMaps, animeTMap)
							animeTMapIdx = len(tMaps) - 1
						}
					}
					tMap := torrentMap{
						anidbId:    anidbGroup.AniDBId,
						seasonType: anidb.TorrentSeasonTypeTV,
						season:     tvdbMap.TVDBSeason,
					}
					if hasEpisodes {
						tMap.episodeStart, tMap.episodeEnd = tFirstEpisode, tLastEpisode
						if tEpisodesAreAbsolute {
							tMap.episodeStart -= absTvdbMap.Offset
							tMap.episodeEnd -= absTvdbMap.Offset
						}
					} else {
						if tvdbMap.Start != 0 && tvdbMap.End != 0 {
							tMap.episodeStart, tMap.episodeEnd = tvdbMap.TVDBEpisodeBoundary()
						}

						if absoluteTMapIdx != -1 {
							absoluteTMap := &tMaps[absoluteTMapIdx]
							if absoluteTMap.episodeStart == 0 {
								absoluteTMap.episodeStart = tvdbMap.Start + absTvdbMap.Offset
							}
							absoluteTMap.episodeEnd = tvdbMap.End + absTvdbMap.Offset
						}
						if animeTMapIdx != -1 {
							animeTMap := &tMaps[animeTMapIdx]
							if animeTMap.episodeStart == 0 {
								animeTMap.episodeStart = tvdbMap.Start
							}
							animeTMap.episodeEnd = tvdbMap.End
						}
					}

					tMaps = append(tMaps, tMap)
				} else if isAnimeSeason {
					if _, seen := idSeen[anidbGroup.AniDBId]; !seen {
						idSeen[anidbGroup.AniDBId] = struct{}{}
						animeTMap := torrentMap{
							anidbId:    anidbGroup.AniDBId,
							seasonType: anidb.TorrentSeasonTypeAnime,
							season:     animeSeason,
						}

						var absoluteTMap *torrentMap
						if hasAbsoluteOrder {
							tvdbMap := anidbGroup.TVDBEpisodeMaps.GetAbsoluteOrderSeasonMap()
							if tvdbMap != nil {
								absoluteTMap = &torrentMap{
									anidbId:    anidbGroup.AniDBId,
									seasonType: anidb.TorrentSeasonTypeAbsolute,
									season:     tvdbMap.TVDBSeason,
								}
								absoluteTMap.episodeStart, absoluteTMap.episodeEnd = tvdbMap.Start+tvdbMap.Offset, tvdbMap.End+tvdbMap.Offset

								animeTMap.episodeStart, animeTMap.episodeEnd = tvdbMap.Start, tvdbMap.End
							}
						}

						if absoluteTMap != nil {
							tMaps = append(tMaps, *absoluteTMap)
						}
						tMaps = append(tMaps, animeTMap)
					}
					if tvdbMap.TVDBSeason != -1 {
						tMap := torrentMap{
							anidbId:    anidbGroup.AniDBId,
							seasonType: anidb.TorrentSeasonTypeTV,
							season:     tvdbMap.TVDBSeason,
						}
						tMap.episodeStart, tMap.episodeEnd = tvdbMap.Start+tvdbMap.Offset, tvdbMap.End+tvdbMap.Offset
						tMaps = append(tMaps, tMap)
					}
				}
			}
		}
		return tMaps, nil
	}

	// has episodes
	if tEpisodeCount != 0 {
		hasAbsoluteOrder := tvdbMaps.HasAbsoluteOrder()

		tFirstEpisode := tInfo.Episodes[0]
		tLastEpisode := tInfo.Episodes[len(tInfo.Episodes)-1]

		if hasAbsoluteOrder {
			for _, anidbGroup := range tvdbMaps.GroupByAniDBId() {
				if !anidbGroup.TVDBEpisodeMaps.HasAbsoluteOrder() {
					continue
				}

				animeYear := titles.GetYear(anidbGroup.AniDBId)
				if animeYear != 0 && tInfo.Year != 0 {
					diff := animeYear - tInfo.Year
					if max(diff, -diff) > tYearThreshold {
						continue
					}
				}

				aniStart, aniEnd := -1, -1
				for i := range anidbGroup.TVDBEpisodeMaps {
					tvdbMap := &anidbGroup.TVDBEpisodeMaps[i]
					if tvdbMap.HasAbsoluteOrder() {
						absStart, absEnd := tvdbMap.TVDBEpisodeBoundary()
						start, end := max(absStart, tFirstEpisode), min(absEnd, tLastEpisode)
						if end == 0 {
							end = tLastEpisode
						}
						if start <= end {
							tMap := torrentMap{
								anidbId:    anidbGroup.AniDBId,
								seasonType: anidb.TorrentSeasonTypeAbsolute,
								season:     tvdbMap.TVDBSeason,
							}
							tMap.episodeStart = start
							tMap.episodeEnd = end
							tMaps = append(tMaps, tMap)

							aniStart, aniEnd = start-tvdbMap.Offset, end-tvdbMap.Offset
							animeTMap := torrentMap{
								anidbId:      anidbGroup.AniDBId,
								seasonType:   anidb.TorrentSeasonTypeAnime,
								season:       titles.GetSeason(anidbGroup.AniDBId),
								episodeStart: aniStart,
								episodeEnd:   aniEnd,
							}
							tMaps = append(tMaps, animeTMap)
							tFirstEpisode = end + tvdbMap.Offset + 1
						}
					} else if 0 < aniStart && aniStart <= aniEnd {
						start, end := max(aniStart, tvdbMap.Start), min(aniEnd, tvdbMap.End)
						if start <= end {
							tMap := torrentMap{
								anidbId:      anidbGroup.AniDBId,
								seasonType:   anidb.TorrentSeasonTypeTV,
								season:       tvdbMap.TVDBSeason,
								episodeStart: start + tvdbMap.Offset,
								episodeEnd:   end + tvdbMap.Offset,
							}
							tMaps = append(tMaps, tMap)
							aniStart = end + 1
						} else if aniStart == tvdbMap.Start && tvdbMap.End == 0 {
							tMap := torrentMap{
								anidbId:    anidbGroup.AniDBId,
								seasonType: anidb.TorrentSeasonTypeTV,
								season:     tvdbMap.TVDBSeason,
							}
							tMap.episodeStart, tMap.episodeEnd = aniStart+tvdbMap.Offset, aniEnd+tvdbMap.Offset
							tMaps = append(tMaps, tMap)
						}
					}
				}
			}

			return tMaps, nil
		} else {
			titles = sortAniDBTitles(titles, tInfo, tYear)

			title := titles[0]

			hasJoinedTVSeasons := tvdbMaps.HasJoinedTVSeasons()
			hasSplitedTVSeasons := tvdbMaps.HasSplitedTVSeasons()
			targetTVDBSeason := 0
			targetAniDBIds := util.NewSet[string]()
			for _, t := range titles {
				if title.TId == t.TId || title.Season == t.Season {
					targetAniDBIds.Add(t.TId)
				}
			}
			for _, tvdbMap := range tvdbMaps.Val() {
				if tvdbMap.AniDBId == title.TId && tvdbMap.AniDBSeason == 1 {
					targetTVDBSeason = tvdbMap.TVDBSeason
				}
			}

			aniTMapIndexByAniDBId := map[string]int{}

			for _, tvdbMap := range tvdbMaps.Val() {
				if !targetAniDBIds.Has(tvdbMap.AniDBId) || tvdbMap.AniDBSeason != 1 {
					continue
				}
				if hasJoinedTVSeasons {
					if tvdbMap.TVDBSeason != targetTVDBSeason {
						continue
					}
				} else if tvdbMap.AniDBId != title.TId {
					continue
				}

				animeYear := titles.GetYear(tvdbMap.AniDBId)
				if animeYear != 0 && tInfo.Year != 0 {
					diff := (animeYear - tInfo.Year)
					if max(diff, -diff) > tYearThreshold {
						continue
					}
				}

				start, end := max(tvdbMap.Start, tFirstEpisode), min(tvdbMap.End, tLastEpisode)
				if end == 0 {
					end = tLastEpisode
				}
				if start <= end {
					animeSeason := titles.GetSeason(tvdbMap.AniDBId)
					if animeSeason != -1 {
						var aniTMap *torrentMap
						if aniTMapIdx, ok := aniTMapIndexByAniDBId[tvdbMap.AniDBId]; ok {
							aniTMap = &tMaps[aniTMapIdx]
						} else {
							tMaps = append(tMaps, torrentMap{
								anidbId:    tvdbMap.AniDBId,
								seasonType: anidb.TorrentSeasonTypeAnime,
								season:     animeSeason,
							})
							aniTMapIdx = len(tMaps) - 1
							aniTMapIndexByAniDBId[tvdbMap.AniDBId] = aniTMapIdx
							aniTMap = &tMaps[aniTMapIdx]
						}
						if hasSplitedTVSeasons {
							if aniTMap.episodeStart == 0 {
								aniTMap.episodeStart = start + tvdbMap.Offset
							}
							aniTMap.episodeEnd = end
						} else if hasJoinedTVSeasons {
							if aniTMap.episodeStart == 0 {
								aniTMap.episodeStart = start - tvdbMap.Offset
							}
							aniTMap.episodeEnd = end - tvdbMap.Offset
						} else {
							aniTMap.episodeStart = start
							aniTMap.episodeEnd = end
						}
					}

					tMap := torrentMap{
						anidbId:    tvdbMap.AniDBId,
						seasonType: anidb.TorrentSeasonTypeTV,
						season:     tvdbMap.TVDBSeason,
					}

					tMap.episodeStart = start
					tMap.episodeEnd = end
					tFirstEpisode = end + tvdbMap.Offset + 1
					tMaps = append(tMaps, tMap)
				}
			}
			return tMaps, nil
		}
	}

	return tMaps, nil
}

type MapAniDBErrorHandler func(message string, err error, args ...any)

// anidbLookupMemo keeps the anidb lookups of one chunk of torrents: the
// episodes of a show share their title, so most lookups repeat. A failed
// lookup is not kept. Not safe for concurrent use.
type anidbLookupMemo struct {
	idsByTitle    map[string][]string
	mapsByAniDBId map[string]*anidb.AniDBTVDBEpisodeMapsResult
	titlesByMaps  map[*anidb.AniDBTVDBEpisodeMapsResult]anidb.AniDBTitles
}

func newAniDBLookupMemo() *anidbLookupMemo {
	return &anidbLookupMemo{
		idsByTitle:    map[string][]string{},
		mapsByAniDBId: map[string]*anidb.AniDBTVDBEpisodeMapsResult{},
		titlesByMaps:  map[*anidb.AniDBTVDBEpisodeMapsResult]anidb.AniDBTitles{},
	}
}

// searchIdsByTitle is anidb.SearchIdsByTitle(title, nil, 0, 1), memoized when
// memo is not nil.
func (memo *anidbLookupMemo) searchIdsByTitle(title string) ([]string, error) {
	if memo == nil {
		return anidb.SearchIdsByTitle(title, nil, 0, 1)
	}
	if ids, ok := memo.idsByTitle[title]; ok {
		return ids, nil
	}
	ids, err := anidb.SearchIdsByTitle(title, nil, 0, 1)
	if err == nil {
		memo.idsByTitle[title] = ids
	}
	return ids, err
}

// getTVDBEpisodeMaps is anidb.GetTVDBEpisodeMaps(anidbId, true), memoized when
// memo is not nil.
func (memo *anidbLookupMemo) getTVDBEpisodeMaps(anidbId string) (*anidb.AniDBTVDBEpisodeMapsResult, error) {
	if memo == nil {
		return anidb.GetTVDBEpisodeMaps(anidbId, true)
	}
	if tvdbMaps, ok := memo.mapsByAniDBId[anidbId]; ok {
		return tvdbMaps, nil
	}
	tvdbMaps, err := anidb.GetTVDBEpisodeMaps(anidbId, true)
	if err == nil {
		memo.mapsByAniDBId[anidbId] = tvdbMaps
	}
	return tvdbMaps, err
}

// getAniDBTitles is tvdbMaps.GetAniDBTitles, memoized when memo is not nil.
// The caller sorts the titles in place, so each call returns a copy.
func (memo *anidbLookupMemo) getAniDBTitles(tvdbMaps *anidb.AniDBTVDBEpisodeMapsResult) ([]anidb.AniDBTitle, error) {
	if memo == nil {
		return tvdbMaps.GetAniDBTitles()
	}
	if titles, ok := memo.titlesByMaps[tvdbMaps]; ok {
		return slices.Clone(titles), nil
	}
	titles, err := tvdbMaps.GetAniDBTitles()
	if err == nil {
		memo.titlesByMaps[tvdbMaps] = slices.Clone(titles)
	}
	return titles, err
}

func MapTorrentToAniDB(hash string, tInfo torrent_info.TorrentInfo, onError MapAniDBErrorHandler) []anidb.AniDBTorrent {
	return mapTorrentToAniDB(hash, tInfo, onError, nil)
}

func mapTorrentToAniDB(hash string, tInfo torrent_info.TorrentInfo, onError MapAniDBErrorHandler, memo *anidbLookupMemo) []anidb.AniDBTorrent {
	if !tInfo.IsParsed() {
		return nil
	}

	if tInfo.Title == "" {
		return []anidb.AniDBTorrent{{Hash: hash}}
	}

	anidbTitleIds, err := memo.searchIdsByTitle(tInfo.Title)
	if err != nil {
		if onError != nil {
			onError("failed to search anidb title ids", err, "t_title", tInfo.Title)
		}
		return nil
	}
	if len(anidbTitleIds) == 0 {
		return []anidb.AniDBTorrent{{Hash: hash}}
	}
	anidbId := anidbTitleIds[0]

	tvdbMaps, err := memo.getTVDBEpisodeMaps(anidbId)
	if err != nil {
		if onError != nil {
			onError("failed to get tvdb episode maps", err, "anidb_id", anidbId)
		}
		return nil
	}

	if tvdbMaps.Len() == 0 {
		return []anidb.AniDBTorrent{{Hash: hash}}
	}

	tvdbId := tvdbMaps.GetTVDBId()

	anidbTitles, err := memo.getAniDBTitles(tvdbMaps)
	if err != nil {
		if onError != nil {
			onError("failed to get anidb titles from tvdb episode maps", err, "anidb_id", anidbId, "tvdb_id", tvdbId)
		}
		return nil
	}

	if anidbTitles[0].Type == "movie" && (len(tInfo.Seasons) > 0 || len(tInfo.Episodes) > 0) {
		return []anidb.AniDBTorrent{{Hash: hash}}
	}

	titleMatchRatio := maxAniDBTitleMatchRatio(tInfo.Title, anidbTitles)
	if titleMatchRatio < 85 {
		if onError != nil {
			onError("title match ratio is low", nil, "anidb_id", anidbId, "tvdb_id", tvdbId, "t_title", tInfo.Title, "ratio", titleMatchRatio)
		}
		return []anidb.AniDBTorrent{{Hash: hash}}
	}

	torrentMaps, err := prepareAniDBTorrentMaps(tvdbMaps, anidbTitles, tInfo)
	if err != nil {
		if onError != nil {
			onError("failed to match anidb ids in tvdb episode maps", err, "anidb_id", anidbId, "tvdb_id", tvdbId)
		}
		return nil
	}

	if len(torrentMaps) == 0 {
		return []anidb.AniDBTorrent{{Hash: hash}}
	}

	items := make([]anidb.AniDBTorrent, 0, len(torrentMaps))
	for _, tMap := range torrentMaps {
		items = append(items, anidb.AniDBTorrent{
			TId:          tMap.anidbId,
			Hash:         hash,
			SeasonType:   tMap.seasonType,
			Season:       tMap.season,
			EpisodeStart: tMap.episodeStart,
			EpisodeEnd:   tMap.episodeEnd,
			Episodes:     tMap.episodes,
		})
	}
	return items
}

func InitMapAniDBTorrentWorker(conf *WorkerConfig) *Worker {
	conf.Executor = func(w *Worker) error {
		log := w.Log

		if !isAnidbTitlesSyncedToday() {
			log.Info("AniDB titles not synced yet today, skipping")
			return nil
		}

		if !isAniDBTVDBEpisodeMapSyncedToday() {
			log.Info("AniDB TVDB episode maps not synced yet today, skipping")
			return nil
		}

		if !isAnimeAPISyncedToday() {
			log.Info("AnimeAPI not synced yet today, skipping")
			return nil
		}

		if !isManamiAnimeDatabaseSyncedThisWeek() {
			log.Info("Manami anime database not synced yet this week, skipping")
			return nil
		}

		batch_size := 10000
		chunk_size := 1000
		if db.Dialect == db.DBDialectPostgres {
			batch_size = 20000
			chunk_size = 2000
		}

		totalCount := 0
		maxIterations := 100
		iteration := 0
		for iteration < maxIterations {
			iteration++
			hashes, err := torrent_info.GetAniDBUnmappedHashes(batch_size)
			if err != nil {
				return err
			}

			var errs []error
			var wg sync.WaitGroup
			for cHashes := range slices.Chunk(hashes, chunk_size) {
				wg.Go(func() {
					panicHints := []string{}
					defer func() {
						if perr, stack := util.HandlePanic(recover(), true); perr != nil {
							err = perr
							log.Error("failed processing chunked hashes", "error", err, "stack", stack, "hints", strings.Join(panicHints, "\n"))
						}
					}()

					items := []anidb.AniDBTorrent{}
					memo := newAniDBLookupMemo()
					tInfoByHash, err := torrent_info.GetByHashes(cHashes)
					if err != nil {
						log.Error("failed to get torrent info", "error", err)
						errs = append(errs, fmt.Errorf("failed to get torrent info: %w", err))
						return
					}
					for hash, tInfo := range tInfoByHash {
						if !tInfo.IsParsed() {
							continue
						}

						panicHints = panicHints[:0]
						panicHints = append(panicHints, "tInfo.Hash="+tInfo.Hash)
						panicHints = append(panicHints, "tInfo.TorrentTitle="+tInfo.TorrentTitle)

						mapped := mapTorrentToAniDB(hash, tInfo, func(message string, err error, args ...any) {
							for i := 0; i < len(args)-1; i += 2 {
								if args[i] == "anidb_id" {
									if anidbId, ok := args[i+1].(string); ok && anidbId != "" {
										panicHints = append(panicHints, "anidbId="+anidbId)
									}
									break
								}
							}
							if err != nil {
								log.Error(message, append([]any{"error", err}, args...)...)
								errs = append(errs, fmt.Errorf("%s: %w", message, err))
							} else {
								log.Debug(message, args...)
							}
						}, memo)
						if mapped != nil {
							items = append(items, mapped...)
						}
					}

					if err := anidb.UpsertTorrents(items); err != nil {
						log.Error("failed to map anidb torrent", "error", err)
						errs = append(errs, fmt.Errorf("failed to map anidb torrent: %w", err))
						return
					}

					log.Info("mapped anidb torrent", "count", len(items))
				})
			}
			wg.Wait()

			count := len(hashes)
			totalCount += count
			log.Info("processed torrents", "totalCount", totalCount)

			if count < batch_size {
				break
			}

			if err := errors.Join(errs...); err != nil {
				return err
			}

			time.Sleep(200 * time.Millisecond)
		}

		if iteration == maxIterations {
			log.Warn("reached max iterations, stopping")
		}

		return nil
	}

	worker := NewWorker(conf)

	return worker
}
