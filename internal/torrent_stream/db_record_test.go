package torrent_stream

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) {
	t.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/sqlite"))

	db.SetForTesting(sqlDB, t.Cleanup)
}

type recordRow struct {
	hash, path        string
	idx, size         int
	sid, asid, source string
	vhash             string
}

// execRecord runs the record query directly, bypassing prevRecordCache, and
// returns the number of rows SQLite inserted or updated.
func execRecord(t *testing.T, r recordRow) int64 {
	t.Helper()
	res, err := db.Exec(get_record_query(1), r.hash, r.path, r.idx, r.size, r.sid, r.asid, r.source, r.vhash, JSONBMediaInfo(nil))
	require.NoError(t, err)
	n, err := res.RowsAffected()
	require.NoError(t, err)
	return n
}

func TestRecordSkipsWriteWhenNothingChanged(t *testing.T) {
	base := recordRow{
		hash:   strings.Repeat("a", 40),
		path:   "/Some.Movie.2024.1080p.mkv",
		idx:    -1,
		size:   1234,
		sid:    "tt1234567",
		source: "pm",
	}

	for _, source := range []string{"pm", "dht", "tor", "mfn"} {
		t.Run(source, func(t *testing.T) {
			setupTestDB(t)
			row := base
			row.source = source

			require.EqualValues(t, 1, execRecord(t, row), "initial insert")
			assert.EqualValues(t, 0, execRecord(t, row), "same input must not rewrite the row")
		})
	}
}

func TestRecordWritesSameSourceWhenInfoChanged(t *testing.T) {
	setupTestDB(t)

	row := recordRow{
		hash:   strings.Repeat("b", 40),
		path:   "/Some.Show.S01E01.mkv",
		idx:    -1,
		size:   1234,
		sid:    "*",
		source: "pm",
	}
	require.EqualValues(t, 1, execRecord(t, row))

	row.size = 5678
	assert.EqualValues(t, 1, execRecord(t, row), "size change")

	row.sid = "tt7654321:1:1"
	assert.EqualValues(t, 1, execRecord(t, row), "sid change")

	row.vhash = "abcdef"
	assert.EqualValues(t, 1, execRecord(t, row), "vhash change")

	var size int
	var sid, vhash, src string
	require.NoError(t, db.QueryRow("SELECT s, sid, vhash, src FROM torrent_stream WHERE h = ? AND p = ?", row.hash, row.path).Scan(&size, &sid, &vhash, &src))
	assert.Equal(t, 5678, size)
	assert.Equal(t, "tt7654321:1:1", sid)
	assert.Equal(t, "abcdef", vhash)
	assert.Equal(t, "pm", src)
}

func TestRecordWritesWhenSourceChanged(t *testing.T) {
	setupTestDB(t)

	row := recordRow{
		hash:   strings.Repeat("c", 40),
		path:   "/Some.Movie.mkv",
		idx:    -1,
		size:   1234,
		sid:    "*",
		source: "pm",
	}
	require.EqualValues(t, 1, execRecord(t, row))

	row.source = "dht"
	assert.EqualValues(t, 1, execRecord(t, row), "pm -> dht")

	row.source = "pm"
	assert.EqualValues(t, 0, execRecord(t, row), "dht must not be replaced by pm")
}
