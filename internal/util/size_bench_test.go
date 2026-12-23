package util

import "testing"

var benchSizes = []string{
	"2.5 GB",
	"40.33 GB",
	"983.4 MB",
	"700MB",
	"1.4 GiB",
	"  12 kb ",
	"100B",
	"invalid",
	"",
}

func BenchmarkToBytes(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for _, size := range benchSizes {
			ToBytes(size)
		}
	}
}
