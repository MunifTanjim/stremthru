package magnet_cache

import (
	"database/sql"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/pressly/goose/v3"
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
	magnetInfoByHashCache.Remove(writeCacheKey(store.StoreCodeTorBox, hashEpisode))
	magnetInfoByHashCache.Remove(writeCacheKey(store.StoreCodeTorBox, hashOther))
	magnetInfoByHashCache.Remove(writeCacheKey(store.StoreCodeTorBox, hashUncached))
	magnetInfoByHashCache.Remove(writeCacheKey(store.StoreCodeTorBox, hashNoFiles))
}

const (
	hashEpisode  = "1111111111111111111111111111111111111111"
	hashOther    = "2222222222222222222222222222222222222222"
	hashUncached = "3333333333333333333333333333333333333333"
	hashNoFiles  = "4444444444444444444444444444444444444444"
)

func seedMagnetCache(t *testing.T) {
	t.Helper()
	now := db.Timestamp{Time: time.Now()}
	for _, row := range []struct {
		hash     string
		isCached bool
	}{{hashEpisode, true}, {hashOther, true}, {hashUncached, false}, {hashNoFiles, true}} {
		_, err := db.Exec("INSERT INTO magnet_cache (store, hash, is_cached, modified_at) VALUES (?, ?, ?, ?)",
			store.StoreCodeTorBox, row.hash, row.isCached, now)
		require.NoError(t, err)
	}
	for _, f := range []struct {
		hash, path, sid string
		idx             int
	}{
		{hashEpisode, "/Show.S01E05.mkv", "tt1234567:1:5", 0},
		{hashEpisode, "/Show.S01E06.mkv", "tt1234567:1:6", 1},
		{hashOther, "/Show.S01E06.mkv", "tt1234567:1:6", 0},
		{hashUncached, "/Show.S01E05.mkv", "tt1234567:1:5", 0},
	} {
		_, err := db.Exec("INSERT INTO torrent_stream (h, p, i, s, sid, asid, src, vhash) VALUES (?, ?, ?, 1000, ?, '', 'tb', '')",
			f.hash, f.path, f.idx, f.sid)
		require.NoError(t, err)
	}
}

func statusByHash(mcs []MagnetCache) map[string]bool {
	result := map[string]bool{}
	for _, mc := range mcs {
		result[mc.Hash] = mc.IsCached
	}
	return result
}

// The status-only lookup must keep exactly the entries the full lookup keeps,
// both from the database and from the in-memory cache.
func TestStatusOnlyLookupMatchesFullLookup(t *testing.T) {
	setupTestDB(t)
	seedMagnetCache(t)
	hashes := []string{hashEpisode, hashOther, hashUncached, hashNoFiles}

	for _, sid := range []string{"tt1234567:1:5", ""} {
		for pass := range 2 { // database, then in-memory cache
			full, err := GetByHashes(store.StoreCodeTorBox, hashes, sid)
			require.NoError(t, err)
			status, err := GetStatusByHashes(store.StoreCodeTorBox, hashes, sid)
			require.NoError(t, err)
			require.Equal(t, statusByHash(full), statusByHash(status), "sid=%q pass=%d", sid, pass)
			for _, mc := range status {
				require.Empty(t, mc.Files, "status-only entries carry no files")
			}
		}
	}

	status, err := GetStatusByHashes(store.StoreCodeTorBox, hashes, "tt1234567:1:5")
	require.NoError(t, err)
	require.Equal(t, map[string]bool{hashEpisode: true, hashUncached: false}, statusByHash(status),
		"cached torrents without a file for the episode are refreshed, as before")
}
