package usenet_pool

import (
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/usenet/nzb"
)

const (
	benchSegmentCount = 32
	benchReadSize     = 32 * 1024
	benchBufferSize   = 32 << 20
)

// decodingSegmentCache serves every Get with a copy of the body, as a disk
// cache that reads and decodes a stored segment does.
type decodingSegmentCache struct {
	*mockSegmentCache
}

func (c decodingSegmentCache) Get(messageId string) (SegmentData, bool) {
	data, ok := c.mockSegmentCache.Get(messageId)
	if ok {
		data.Body = slices.Clone(data.Body)
	}
	return data, ok
}

// newBenchFile fills cache with every segment of a file of benchSegmentCount
// segments of benchPartSize bytes, so streams read it without a provider,
// and returns its segments and contents.
func newBenchFile(b *testing.B, cache *mockSegmentCache) ([]nzb.Segment, []byte) {
	b.Helper()

	content := make([]byte, 0, benchSegmentCount*benchPartSize)
	for num := 1; num <= benchSegmentCount; num++ {
		content = append(content, makeSegmentBytes(num, benchPartSize)...)
	}
	return addBenchFile(b, cache, "seg", content), content
}

// addBenchFile fills cache with content cut into segments of benchPartSize
// bytes, with message ids that start with prefix, and returns the segments.
// It sets 8 connections per stream for the benchmark.
func addBenchFile(b *testing.B, cache *mockSegmentCache, prefix string, content []byte) []nzb.Segment {
	b.Helper()

	maxConnectionPerStream := config.Newz.MaxConnectionPerStream
	config.Newz.MaxConnectionPerStream = 8
	b.Cleanup(func() {
		config.Newz.MaxConnectionPerStream = maxConnectionPerStream
	})

	fileSize := int64(len(content))
	segments := []nzb.Segment{}
	for start := int64(0); start < fileSize; start += benchPartSize {
		end := min(start+benchPartSize, fileSize)
		num := len(segments) + 1
		messageId := fmt.Sprintf("%s%d@bench", prefix, num)
		cache.Prepopulate(messageId, SegmentData{
			Body:      content[start:end:end],
			ByteRange: ByteRange{Start: start, End: end},
			FileSize:  fileSize,
			Size:      end - start,
		})
		// The encoded size, a few percent above the decoded one.
		segments = append(segments, nzb.Segment{MessageId: messageId, Bytes: (end - start) * 103 / 100, Number: num})
	}
	return segments
}

func newBenchPool(cache SegmentCache) *Pool {
	return &Pool{Log: logger.Scoped("bench/usenet/pool"), segmentCache: cache}
}

func BenchmarkSegmentsStream_Read(b *testing.B) {
	cache := newMockSegmentCache()
	segments, content := newBenchFile(b, cache)
	p := newBenchPool(cache)
	ctx := b.Context()
	buf := make([]byte, benchReadSize)

	b.SetBytes(int64(len(content)))
	b.ReportAllocs()
	for b.Loop() {
		stream := NewSegmentsStream(ctx, p, segments, benchGroups, benchBufferSize)
		n, err := io.CopyBuffer(io.Discard, struct{ io.Reader }{stream}, buf)
		stream.Close()
		if err != nil || n != int64(len(content)) {
			b.Fatalf("read %d bytes, err %v", n, err)
		}
	}
}

func BenchmarkFileStream_Read(b *testing.B) {
	cache := newMockSegmentCache()
	segments, content := newBenchFile(b, cache)
	p := newBenchPool(cache)
	file := &nzb.File{Segments: segments, Groups: benchGroups}
	ctx := b.Context()
	buf := make([]byte, benchReadSize)

	b.SetBytes(int64(len(content)))
	b.ReportAllocs()
	for b.Loop() {
		stream, err := NewFileStream(ctx, p, file, benchBufferSize)
		if err != nil {
			b.Fatal(err)
		}
		n, err := io.CopyBuffer(io.Discard, struct{ io.Reader }{stream}, buf)
		stream.Close()
		if err != nil || n != int64(len(content)) {
			b.Fatalf("read %d bytes, err %v", n, err)
		}
	}
}

// BenchmarkFileStream_ReadAtRandom reads 32 KB at random offsets, as a player
// that seeks does.
func BenchmarkFileStream_ReadAtRandom(b *testing.B) {
	cache := newMockSegmentCache()
	segments, content := newBenchFile(b, cache)
	p := newBenchPool(cache)
	file := &nzb.File{Segments: segments, Groups: benchGroups}

	stream, err := NewFileStream(b.Context(), p, file, benchBufferSize)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { stream.Close() })

	rng := rand.New(rand.NewPCG(1, 2))
	offsets := make([]int64, 1024)
	for i := range offsets {
		offsets[i] = rng.Int64N(int64(len(content) - benchReadSize))
	}
	buf := make([]byte, benchReadSize)

	b.SetBytes(benchReadSize)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		off := offsets[i%len(offsets)]
		i++
		n, err := stream.ReadAt(buf, off)
		if err != nil || n != benchReadSize {
			b.Fatalf("read %d bytes at %d, err %v", n, off, err)
		}
	}
}

// BenchmarkStreamLargestFile_Open opens a plain file and reads its first 32
// KB, as each request for a file does, from a cache that decodes a stored
// segment on each hit. The read-ahead budget is one segment, so the
// benchmark measures the open rather than the read-ahead.
func BenchmarkStreamLargestFile_Open(b *testing.B) {
	cache := newMockSegmentCache()
	segments, _ := newBenchFile(b, cache)
	p := newBenchPool(decodingSegmentCache{cache})
	nzbDoc := createTestNZB(nzb.File{
		Subject:  fmt.Sprintf(`Bench - "bench.mkv" yEnc (1/%d)`, len(segments)),
		Segments: segments,
		Groups:   benchGroups,
	})
	ctx := b.Context()
	buf := make([]byte, benchReadSize)

	b.ReportAllocs()
	for b.Loop() {
		stream, err := p.StreamLargestFile(ctx, nzbDoc, &StreamConfig{SegmentBufferSize: benchPartSize})
		if err != nil {
			b.Fatal(err)
		}
		if _, err := io.ReadFull(stream, buf); err != nil {
			b.Fatal(err)
		}
		stream.Close()
	}
}
