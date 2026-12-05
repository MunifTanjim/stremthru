package usenet_pool

import (
	"testing"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/usenet/nzb"
)

var benchGroups = []string{"alt.binaries.test"}

func BenchmarkFetchSegment_CacheHit(b *testing.B) {
	cache := newMockSegmentCache()
	segment := nzb.Segment{MessageId: "seg1@bench", Bytes: 740000, Number: 1}
	cache.Prepopulate(segment.MessageId, SegmentData{
		Body:      makeSegmentBytes(1, benchPartSize),
		ByteRange: ByteRange{Start: 0, End: benchPartSize},
		FileSize:  100 * benchPartSize,
		Size:      benchPartSize,
	})
	p := &Pool{Log: logger.Scoped("bench/usenet/pool"), segmentCache: cache}
	ctx := b.Context()

	b.ReportAllocs()
	for b.Loop() {
		data, err := p.fetchSegment(ctx, &segment, benchGroups)
		if err != nil {
			b.Fatal(err)
		}
		if len(data.Body) != benchPartSize {
			b.Fatal("short body")
		}
	}
}
