package torrent_info

import (
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	ts "github.com/MunifTanjim/stremthru/internal/torrent_stream"
	"github.com/stretchr/testify/require"
)

func TestGetUnplayableHashes(t *testing.T) {
	setupTestDB(t)

	insert := func(hash string, files ts.Files) {
		require.NoError(t, Upsert([]TorrentInfoInsertData{{
			Hash:         hash,
			TorrentTitle: "Example Anime Batch",
			Size:         1024,
			Category:     TorrentInfoCategorySeries,
			Source:       TorrentInfoSourceTorrentio,
			Files:        files,
		}}, TorrentInfoCategorySeries, true))
	}
	mapped := strings.Repeat("d", 40)
	single := strings.Repeat("e", 40)
	pending := strings.Repeat("f", 40)
	noVideo := strings.Repeat("c", 40)
	batch := ts.Files{
		{Idx: 0, Path: "/Example - 01.mkv", Size: 512},
		{Idx: 1, Path: "/Example - 02.mkv", Size: 512},
		{Idx: 2, Path: "/Example - 01.ass", Size: 1},
	}
	insert(mapped, batch)
	insert(single, ts.Files{{Idx: 0, Path: "/Example Movie.mkv", Size: 512}, {Idx: 1, Path: "/Example Movie.ass", Size: 1}})
	insert(pending, batch)
	insert(noVideo, ts.Files{{Idx: 0, Path: "/Example.part1.rar", Size: 512}, {Idx: 1, Path: "/Example.nfo", Size: 1}})
	_, err := db.Exec("UPDATE torrent_info SET matchlab_mapped_at = "+db.CurrentTimestamp+" WHERE hash IN (?, ?)", mapped, single)
	require.NoError(t, err)

	all := []string{mapped, single, pending, noVideo}
	hidden, err := GetUnplayableHashes(all, true)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{mapped: true, noVideo: true}, hidden)

	// Movies and other non-episode requests hide only torrents without video.
	hidden, err = GetUnplayableHashes(all, false)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{noVideo: true}, hidden)
}
