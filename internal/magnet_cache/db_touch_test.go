package magnet_cache

import (
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/store"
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

const testStore = store.StoreCodeRealDebrid

// Default stale time: cached 24h, uncached 8h.

func testHash(t *testing.T) string {
	t.Helper()
	// prevWriteCache is global, so each test needs its own hash.
	sum := sha1.Sum([]byte(t.Name()))
	return hex.EncodeToString(sum[:])
}

func insertRow(t *testing.T, hash string, isCached bool, age time.Duration) {
	t.Helper()
	_, err := db.Exec("INSERT INTO magnet_cache (store, hash, is_cached, modified_at) VALUES (?, ?, ?, ?)",
		testStore, hash, isCached, db.Timestamp{Time: time.Now().Add(-age)})
	require.NoError(t, err)
}

func ageRow(t *testing.T, hash string, age time.Duration) {
	t.Helper()
	_, err := db.Exec("UPDATE magnet_cache SET modified_at = ? WHERE store = ? AND hash = ?",
		db.Timestamp{Time: time.Now().Add(-age)}, testStore, hash)
	require.NoError(t, err)
}

func queryRow(t *testing.T, hash string) (isCached bool, age time.Duration) {
	t.Helper()
	var modifiedAt db.Timestamp
	require.NoError(t, db.QueryRow("SELECT is_cached, modified_at FROM magnet_cache WHERE store = ? AND hash = ?", testStore, hash).Scan(&isCached, &modifiedAt))
	return isCached, time.Since(modifiedAt.Time)
}

func isRefreshed(age time.Duration) bool {
	return age < time.Minute
}

type touchFn func(hash string, isCached bool)

var touchFns = map[string]touchFn{
	"Touch": func(hash string, isCached bool) {
		Touch(testStore, hash, nil, isCached, true)
	},
	"BulkTouch": func(hash string, isCached bool) {
		BulkTouch(testStore, nil, map[string]bool{hash: isCached}, true)
	},
}

func TestTouchRefreshesOnlyStaleRows(t *testing.T) {
	for fnName, touch := range touchFns {
		for _, tc := range []struct {
			name          string
			isCached      bool
			age           time.Duration
			wantRefreshed bool
		}{
			{"uncached fresh", false, 1 * time.Hour, false},
			{"uncached stale", false, 9 * time.Hour, true},
			{"cached fresh", true, 10 * time.Hour, false},
			{"cached stale", true, 25 * time.Hour, true},
		} {
			t.Run(fnName+"/"+tc.name, func(t *testing.T) {
				setupTestDB(t)
				hash := testHash(t)
				insertRow(t, hash, tc.isCached, tc.age)

				touch(hash, tc.isCached)

				isCached, age := queryRow(t, hash)
				assert.Equal(t, tc.isCached, isCached)
				assert.Equal(t, tc.wantRefreshed, isRefreshed(age), "age after touch: %s", age)
			})
		}
	}
}

func TestTouchWritesStatusChange(t *testing.T) {
	for fnName, touch := range touchFns {
		t.Run(fnName, func(t *testing.T) {
			setupTestDB(t)
			hash := testHash(t)
			insertRow(t, hash, false, 1*time.Hour)

			touch(hash, true)

			isCached, age := queryRow(t, hash)
			assert.True(t, isCached)
			assert.True(t, isRefreshed(age))
		})
	}
}

// A touch that writes nothing must not let the in-memory cache skip a later
// touch: the cache does not know the real modified_at of that row.
func TestTouchRefreshesAfterSkippedWrite(t *testing.T) {
	for fnName, touch := range touchFns {
		t.Run(fnName, func(t *testing.T) {
			setupTestDB(t)
			hash := testHash(t)
			insertRow(t, hash, false, 1*time.Hour)

			touch(hash, false) // fresh, so no write
			_, age := queryRow(t, hash)
			require.False(t, isRefreshed(age))

			ageRow(t, hash, 9*time.Hour) // now stale
			touch(hash, false)

			_, age = queryRow(t, hash)
			assert.True(t, isRefreshed(age), "age after touch: %s", age)
		})
	}
}

// After a real write, the in-memory cache knows that the row is fresh and
// skips the next touch with the same status.
func TestTouchSkipsAfterWrite(t *testing.T) {
	for fnName, touch := range touchFns {
		t.Run(fnName, func(t *testing.T) {
			setupTestDB(t)
			hash := testHash(t)
			insertRow(t, hash, false, 9*time.Hour)

			touch(hash, false) // stale, so a write
			_, age := queryRow(t, hash)
			require.True(t, isRefreshed(age))

			// Change the row behind the cache. A skipped touch leaves it as is.
			ageRow(t, hash, 9*time.Hour)
			touch(hash, false)

			_, age = queryRow(t, hash)
			assert.False(t, isRefreshed(age), "touch must be skipped by the in-memory cache")
		})
	}
}

// A reader can put a stale copy in the read cache after another writer
// refreshed the row. The touch then writes nothing, and it must still drop the
// stale copy. Otherwise every read sees a stale row until the copy expires.
func TestTouchWithoutWriteDropsStaleReadCache(t *testing.T) {
	for fnName, touch := range touchFns {
		t.Run(fnName, func(t *testing.T) {
			setupTestDB(t)
			hash := testHash(t)
			insertRow(t, hash, false, 1*time.Hour)

			key := writeCacheKey(testStore, hash)
			magnetInfoByHashCache.Add(key, MagnetCache{
				Store:      testStore,
				Hash:       hash,
				IsCached:   false,
				ModifiedAt: db.Timestamp{Time: time.Now().Add(-9 * time.Hour)},
			})
			t.Cleanup(func() { magnetInfoByHashCache.Remove(key) })

			touch(hash, false) // fresh in the DB, so no write
			_, age := queryRow(t, hash)
			require.False(t, isRefreshed(age))

			mcs, err := GetByHashes(testStore, []string{hash}, "")
			require.NoError(t, err)
			require.Len(t, mcs, 1)
			assert.False(t, mcs[0].IsStale(), "read must not return the stale copy")
		})
	}
}

// SQLite stores modified_at in whole seconds. A cutoff with a fraction makes
// IsStale and the touch WHERE clause disagree for up to one second.
func TestStaleCutoffIsWholeSecond(t *testing.T) {
	for _, isCached := range []bool{true, false} {
		assert.Zero(t, staleCutoff(testStore, isCached).Nanosecond())
	}
}

// In a batch with fresh, stale and new rows, the in-memory cache must keep the
// rows that were written, and only those.
func TestBulkTouchMixedBatchRecordsWrittenRows(t *testing.T) {
	setupTestDB(t)
	fresh, stale, added := testHash(t)+"-fresh", testHash(t)+"-stale", testHash(t)+"-added"
	insertRow(t, fresh, false, 1*time.Hour)
	insertRow(t, stale, false, 9*time.Hour)

	BulkTouch(testStore, nil, map[string]bool{fresh: false, stale: false, added: false}, true)

	for _, hash := range []string{stale, added} {
		_, age := queryRow(t, hash)
		require.True(t, isRefreshed(age), "%s must be written", hash)
		assert.True(t, canSkipWrite(writeCacheKey(testStore, hash), false, staleCutoff(testStore, false)), "%s must be in the write cache", hash)
	}
	_, age := queryRow(t, fresh)
	require.False(t, isRefreshed(age), "fresh row must not be written")
	assert.False(t, canSkipWrite(writeCacheKey(testStore, fresh), false, staleCutoff(testStore, false)), "fresh row must not be in the write cache")

	// Age all rows behind the cache. The next touch skips the written rows and
	// refreshes the row that was not in the cache.
	for _, hash := range []string{fresh, stale, added} {
		ageRow(t, hash, 9*time.Hour)
	}
	BulkTouch(testStore, nil, map[string]bool{fresh: false, stale: false, added: false}, true)

	_, age = queryRow(t, fresh)
	assert.True(t, isRefreshed(age), "fresh row must be refreshed")
	for _, hash := range []string{stale, added} {
		_, age := queryRow(t, hash)
		assert.False(t, isRefreshed(age), "%s must be skipped by the write cache", hash)
	}
}

// A touch must not be lost when another writer holds the SQLite lock for a
// short time.
func TestTouchRetriesWhenDatabaseIsLocked(t *testing.T) {
	path := t.TempDir() + "/test.db"

	sqlDB, err := sql.Open("sqlite3", path+"?_busy_timeout=0")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/sqlite"))
	db.SetForTesting(sqlDB, t.Cleanup)

	other, err := sql.Open("sqlite3", path+"?_busy_timeout=0")
	require.NoError(t, err)
	t.Cleanup(func() { other.Close() })
	other.SetMaxOpenConns(1)

	conn, err := other.Conn(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	_, err = conn.ExecContext(t.Context(), "BEGIN IMMEDIATE")
	require.NoError(t, err)

	released := make(chan struct{})
	go func() {
		time.Sleep(500 * time.Millisecond)
		conn.ExecContext(t.Context(), "ROLLBACK")
		close(released)
	}()

	hash := testHash(t)
	Touch(testStore, hash, nil, true, true)
	<-released

	isCached, age := queryRow(t, hash)
	assert.True(t, isCached)
	assert.Less(t, age, time.Minute)
}
