package cache

import (
	"strconv"
	"testing"
)

func newBenchOtterCache(b *testing.B) Cache[string] {
	b.Helper()

	prevCacheDir := cacheDir
	cacheDir = b.TempDir()
	b.Cleanup(func() {
		cacheDir = prevCacheDir
	})

	return newOtterCache[string](&CacheConfig{Name: "bench_otter", MaxSize: 1 << 16})
}

func BenchmarkOtterCache_Add(b *testing.B) {
	c := newBenchOtterCache(b)
	keys := make([]string, 1024)
	for i := range keys {
		keys[i] = "key" + strconv.Itoa(i)
	}

	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if err := c.Add(keys[i%len(keys)], "value"); err != nil {
			b.Fatal(err)
		}
		i++
	}
}

func BenchmarkOtterCache_GetHit(b *testing.B) {
	c := newBenchOtterCache(b)
	keys := make([]string, 1024)
	for i := range keys {
		keys[i] = "key" + strconv.Itoa(i)
		if err := c.Add(keys[i], "value"); err != nil {
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
	i := 0
	for b.Loop() {
		var v string
		if !c.Get(keys[i%len(keys)], &v) {
			b.Fatal("cache miss")
		}
		i++
	}
}
