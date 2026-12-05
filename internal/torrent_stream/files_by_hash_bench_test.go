package torrent_stream

import (
	"crypto/sha1"
	"encoding/hex"
	"strconv"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/cache"
)

// benchCacheKind names the backend of the package caches: they are Redis
// caches when STREMTHRU_REDIS_URI is set, in-memory caches otherwise.
func benchCacheKind() string {
	if _, ok := filesByHashCache.(*cache.RedisCache[Files]); ok {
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

func benchFiles(hash string) Files {
	files := make(Files, 3)
	for i := range files {
		files[i] = File{
			Path:   "/Show.Name.S01.1080p.WEB-DL/Show.Name.S01E0" + strconv.Itoa(i+1) + ".1080p.WEB-DL.mkv",
			Idx:    i,
			Size:   int64(1_500_000_000 + i),
			Name:   "Show.Name.S01E0" + strconv.Itoa(i+1) + ".1080p.WEB-DL.mkv",
			SId:    "tt1234567:1:" + strconv.Itoa(i+1),
			Source: "dht",
		}
	}
	return files
}

func BenchmarkGetFilesByHashes_CacheHit(b *testing.B) {
	b.Run(benchCacheKind(), func(b *testing.B) {
		hashes := benchHashes("bench-files-by-hash-", 100)
		for _, hash := range hashes {
			if err := filesByHashCache.Add(hash, benchFiles(hash)); err != nil {
				b.Fatal(err)
			}
		}

		b.ReportAllocs()
		for b.Loop() {
			byHash, err := GetFilesByHashes(hashes)
			if err != nil {
				b.Fatal(err)
			}
			if len(byHash) != len(hashes) {
				b.Fatalf("got %d hashes, want %d", len(byHash), len(hashes))
			}
		}
	})
}
