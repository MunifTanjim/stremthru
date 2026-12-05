package stremio_watched_bitfield

import "testing"

func newBenchBitField8() *BitField8 {
	bf := NewBitField8(500)
	for i := 0; i < 500; i += 3 {
		bf.Set(i, true)
	}
	return bf
}

func BenchmarkBitField8MarshalText(b *testing.B) {
	bf := newBenchBitField8()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := bf.MarshalText(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBitField8UnmarshalText(b *testing.B) {
	text, err := newBenchBitField8().MarshalText()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		var bf BitField8
		if err := bf.UnmarshalText(text); err != nil {
			b.Fatal(err)
		}
	}
}
