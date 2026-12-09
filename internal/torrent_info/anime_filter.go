package torrent_info

import (
	"slices"

	"github.com/MunifTanjim/stremthru/internal/db"
	ts "github.com/MunifTanjim/stremthru/internal/torrent_stream"
)

// GetUnplayableHashes returns the torrents among hashes that a request should
// hide when no file is mapped to it. A torrent whose known files hold no video
// can never play. For an anime episode, a torrent MatchLab has finished
// mapping that holds more than one video is hidden too: a pending torrent may
// still get a mapping, and a single video is played as is.
func GetUnplayableHashes(hashes []string, animeEpisode bool) (map[string]bool, error) {
	result := map[string]bool{}
	for chunk := range slices.Chunk(hashes, 400) {
		cond, args := db.InStringValues(chunk)
		rows, err := db.Query(
			"SELECT s.h, s.p, t.matchlab_mapped_at IS NOT NULL FROM "+ts.TableName+" s JOIN "+TableName+" t ON t.hash = s.h"+
				" WHERE s.h "+cond, args...,
		)
		if err != nil {
			return nil, err
		}
		videos := map[string]int{}
		mapped := map[string]bool{}
		for rows.Next() {
			var file ts.File
			var hash string
			var isMapped bool
			if err := rows.Scan(&hash, &file.Path, &isMapped); err != nil {
				rows.Close()
				return nil, err
			}
			mapped[hash] = isMapped
			file.Normalize()
			if file.IsVideo() {
				videos[hash]++
			} else if _, ok := videos[hash]; !ok {
				videos[hash] = 0
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		for hash, count := range videos {
			if count == 0 || (animeEpisode && count > 1 && mapped[hash]) {
				result[hash] = true
			}
		}
	}
	return result, nil
}
