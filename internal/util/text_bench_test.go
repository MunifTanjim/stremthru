package util

import "testing"

var benchTorrentTitles = []string{
	"Deadpool.2016.UHD.BluRay.2160p.TrueHD.Atmos.7.1.DV.HEVC.HYBRiD.REMUX-FraMeSToR",
	"Sherlock S01 E01 BluRay 1080p English DD 5.1 x264 ESub - mkvCinemas.mkv",
	"Interstellar (2014) [1080p] [BluRay] [5.1] [YTS.MX]",
	"[SubsPlease] Sousou no Frieren - 01 (1080p) [F02B9CEE].mkv",
	"Amélie.2001.FRENCH.1080p.BluRay.x264.DTS-HD.MA.5.1-Rémi",
	"Hodina zmizení / Weapons (2025)(CZ)[1080p] = CSFD 76%",
}

func BenchmarkParseTorrentTitle(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for _, title := range benchTorrentTitles {
			if _, err := ParseTorrentTitle(title); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkStringNormalizerNormalize(b *testing.B) {
	normalizer := NewStringNormalizer()
	b.ReportAllocs()
	for b.Loop() {
		for _, title := range benchTorrentTitles {
			normalizer.Normalize(title)
		}
	}
}

func BenchmarkFuzzyTokenSetRatio(b *testing.B) {
	normalizer := NewStringNormalizer()
	b.ReportAllocs()
	for b.Loop() {
		for _, title := range benchTorrentTitles {
			FuzzyTokenSetRatio("Deadpool", title, normalizer)
		}
	}
}

func BenchmarkMaxLevenshteinDistance(b *testing.B) {
	normalizer := NewStringNormalizer()
	b.ReportAllocs()
	for b.Loop() {
		for _, title := range benchTorrentTitles {
			MaxLevenshteinDistance(5, "Sousou no Frieren", title, normalizer)
		}
	}
}
