package stremio_wrap

import (
	"strconv"
	"testing"

	"github.com/MunifTanjim/go-ptt"
	stremio_transformer "github.com/MunifTanjim/stremthru/internal/stremio/transformer"
	"github.com/MunifTanjim/stremthru/stremio"
)

func BenchmarkDedupeStreams(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run("n="+strconv.Itoa(n), func(b *testing.B) {
			streams := make([]WrappedStream, n)
			for i := range streams {
				streams[i] = WrappedStream{
					Stream: &stremio.Stream{Name: "stream"},
					r: &stremio_transformer.StreamExtractorResult{
						Result: &ptt.Result{},
						Hash:   strconv.Itoa((i * 7) % (n * 2 / 3)),
					},
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				dedupeStreams(streams)
			}
		})
	}
}
