package cache

import (
	"strconv"
	"testing"
)

// benchSegment has the shape of a usenet segment cache value.
type benchSegment struct {
	Body      []byte
	ByteRange struct{ Start, End int64 }
	FileSize  int64
	Size      int64
}

func (s benchSegment) CacheSize() int64 {
	return s.Size
}

const benchSegmentSize = 716800

func newBenchDiskBackedCache(b *testing.B) Cache[benchSegment] {
	b.Helper()

	prevCacheDir := cacheDir
	cacheDir = b.TempDir()
	b.Cleanup(func() {
		cacheDir = prevCacheDir
	})

	return newDiskBackedCache[benchSegment](&CacheConfig{
		Name:       "bench_segment",
		MaxSize:    1 << 30,
		DiskBacked: true,
	})
}

func newBenchSegment(seed int) benchSegment {
	body := make([]byte, benchSegmentSize)
	for i := range body {
		body[i] = byte(seed*31 + i)
	}
	v := benchSegment{Body: body, FileSize: 100 * benchSegmentSize, Size: benchSegmentSize}
	v.ByteRange.Start = int64(seed) * benchSegmentSize
	v.ByteRange.End = v.ByteRange.Start + benchSegmentSize
	return v
}

func BenchmarkDiskBackedCache_Add(b *testing.B) {
	c := newBenchDiskBackedCache(b)
	v := newBenchSegment(1)
	keys := make([]string, 16)
	for i := range keys {
		keys[i] = "seg" + strconv.Itoa(i) + "@bench"
	}

	b.SetBytes(benchSegmentSize)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if err := c.Add(keys[i%len(keys)], v); err != nil {
			b.Fatal(err)
		}
		i++
	}
}

func BenchmarkDiskBackedCache_GetHit(b *testing.B) {
	c := newBenchDiskBackedCache(b)
	v := newBenchSegment(1)
	if err := c.Add("seg@bench", v); err != nil {
		b.Fatal(err)
	}

	b.SetBytes(benchSegmentSize)
	b.ReportAllocs()
	for b.Loop() {
		var got benchSegment
		if !c.Get("seg@bench", &got) || len(got.Body) != benchSegmentSize {
			b.Fatal("cache miss")
		}
	}
}

func BenchmarkDiskBackedCache_GetMiss(b *testing.B) {
	c := newBenchDiskBackedCache(b)
	if err := c.Add("seg@bench", newBenchSegment(1)); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		var got benchSegment
		if c.Get("missing@bench", &got) {
			b.Fatal("unexpected hit")
		}
	}
}
