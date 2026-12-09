package stremio_transformer

import (
	"testing"

	"github.com/MunifTanjim/stremthru/stremio"
)

func BenchmarkStreamTemplateDefaultExecute(b *testing.B) {
	data := makeTemplateBenchData()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := StreamTemplateDefault.Execute(&stremio.Stream{}, data); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStreamTemplateDefaultExecute500(b *testing.B) {
	data := make([]*StreamExtractorResult, 500)
	for i := range data {
		data[i] = makeTemplateBenchData()
		data[i].Seeders = i
	}
	streams := make([]stremio.Stream, len(data))
	b.ReportAllocs()
	for b.Loop() {
		for i := range data {
			streams[i] = stremio.Stream{}
			if _, err := StreamTemplateDefault.Execute(&streams[i], data[i]); err != nil {
				b.Fatal(err)
			}
		}
	}
}
