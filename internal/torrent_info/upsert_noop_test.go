package torrent_info

import (
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type upsertRow struct {
	hash, title       string
	size              int64
	indexer, source   string
	category          string
	seeders, leechers int
	private           bool
}

// execUpsert runs the upsert query directly, bypassing prevRecordCache, and
// returns the number of rows SQLite inserted or updated.
func execUpsert(t *testing.T, r upsertRow) int64 {
	t.Helper()
	res, err := db.Exec(get_upsert_query(1), r.hash, r.title, r.size, r.indexer, r.source, r.category, r.seeders, r.leechers, r.private)
	require.NoError(t, err)
	n, err := res.RowsAffected()
	require.NoError(t, err)
	return n
}

func TestUpsertSkipsWriteWhenNothingChanged(t *testing.T) {
	// dht hits the dht condition. The others hit more_reliable (old source
	// not in dht/tio/ad/dl/rd). tio and rd hit neither and must stay no-op.
	for _, source := range []string{"dht", "ixr", "pm", "dmm", "mfn", "tio", "rd"} {
		t.Run(source, func(t *testing.T) {
			setupTestDB(t)
			row := upsertRow{
				hash:     strings.Repeat("a", 40),
				title:    "Some Movie 2024 1080p",
				size:     1234,
				source:   source,
				category: "movie",
				seeders:  10,
				leechers: 2,
			}

			require.EqualValues(t, 1, execUpsert(t, row), "initial insert")
			assert.EqualValues(t, 0, execUpsert(t, row), "same input must not rewrite the row")
		})
	}
}

func queryTorrentInfo(t *testing.T, hash string) upsertRow {
	t.Helper()
	r := upsertRow{hash: hash}
	require.NoError(t, db.QueryRow(
		"SELECT t_title, size, indexer, src, category, seeders, leechers, private FROM torrent_info WHERE hash = ?", hash,
	).Scan(&r.title, &r.size, &r.indexer, &r.source, &r.category, &r.seeders, &r.leechers, &r.private))
	return r
}

func TestUpsertDHTWritesWhenInfoChanged(t *testing.T) {
	setupTestDB(t)

	row := upsertRow{
		hash:     strings.Repeat("b", 40),
		title:    "Some Movie 2024 1080p",
		size:     1234,
		source:   "dht",
		seeders:  10,
		leechers: 2,
	}
	require.EqualValues(t, 1, execUpsert(t, row))

	row.title = "Some.Movie.2024.1080p.WEB"
	assert.EqualValues(t, 1, execUpsert(t, row), "title change")

	row.size = 5678
	assert.EqualValues(t, 1, execUpsert(t, row), "size change")

	row.seeders = 20
	assert.EqualValues(t, 1, execUpsert(t, row), "seeders change")

	row.leechers = 5
	assert.EqualValues(t, 1, execUpsert(t, row), "leechers change")

	assert.Equal(t, row, queryTorrentInfo(t, row.hash))
}

func TestUpsertMoreReliableWritesWhenInfoChanged(t *testing.T) {
	setupTestDB(t)

	row := upsertRow{
		hash:   strings.Repeat("c", 40),
		title:  "Some Movie 2024 1080p",
		size:   1234,
		source: "ixr",
	}
	require.EqualValues(t, 1, execUpsert(t, row))

	row.title = "Some.Movie.2024.1080p.WEB"
	assert.EqualValues(t, 1, execUpsert(t, row), "title change, same source")
	assert.Equal(t, row.title, queryTorrentInfo(t, row.hash).title)

	row.source = "tio"
	assert.EqualValues(t, 1, execUpsert(t, row), "source change ixr -> tio")
	assert.Equal(t, "tio", queryTorrentInfo(t, row.hash).source)

	row.source = "ixr"
	row.title = "Other Title"
	assert.EqualValues(t, 0, execUpsert(t, row), "tio must not be replaced by ixr")
	assert.Equal(t, "Some.Movie.2024.1080p.WEB", queryTorrentInfo(t, row.hash).title)
}

func TestUpsertDHTReplacesOtherSource(t *testing.T) {
	setupTestDB(t)

	row := upsertRow{
		hash:   strings.Repeat("d", 40),
		title:  "Some Movie 2024 1080p",
		size:   1234,
		source: "tio",
	}
	require.EqualValues(t, 1, execUpsert(t, row))

	row.source = "dht"
	assert.EqualValues(t, 1, execUpsert(t, row), "source change tio -> dht")
	assert.Equal(t, "dht", queryTorrentInfo(t, row.hash).source)
}
