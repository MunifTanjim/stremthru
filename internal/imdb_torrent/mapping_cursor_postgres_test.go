package imdb_torrent

import (
	"database/sql"
	"os"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/anidb"
	"github.com/MunifTanjim/stremthru/internal/db"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

// Runs against a real PostgreSQL only when STREMTHRU_TEST_POSTGRES_URI is set,
// e.g. postgres://postgres@localhost:5432/postgres?sslmode=disable. SQLite
// silently takes the first row of a multi-row scalar subquery; PostgreSQL
// fails, so the cursor queries are checked there.
func TestMappingCursorWithSeveralMappingsPerTorrent(t *testing.T) {
	uri := os.Getenv("STREMTHRU_TEST_POSTGRES_URI")
	if uri == "" {
		t.Skip("STREMTHRU_TEST_POSTGRES_URI is not set")
	}
	sqlDB, err := sql.Open("pgx", uri)
	require.NoError(t, err)
	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("postgres"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/postgres"))
	prevDialect := db.Dialect
	db.Dialect = db.DBDialectPostgres
	t.Cleanup(func() { db.Dialect = prevDialect })
	db.SetForTesting(sqlDB, t.Cleanup)

	mixed := "1111111111111111111111111111111111111111"
	single := "2222222222222222222222222222222222222222"
	for _, hash := range []string{mixed, single} {
		_, err := sqlDB.Exec("INSERT INTO torrent_info (hash, t_title, src) VALUES ($1, $2, 'dht') ON CONFLICT DO NOTHING", hash, "Title "+hash[:1])
		require.NoError(t, err)
	}
	for _, m := range []struct{ hash, tid string }{{mixed, "tt0000001"}, {mixed, "tt0000002"}, {single, "tt0000003"}} {
		_, err := sqlDB.Exec("INSERT INTO imdb_torrent (hash, tid) VALUES ($1, $2) ON CONFLICT DO NOTHING", m.hash, m.tid)
		require.NoError(t, err)
		_, err = sqlDB.Exec("INSERT INTO imdb_title (tid, type, title, orig_title, year, is_adult) VALUES ($1, 'movie', $2, $3, 2000, false) ON CONFLICT DO NOTHING", m.tid, m.tid, m.tid)
		require.NoError(t, err)
	}
	for _, a := range []struct {
		hash, sType string
		s           int
	}{{mixed, "ani", 1}, {mixed, "tv", 1}, {single, "ani", 1}} {
		_, err := sqlDB.Exec("INSERT INTO anidb_torrent (tid, hash, s_type, s, ep_start, ep_end, eps) VALUES ('42', $1, $2, $3, 0, 0, '') ON CONFLICT DO NOTHING", a.hash, a.sType, a.s)
		require.NoError(t, err)
	}
	t.Cleanup(func() {
		sqlDB.Exec("DELETE FROM anidb_torrent WHERE hash IN ($1, $2)", mixed, single)
		sqlDB.Exec("DELETE FROM imdb_torrent WHERE hash IN ($1, $2)", mixed, single)
		sqlDB.Exec("DELETE FROM torrent_info WHERE hash IN ($1, $2)", mixed, single)
	})

	hashes := []string{mixed, single}
	for _, mode := range []struct{ mapped, unmapped bool }{{true, false}, {true, true}, {false, true}} {
		_, err := GetMappingsByHashes(hashes, mixed, 10, mode.mapped, mode.unmapped)
		require.NoError(t, err, "imdb mapped=%v unmapped=%v", mode.mapped, mode.unmapped)
		_, err = anidb.GetMappingsByHashes(hashes, mixed, 10, mode.mapped, mode.unmapped)
		require.NoError(t, err, "anidb mapped=%v unmapped=%v", mode.mapped, mode.unmapped)
	}
	_, err = anidb.ListMappingsByAniDBId("42", mixed, 10)
	require.NoError(t, err)
}
