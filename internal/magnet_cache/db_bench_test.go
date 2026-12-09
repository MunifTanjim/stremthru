package magnet_cache

import (
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"strconv"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/cache"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/torrent_stream"
	"github.com/pressly/goose/v3"
)

// benchCacheKind names the backend of the package caches: they are Redis
// caches when STREMTHRU_REDIS_URI is set, in-memory caches otherwise.
func benchCacheKind() string {
	if _, ok := magnetInfoByHashCache.(*cache.RedisCache[MagnetCache]); ok {
		return "redis"
	}
	return "memory"
}

func benchHashes(prefix string, n int) []string {
	hashes := make([]string, n)
	for i := range hashes {
		sum := sha1.Sum([]byte(prefix + strconv.Itoa(i)))
		hashes[i] = hex.EncodeToString(sum[:])
	}
	return hashes
}

func setupBenchDB(b *testing.B) {
	b.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("sqlite"); err != nil {
		b.Fatal(err)
	}
	if err := goose.Up(sqlDB, "../../migrations/sqlite"); err != nil {
		b.Fatal(err)
	}

	db.SetForTesting(sqlDB, b.Cleanup)
}

// warmReadCache fills the read cache as GetByHashes does after reading fresh
// rows, half of them cached.
func warmReadCache(b *testing.B, hashes []string) {
	b.Helper()
	now := time.Now()
	for i, hash := range hashes {
		mc := MagnetCache{Store: testStore, Hash: hash, IsCached: i%2 == 0, ModifiedAt: db.Timestamp{Time: now}}
		if err := magnetInfoByHashCache.Add(writeCacheKey(testStore, hash), mc); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetByHashes_CacheHit(b *testing.B) {
	b.Run(benchCacheKind(), func(b *testing.B) {
		hashes := benchHashes("bench-get-by-hashes-", 100)
		warmReadCache(b, hashes)
		// Every hash has files, which GetFilesByHashes reads once and caches.
		setupBenchDB(b)
		items := make([]torrent_stream.InsertData, 0, 3*len(hashes))
		for _, hash := range hashes {
			for i := range 3 {
				items = append(items, torrent_stream.InsertData{Hash: hash, File: torrent_stream.File{
					Path:   "/Show.Name.S01.1080p.WEB-DL/Show.Name.S01E0" + strconv.Itoa(i+1) + ".mkv",
					Idx:    i,
					Size:   int64(1_500_000_000 + i),
					SId:    "tt1234567:1:" + strconv.Itoa(i+1),
					Source: "dht",
				}})
			}
		}
		if err := torrent_stream.Record(items, false); err != nil {
			b.Fatal(err)
		}
		if filesByHash, err := torrent_stream.GetFilesByHashes(hashes); err != nil || len(filesByHash) != len(hashes) {
			b.Fatalf("got %d hashes with files, want %d: %v", len(filesByHash), len(hashes), err)
		}

		b.ReportAllocs()
		for b.Loop() {
			mcs, err := GetByHashes(testStore, hashes, "")
			if err != nil {
				b.Fatal(err)
			}
			if len(mcs) != len(hashes) {
				b.Fatalf("got %d rows, want %d", len(mcs), len(hashes))
			}
		}
	})
}

func BenchmarkBulkTouch_SkipFresh(b *testing.B) {
	b.Run(benchCacheKind(), func(b *testing.B) {
		hashes := benchHashes("bench-bulk-touch-skip-", 100)
		warmReadCache(b, hashes)
		cached := make(map[string]bool, len(hashes))
		for i, hash := range hashes {
			cached[hash] = i%2 == 0
		}

		b.ReportAllocs()
		for b.Loop() {
			BulkTouch(testStore, nil, cached, true)
		}
	})
}

func BenchmarkBulkTouch_Write(b *testing.B) {
	b.Run(benchCacheKind(), func(b *testing.B) {
		setupBenchDB(b)
		hashes := benchHashes("bench-bulk-touch-write-", 100)
		cached := [2]map[string]bool{make(map[string]bool, len(hashes)), make(map[string]bool, len(hashes))}
		for _, hash := range hashes {
			cached[0][hash] = false
			cached[1][hash] = true
		}

		// Each run flips the status of every row, so every row is written.
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			BulkTouch(testStore, nil, cached[i%2], true)
			i++
		}
	})
}
