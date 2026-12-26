package torznab

import (
	"testing"

	"github.com/MunifTanjim/stremthru/internal/torrent_info"
	"github.com/stretchr/testify/assert"
)

func TestBuildFeedItems(t *testing.T) {
	parsed := func(hash string, seeders int, seasons []int, episodes ...int) torrent_info.TorrentInfo {
		return torrent_info.TorrentInfo{
			Hash:          hash,
			TorrentTitle:  hash,
			ParserInput:   hash,
			ParserVersion: 1,
			Seeders:       seeders,
			Seasons:       seasons,
			Episodes:      episodes,
		}
	}
	unparsed := func(hash, title string, seeders int) torrent_info.TorrentInfo {
		return torrent_info.TorrentInfo{Hash: hash, TorrentTitle: title, Seeders: seeders}
	}
	newInput := func() []torrent_info.TorrentInfo {
		return []torrent_info.TorrentInfo{
			parsed("s09e01", 50, []int{9}, 1),
			parsed("s09-pack", 10, []int{9}),
			parsed("s09e02", 40, []int{9}, 2),
			parsed("s03-pack", 90, []int{3}),
			parsed("complete", 5, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}),
			unparsed("unparsed-ep", "Friends.S09E03.1080p.BluRay.x264", 60),
			parsed("other-show", 100, nil),
		}
	}
	imdbIds := []string{"tt0108778", "tt9999999"}
	run := func(q Query, tInfos ...torrent_info.TorrentInfo) []string {
		imdbIDByHash := map[string]string{}
		for _, tInfo := range tInfos {
			imdbIDByHash[tInfo.Hash] = imdbIds[0]
		}
		imdbIDByHash["other-show"] = imdbIds[1]
		items := buildFeedItems(tInfos, imdbIds, imdbIDByHash, q)
		hashes := make([]string, len(items))
		for i, item := range items {
			hashes[i] = item.InfoHash
		}
		return hashes
	}

	t.Run("season-only query puts season packs first", func(t *testing.T) {
		assert.Equal(t, []string{
			"s09-pack", "complete",
			"unparsed-ep", "s09e01", "s09e02",
			"s03-pack",
			"other-show",
		}, run(Query{Season: "9"}, newInput()...))
	})

	t.Run("episode query sorts by seeders only", func(t *testing.T) {
		assert.Equal(t, []string{
			"s03-pack", "unparsed-ep", "s09e01", "s09e02", "s09-pack", "complete",
			"other-show",
		}, run(Query{Season: "9", Ep: "1"}, newInput()...))
	})

	t.Run("offset and limit apply after sorting", func(t *testing.T) {
		assert.Equal(t, []string{"complete", "unparsed-ep", "s09e01"}, run(Query{Season: "9", Offset: 1, Limit: 3}, newInput()...))
	})

	withTitle := func(tInfo torrent_info.TorrentInfo, title, parserInput string) torrent_info.TorrentInfo {
		tInfo.TorrentTitle, tInfo.ParserInput = title, parserInput
		return tInfo
	}
	packTitle := "Friends.S09.1080p.BluRay.x264-TENEIGHTY"

	t.Run("rows with a changed title are parsed again", func(t *testing.T) {
		retitled := withTitle(parsed("retitled", 5, []int{9}, 1), packTitle, "Friends.S09E01.mkv")
		assert.Equal(t, []string{"retitled", "s09e01"}, run(Query{Season: "9"}, parsed("s09e01", 50, []int{9}, 1), retitled))
	})

	t.Run("rows marked for reparse keep their stored fields", func(t *testing.T) {
		marked := withTitle(parsed("marked", 5, []int{9}, 1), packTitle, "")
		assert.Equal(t, []string{"s09-pack", "marked"}, run(Query{Season: "9"}, parsed("s09-pack", 1, []int{9}), marked))
	})

	t.Run("season 0 query ranks specials", func(t *testing.T) {
		assert.Equal(t, []string{"s00-pack", "s00e01", "s09-pack"}, run(Query{Season: "0"},
			parsed("s00e01", 50, []int{0}, 1),
			parsed("s09-pack", 90, []int{9}),
			parsed("s00-pack", 10, []int{0}),
		))
	})

	t.Run("multi-episode releases rank as episodes", func(t *testing.T) {
		assert.Equal(t, []string{"s09-pack", "s09e01-e02"}, run(Query{Season: "9"},
			parsed("s09e01-e02", 70, []int{9}, 1, 2),
			parsed("s09-pack", 10, []int{9}),
		))
	})
}
