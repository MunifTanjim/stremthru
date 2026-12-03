package torrent_info

import (
	"strings"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	ts "github.com/MunifTanjim/stremthru/internal/torrent_stream"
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
	args := append([]any{r.hash, r.title, r.size, r.indexer, r.source, r.category, r.seeders, r.leechers, r.private}, upsertConflictArgs()...)
	res, err := db.Exec(get_upsert_query(1), args...)
	require.NoError(t, err)
	n, err := res.RowsAffected()
	require.NoError(t, err)
	return n
}

func TestUpsertSkipsWriteWhenNothingChanged(t *testing.T) {
	// dht hits the dht condition. mfn hits more_reliable (lowest source). The
	// others hit neither. All must stay no-op.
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
	assert.EqualValues(t, 0, execUpsert(t, row), "weak source must not replace its own title")
	assert.Equal(t, "Some Movie 2024 1080p", queryTorrentInfo(t, row.hash).title)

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

func TestUpsertWeakSourceDoesNotReplaceWeakSource(t *testing.T) {
	for _, pair := range [][2]string{{"ixr", "pm"}, {"pm", "tb"}, {"dmm", "ixr"}, {"tb", "ato"}} {
		t.Run(pair[0]+"->"+pair[1], func(t *testing.T) {
			setupTestDB(t)
			row := upsertRow{hash: strings.Repeat("e", 40), title: "Title A", size: 1234, source: pair[0]}
			require.EqualValues(t, 1, execUpsert(t, row))

			row.source = pair[1]
			row.title = "Title B"
			assert.EqualValues(t, 0, execUpsert(t, row))
			got := queryTorrentInfo(t, row.hash)
			assert.Equal(t, pair[0], got.source)
			assert.Equal(t, "Title A", got.title)
		})
	}
}

func TestUpsertWeakSourceReplacesShortWeakSourceTitle(t *testing.T) {
	long := "The.Legend.of.Hei.2019.1080p.BluRay.x264-GROUP"
	for _, newSource := range []string{"ixr", "dmm", "tb"} {
		for _, tc := range []struct {
			name, oldSource, oldTitle string
			replaced                  bool
		}{
			{"tb short", "tb", "The Legend of Hei", true},
			{"ixr short", "ixr", "The Legend of Hei", true},
			{"pm short", "pm", "The Legend of Hei", true},
			{"tb not short enough", "tb", "The Legend of Hei 2019 1080p", false},
			{"rd short", "rd", "The Legend of Hei", false},
			{"dht short", "dht", "The Legend of Hei", false},
		} {
			t.Run(newSource+"/"+tc.name, func(t *testing.T) {
				setupTestDB(t)
				row := upsertRow{hash: strings.Repeat("9", 40), title: tc.oldTitle, size: 1234, source: tc.oldSource}
				require.EqualValues(t, 1, execUpsert(t, row))

				row.source = newSource
				row.title = long
				got := execUpsert(t, row)
				info := queryTorrentInfo(t, row.hash)
				if tc.replaced {
					assert.EqualValues(t, 1, got)
					assert.Equal(t, newSource, info.source)
					assert.Equal(t, long, info.title)
				} else {
					assert.EqualValues(t, 0, got)
					assert.Equal(t, tc.oldSource, info.source)
					assert.Equal(t, tc.oldTitle, info.title)
				}

				// A second weak source with a shorter title must not take the row back.
				row.source = "pm"
				row.title = "Legend of Hei 2019 1080p"
				assert.EqualValues(t, 0, execUpsert(t, row))
			})
		}
	}
}

func TestUpsertUnknownSourceDoesNotReplaceShortTitle(t *testing.T) {
	setupTestDB(t)
	row := upsertRow{hash: strings.Repeat("9", 40), title: "The Legend of Hei", size: 1234, source: "tb"}
	require.EqualValues(t, 1, execUpsert(t, row))

	row.source = ""
	row.title = "The.Legend.of.Hei.2019.1080p.BluRay.x264-GROUP"
	assert.EqualValues(t, 0, execUpsert(t, row))
	assert.Equal(t, "tb", queryTorrentInfo(t, row.hash).source)
}

func TestUpsertAnySourceReplacesLowestSource(t *testing.T) {
	for _, pair := range [][2]string{{"", "ixr"}, {"ato", "pm"}, {"mfn", "dmm"}, {"mfn", "tio"}} {
		t.Run(pair[0]+"->"+pair[1], func(t *testing.T) {
			setupTestDB(t)
			row := upsertRow{hash: strings.Repeat("f", 40), title: "Title A", size: 1234, source: pair[0]}
			require.EqualValues(t, 1, execUpsert(t, row))

			row.source = pair[1]
			row.title = "Title B"
			assert.EqualValues(t, 1, execUpsert(t, row))
			got := queryTorrentInfo(t, row.hash)
			assert.Equal(t, pair[1], got.source)
			assert.Equal(t, "Title B", got.title)
		})
	}
}

func TestUpsertIgnoresMediaFusion(t *testing.T) {
	setupTestDB(t)

	hash := strings.Repeat("9", 40)
	require.NoError(t, Upsert([]TorrentInfoInsertData{{
		Hash:         hash,
		TorrentTitle: "Some Movie 2024 1080p",
		Size:         1234,
		Source:       TorrentInfoSourceMediaFusion,
		Files:        ts.Files{{Idx: 0, Path: "/Some.Movie.2024.1080p.mkv", Name: "Some.Movie.2024.1080p.mkv", Size: 1234}},
	}}, TorrentInfoCategoryMovie, true))

	var count int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM torrent_info WHERE hash = ?", hash).Scan(&count))
	assert.Equal(t, 0, count, "torrent_info row")
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM torrent_stream WHERE h = ?", hash).Scan(&count))
	assert.Equal(t, 0, count, "torrent_stream rows")
}

func TestUpsertSeedersRules(t *testing.T) {
	ageRow := func(t *testing.T, hash string, d time.Duration) {
		t.Helper()
		_, err := db.Exec("UPDATE torrent_info SET updated_at = updated_at - ? WHERE hash = ?", int64(d.Seconds()), hash)
		require.NoError(t, err)
	}

	for _, tc := range []struct {
		name        string
		from, to    string
		fromSeeders int
		age         time.Duration
		wantWrite   bool
		wantSeeders int
	}{
		{"tio sets missing", "tio", "tio", 0, 0, true, 20},
		{"tio never updates", "tio", "tio", 10, 24 * time.Hour, false, 10},
		{"other source sets missing", "pm", "ato", 0, 0, true, 20},
		{"other source never updates", "ixr", "ato", 10, 24 * time.Hour, false, 10},
		{"tio replaces ixr source but not seeders", "ixr", "tio", 10, 24 * time.Hour, true, 10},
		{"ixr sets missing", "ixr", "ixr", 0, 0, true, 20},
		{"ixr waits 6h", "ixr", "ixr", 10, 5 * time.Hour, false, 10},
		{"ixr updates after 6h", "ixr", "ixr", 10, 7 * time.Hour, true, 20},
		{"ixr updates tio after 6h", "tio", "ixr", 10, 7 * time.Hour, true, 20},
		{"dht updates at once", "dht", "dht", 10, 0, true, 20},
		{"ixr never updates dht", "dht", "ixr", 10, 7 * time.Hour, false, 10},
		{"ixr sets missing on dht", "dht", "ixr", 0, 0, true, 20},
		{"tio sets missing on dht", "dht", "tio", 0, 0, true, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupTestDB(t)
			row := upsertRow{hash: strings.Repeat("7", 40), title: "Title A", size: 1234, source: tc.from, seeders: tc.fromSeeders}
			require.EqualValues(t, 1, execUpsert(t, row))
			ageRow(t, row.hash, tc.age)

			row.source = tc.to
			row.seeders = 20
			want := int64(0)
			if tc.wantWrite {
				want = 1
			}
			assert.Equal(t, want, execUpsert(t, row))
			assert.Equal(t, tc.wantSeeders, queryTorrentInfo(t, row.hash).seeders)
		})
	}
}

func TestUpsertIndexerIsSetOnce(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		wantWrite      bool
		wantIndexer    string
	}{
		{"sets missing", "", "A", true, "A"},
		{"replaces bitmagnet", "bitmagnet", "A", true, "A"},
		{"keeps existing", "A", "B", false, "A"},
		{"ignores bitmagnet", "A", "bitmagnet", false, "A"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupTestDB(t)
			row := upsertRow{hash: strings.Repeat("8", 40), title: "Title A", size: 1234, indexer: tc.from, source: "ixr", seeders: 10}
			require.EqualValues(t, 1, execUpsert(t, row))

			row.indexer = tc.to
			want := int64(0)
			if tc.wantWrite {
				want = 1
			}
			assert.Equal(t, want, execUpsert(t, row))
			assert.Equal(t, tc.wantIndexer, queryTorrentInfo(t, row.hash).indexer)
		})
	}
}

func TestUpsertParsedKeepsUpdatedAt(t *testing.T) {
	setupTestDB(t)
	row := upsertRow{hash: strings.Repeat("9", 40), title: "Some Movie 2024 1080p", size: 1234, source: "ixr", seeders: 10}
	require.EqualValues(t, 1, execUpsert(t, row))
	_, err := db.Exec("UPDATE torrent_info SET updated_at = updated_at - ? WHERE hash = ?", int64((7 * time.Hour).Seconds()), row.hash)
	require.NoError(t, err)

	queryUpdatedAt := func() time.Time {
		var uat db.Timestamp
		require.NoError(t, db.QueryRow("SELECT updated_at FROM torrent_info WHERE hash = ?", row.hash).Scan(&uat))
		return uat.Time
	}
	before := queryUpdatedAt()

	tInfo := &TorrentInfo{Hash: row.hash, TorrentTitle: row.title, Source: row.source, Size: row.size, CreatedAt: db.Timestamp{Time: time.Now()}, UpdatedAt: db.Timestamp{Time: time.Now()}}
	require.NoError(t, tInfo.Parse())
	require.NoError(t, UpsertParsed([]*TorrentInfo{tInfo}))
	assert.True(t, before.Equal(queryUpdatedAt()), "parse must not change updated_at")

	// The 6h ixr seeders window must still be open after the parse.
	row.seeders = 20
	assert.EqualValues(t, 1, execUpsert(t, row))
	assert.Equal(t, 20, queryTorrentInfo(t, row.hash).seeders)
}
