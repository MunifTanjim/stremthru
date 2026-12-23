package torrent_info

import (
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/imdb_torrent"
	ts "github.com/MunifTanjim/stremthru/internal/torrent_stream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListHashesByStremIdForSeries(t *testing.T) {
	setupTestDB(t)

	imdbId := "tt19244304"
	seasonPack := strings.Repeat("a", 40)
	s01e01 := strings.Repeat("b", 40)
	s02Pack := strings.Repeat("c", 40)

	for _, ti := range []struct{ hash, title, seasons, episodes string }{
		{seasonPack, "IT.Welcome.to.Derry.S01.1080p.AMZN.WEB-DL", "1", ""},
		{s01e01, "IT.Welcome.to.Derry.S01E01.1080p.AMZN.WEB-DL", "1", "1"},
		{s02Pack, "IT.Welcome.to.Derry.S02.1080p.AMZN.WEB-DL", "2", ""},
	} {
		_, err := db.Exec("INSERT INTO torrent_info (hash, t_title, src, seasons, episodes) VALUES (?, ?, ?, ?, ?)", ti.hash, ti.title, TorrentInfoSourceTorrentio, ti.seasons, ti.episodes)
		require.NoError(t, err)
	}
	require.NoError(t, imdb_torrent.Insert([]imdb_torrent.IMDBTorrent{
		{TId: imdbId, Hash: seasonPack},
		{TId: imdbId, Hash: s01e01},
		{TId: imdbId, Hash: s02Pack},
	}))

	hashes, err := ListHashesByStremId(imdbId + ":1")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{seasonPack, s01e01}, hashes)

	hashes, err = ListHashesByStremId(imdbId + ":1:1")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{seasonPack, s01e01}, hashes)

	hashes, err = ListHashesByStremId(imdbId + ":1:2")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{seasonPack}, hashes)
}

func TestListHashesByStremIdForSeriesFromTorrentStream(t *testing.T) {
	setupTestDB(t)

	imdbId := "tt0108778"
	s01Pack := strings.Repeat("a", 40)
	s10e01 := strings.Repeat("b", 40)
	s02e01 := strings.Repeat("c", 40)
	noSeason := strings.Repeat("d", 40)
	otherShow := strings.Repeat("e", 40)

	for _, f := range []struct{ hash, path, sid string }{
		{s01Pack, "/S01E01.mkv", imdbId + ":1:1"},
		{s01Pack, "/S01E02.mkv", imdbId + ":1:2"},
		{s10e01, "/S10E01.mkv", imdbId + ":10:1"},
		{s02e01, "/S02E01.mkv", imdbId + ":2:1"},
		{noSeason, "/video.mkv", imdbId},
		{otherShow, "/S01E01.mkv", imdbId + "0:1:1"},
	} {
		_, err := db.Exec("INSERT INTO "+ts.TableName+" ("+ts.Column.Hash+", "+ts.Column.Path+", "+ts.Column.SId+") VALUES (?, ?, ?)", f.hash, f.path, f.sid)
		require.NoError(t, err)
	}

	hashes, err := ListHashesByStremId(imdbId + ":1")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{s01Pack, noSeason}, hashes)

	hashes, err = ListHashesByStremId(imdbId + ":1:2")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{s01Pack, noSeason}, hashes)
}
