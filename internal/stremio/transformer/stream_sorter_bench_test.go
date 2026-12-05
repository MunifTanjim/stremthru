package stremio_transformer

import (
	"strconv"
	"strings"
	"testing"

	"github.com/MunifTanjim/go-ptt"
)

type benchSortableStream struct {
	r *StreamExtractorResult
}

func (s benchSortableStream) IsSortable() bool {
	return s.r != nil
}

func (s benchSortableStream) GetQuality() string {
	return s.r.Quality
}

func (s benchSortableStream) GetResolution() string {
	return s.r.Resolution
}

func (s benchSortableStream) GetSize() string {
	if s.r.File.Size != "" {
		return s.r.File.Size
	}
	return s.r.Size
}

func (s benchSortableStream) GetHDR() string {
	return strings.Join(s.r.HDR, "|")
}

func makeSortBenchStreams(n int) []benchSortableStream {
	resolutions := []string{"2160p", "1080p", "1080p", "720p", "4k", "480p", ""}
	qualities := []string{"BluRay REMUX", "BluRay", "WEB-DL", "WEBRip", "HDTV", "BDRip", "CAM", ""}
	sizes := []string{"2.5 GB", "2.5 GB", "1.4 GB", "700 MB", "40.33 GB", "983.4 MB", "", "invalid"}
	hdrs := [][]string{nil, {"DV"}, {"HDR10", "DV"}, {"HDR10+"}}

	items := make([]benchSortableStream, n)
	for i := range items {
		if i%37 == 36 {
			continue
		}
		r := &StreamExtractorResult{
			Result: &ptt.Result{
				Resolution: resolutions[(i*7)%len(resolutions)],
				Quality:    qualities[(i*5)%len(qualities)],
				Size:       sizes[(i*3)%len(sizes)],
				HDR:        hdrs[(i*11)%len(hdrs)],
			},
		}
		if i%4 == 0 {
			r.File.Size = sizes[(i*13)%len(sizes)]
		}
		items[i] = benchSortableStream{r: r}
	}
	return items
}

func BenchmarkSortStreams(b *testing.B) {
	for _, config := range []string{"", "hdr,-size,quality"} {
		name := config
		if name == "" {
			name = "default"
		}
		for _, n := range []int{100, 500, 1000} {
			b.Run(name+"/n="+strconv.Itoa(n), func(b *testing.B) {
				items := makeSortBenchStreams(n)
				work := make([]benchSortableStream, n)
				b.ReportAllocs()
				for b.Loop() {
					copy(work, items)
					SortStreams(work, config)
				}
			})
		}
	}
}
