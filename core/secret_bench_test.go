package core

import (
	"testing"
)

const benchSecret = "Zx9pQ2rT7vW4yB1nM8kL3jH6gF5dS0a"

const benchLink = "https://download.example-debrid.com/d/ABCDEFGHIJKLMNOP/Some.Movie.Title.2024.2160p.WEB-DL.DDP5.1.Atmos.DV.HDR.H.265-GROUP.mkv"

func BenchmarkEncrypt(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Encrypt(benchSecret, benchLink); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecrypt(b *testing.B) {
	enc, err := Encrypt(benchSecret, benchLink)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Decrypt(benchSecret, enc); err != nil {
			b.Fatal(err)
		}
	}
}
