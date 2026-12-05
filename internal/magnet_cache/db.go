package magnet_cache

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/MunifTanjim/stremthru/internal/cache"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/torrent_stream"
	"github.com/MunifTanjim/stremthru/store"
)

const TableName = "magnet_cache"

var Column = struct {
	Store      string
	Hash       string
	IsCached   string
	ModifiedAt string
}{
	Store:      "store",
	Hash:       "hash",
	IsCached:   "is_cached",
	ModifiedAt: "modified_at",
}

var mcLog = logger.Scoped(TableName)

type MagnetCache struct {
	Store      store.StoreCode
	Hash       string
	IsCached   bool
	ModifiedAt db.Timestamp
	Files      torrent_stream.Files
}

func staleCutoff(storeCode store.StoreCode, isCached bool) time.Time {
	staleTime := config.StoreContentCachedStaleTime.GetStaleTime(isCached, string(storeCode.Name()))
	// SQLite stores modified_at in whole seconds. Truncation makes IsStale
	// agree with the touch WHERE clause, which compares against this value.
	return time.Now().Add(-staleTime).Truncate(time.Second)
}

func (mc MagnetCache) IsStale() bool {
	return mc.ModifiedAt.Before(staleCutoff(mc.Store, mc.IsCached))
}

var magnetInfoByHashCache = cache.NewCache[MagnetCache](&cache.CacheConfig{
	Name:     "magnet_cache:info_by_hash",
	Lifetime: 2 * time.Hour,
	MaxSize:  200_000,
})

var getReadCacheHitCount atomic.Int64
var getReadCacheMissCount atomic.Int64

func GetReadCacheStats() (hit int64, miss int64) {
	return getReadCacheHitCount.Load(), getReadCacheMissCount.Load()
}

func matchesSidFilter(mc *MagnetCache, sid string) bool {
	if sid == "" || !mc.IsCached {
		return true
	}
	for _, f := range mc.Files {
		if f.SId == sid || f.SId == "*" {
			return true
		}
	}
	return false
}

var query_get_by_hashes = fmt.Sprintf(
	`SELECT %s FROM %s WHERE %s = ? AND %s IN `,
	db.JoinColumnNames(
		Column.Store,
		Column.Hash,
		Column.IsCached,
		Column.ModifiedAt,
	),
	TableName,
	Column.Store,
	Column.Hash,
)

func GetByHashes(storeCode store.StoreCode, hashes []string, sid string) ([]MagnetCache, error) {
	if len(hashes) == 0 {
		return []MagnetCache{}, nil
	}

	filesByHash, err := torrent_stream.GetFilesByHashes(hashes)
	if err != nil {
		return nil, err
	}

	mcs := []MagnetCache{}
	var missedHashes []string

	cacheKeys := make([]string, len(hashes))
	for i, hash := range hashes {
		cacheKeys[i] = writeCacheKey(storeCode, hash)
	}
	magnetInfoByHashCache.GetMany(cacheKeys, func(i int, cached MagnetCache, found bool) {
		if found {
			getReadCacheHitCount.Add(1)
			if files, ok := filesByHash[cached.Hash]; ok && len(files) > 0 {
				cached.Files = files
			}
			if matchesSidFilter(&cached, sid) {
				mcs = append(mcs, cached)
			}
		} else {
			missedHashes = append(missedHashes, hashes[i])
		}
	})

	getReadCacheMissCount.Add(int64(len(missedHashes)))

	if len(missedHashes) == 0 {
		return mcs, nil
	}

	args_len := len(missedHashes) + 1
	arg_idx := 0
	args := make([]any, args_len)

	query := query_get_by_hashes

	args[arg_idx] = storeCode
	arg_idx += 1
	hashPlaceholders := make([]string, len(missedHashes))
	for i, hash := range missedHashes {
		hashPlaceholders[i] = "?"
		args[arg_idx+i] = hash
	}

	query += "(" + strings.Join(hashPlaceholders, ",") + ")"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		smc := MagnetCache{}
		if err := rows.Scan(&smc.Store, &smc.Hash, &smc.IsCached, &smc.ModifiedAt); err != nil {
			return nil, err
		}

		cacheKey := writeCacheKey(storeCode, smc.Hash)
		magnetInfoByHashCache.Add(cacheKey, smc)

		if files, ok := filesByHash[smc.Hash]; ok && len(files) > 0 {
			smc.Files = files
		}

		if matchesSidFilter(&smc, sid) {
			mcs = append(mcs, smc)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return mcs, nil
}

// prevWrite is the last write of a row by this process. The in-memory cache
// holds an entry only when the row was written, so that WrittenAt is the real
// modified_at of the row.
type prevWrite struct {
	IsCached  bool
	WrittenAt time.Time
}

var prevWriteCache = cache.NewLRUCache[prevWrite](&cache.CacheConfig{
	Name:     "magnet_cache:prev_write",
	Lifetime: 4 * time.Hour,
	MaxSize:  200_000,
})

var writeCacheHitCount atomic.Int64
var writeCacheMissCount atomic.Int64

func GetWriteCacheStats() (hit int64, miss int64) {
	return writeCacheHitCount.Load(), writeCacheMissCount.Load()
}

func writeCacheKey(storeCode store.StoreCode, hash string) string {
	return string(storeCode) + ":" + hash
}

// canSkipWrite reports if the row is known to have the same status and to be
// fresh, so that a write would change nothing. If this process did not write
// the row, the last read of the row gives its real modified_at.
func canSkipWrite(cacheKey string, isCached bool, cutoff time.Time) bool {
	if skip, known := canSkipWriteByPrevWrite(cacheKey, isCached, cutoff); known {
		return skip
	}
	var read MagnetCache
	return magnetInfoByHashCache.Get(cacheKey, &read) && canSkipWriteByRead(&read, isCached, cutoff)
}

// canSkipWriteByPrevWrite is canSkipWrite for a row that this process wrote,
// known is false for other rows.
func canSkipWriteByPrevWrite(cacheKey string, isCached bool, cutoff time.Time) (skip, known bool) {
	var prev prevWrite
	if prevWriteCache.Get(cacheKey, &prev) {
		return prev.IsCached == isCached && prev.WrittenAt.After(cutoff), true
	}
	return false, false
}

// canSkipWriteByRead is canSkipWrite for a row from the read cache.
func canSkipWriteByRead(read *MagnetCache, isCached bool, cutoff time.Time) bool {
	return read.IsCached == isCached && !read.ModifiedAt.Before(cutoff)
}

// touchRows runs a touch upsert and returns the hashes of the rows that it
// inserted or updated. The WHERE clause skips fresh rows with the same status,
// and RETURNING does not return those rows. SQLite can report SQLITE_BUSY from
// Query or from the first rows.Next, so the retry covers the scan too.
func touchRows(query string, args []any) (written map[string]struct{}, err error) {
	err = db.RetryOnBusy(func() error {
		written, err = scanTouchRows(query, args)
		return err
	})
	return written, err
}

func scanTouchRows(query string, args []any) (map[string]struct{}, error) {
	rows, err := db.QueryPrimary(query+" RETURNING hash", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	written := map[string]struct{}{}
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		written[hash] = struct{}{}
	}
	return written, rows.Err()
}

// recordWrites updates the in-memory caches after a touch. A written row is
// fresh now. A row that was not written is fresh too, but its real modified_at
// is not known, so it gets no entry. The read cache can hold a stale copy of
// either row, so the read cache entry is removed in both cases.
func recordWrites(storeCode store.StoreCode, hashes []string, isCached bool, written map[string]struct{}) {
	now := time.Now()
	keys := make([]string, len(hashes))
	for i, hash := range hashes {
		keys[i] = writeCacheKey(storeCode, hash)
	}
	magnetInfoByHashCache.RemoveMany(keys)
	for i, hash := range hashes {
		if _, ok := written[hash]; ok {
			prevWriteCache.Add(keys[i], prevWrite{IsCached: isCached, WrittenAt: now})
		} else {
			prevWriteCache.Remove(keys[i])
		}
	}
}

func Touch(storeCode store.StoreCode, hash string, files torrent_stream.Files, isCached bool, skipFileTracking bool) {
	cacheKey := writeCacheKey(storeCode, hash)
	cutoff := staleCutoff(storeCode, isCached)
	if canSkipWrite(cacheKey, isCached, cutoff) {
		writeCacheHitCount.Add(1)
	} else {
		writeCacheMissCount.Add(1)
		is_cached := db.BooleanFalse
		if isCached {
			is_cached = db.BooleanTrue
		}
		query := query_bulk_touch_before_values + "(?,?," + is_cached + ")" + query_bulk_touch_on_conflict
		written, err := touchRows(query, []any{storeCode, hash, db.Timestamp{Time: cutoff}})
		if err != nil {
			mcLog.Error("failed to touch", "error", err)
			return
		}
		recordWrites(storeCode, []string{hash}, isCached, written)
	}
	if !skipFileTracking {
		torrent_stream.TrackFiles(storeCode, map[string]torrent_stream.Files{hash: files})
	}
}

var query_bulk_touch_before_values = fmt.Sprintf(
	"INSERT INTO %s (store,hash,is_cached) VALUES ",
	TableName,
)
var query_bulk_touch_on_conflict = fmt.Sprintf(
	` ON CONFLICT (store, hash) DO UPDATE SET is_cached = EXCLUDED.is_cached, modified_at = %s WHERE %s.is_cached != EXCLUDED.is_cached OR %s.modified_at < ?`,
	db.CurrentTimestamp,
	TableName,
	TableName,
)

func BulkTouch(storeCode store.StoreCode, filesByHash map[string]torrent_stream.Files, cached map[string]bool, skipFileTracking bool) {
	var hit_query strings.Builder
	hit_query.WriteString(query_bulk_touch_before_values)
	hit_placeholder := "(?,?,true)"
	hit_count := 0

	var miss_query strings.Builder
	miss_query.WriteString(query_bulk_touch_before_values)
	miss_placeholder := "(?,?,false)"
	miss_count := 0

	var hit_args []any
	var miss_args []any

	if cached == nil {
		cached = map[string]bool{}
	}

	for hash, files := range filesByHash {
		if len(files) > 0 {
			cached[hash] = true
		}
	}

	hitHashes := []string{}
	missHashes := []string{}

	hitCutoff := staleCutoff(storeCode, true)
	missCutoff := staleCutoff(storeCode, false)

	// The rows that this process did not write are looked up in the read
	// cache all at once. They go first in touches, in the order of readKeys.
	type touch struct {
		hash     string
		isCached bool
		skip     bool
	}
	touches := make([]touch, len(cached))
	readKeys := make([]string, 0, len(cached))
	known := len(touches)
	for hash, is_cached := range cached {
		cacheKey := writeCacheKey(storeCode, hash)
		cutoff := missCutoff
		if is_cached {
			cutoff = hitCutoff
		}
		if skip, ok := canSkipWriteByPrevWrite(cacheKey, is_cached, cutoff); ok {
			known--
			touches[known] = touch{hash: hash, isCached: is_cached, skip: skip}
		} else {
			touches[len(readKeys)] = touch{hash: hash, isCached: is_cached}
			readKeys = append(readKeys, cacheKey)
		}
	}
	magnetInfoByHashCache.GetMany(readKeys, func(i int, read MagnetCache, found bool) {
		t := &touches[i]
		cutoff := missCutoff
		if t.isCached {
			cutoff = hitCutoff
		}
		t.skip = found && canSkipWriteByRead(&read, t.isCached, cutoff)
	})

	for _, t := range touches {
		hash, is_cached := t.hash, t.isCached
		if t.skip {
			writeCacheHitCount.Add(1)
			continue
		}

		writeCacheMissCount.Add(1)
		if !is_cached {
			if miss_count > 0 {
				miss_query.WriteString(",")
			}
			miss_query.WriteString(miss_placeholder)
			miss_args = append(miss_args, storeCode, hash)
			miss_count++
			missHashes = append(missHashes, hash)
		} else {
			if hit_count > 0 {
				hit_query.WriteString(",")
			}
			hit_query.WriteString(hit_placeholder)
			hit_args = append(hit_args, storeCode, hash)
			hit_count++
			hitHashes = append(hitHashes, hash)
		}
	}

	if hit_count > 0 {
		hit_query.WriteString(query_bulk_touch_on_conflict)
		hit_args = append(hit_args, db.Timestamp{Time: hitCutoff})
		written, err := touchRows(hit_query.String(), hit_args)
		if err != nil {
			mcLog.Error("failed to touch hits", "error", err)
		} else {
			recordWrites(storeCode, hitHashes, true, written)
		}
	}

	if !skipFileTracking && len(filesByHash) > 0 {
		torrent_stream.TrackFiles(storeCode, filesByHash)
	}

	if miss_count > 0 {
		miss_query.WriteString(query_bulk_touch_on_conflict)
		miss_args = append(miss_args, db.Timestamp{Time: missCutoff})
		written, err := touchRows(miss_query.String(), miss_args)
		if err != nil {
			mcLog.Error("failed to touch misses", "error", err)
		} else {
			recordWrites(storeCode, missHashes, false, written)
		}
	}
}
