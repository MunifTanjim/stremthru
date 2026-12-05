package shared

import (
	"net/http"
	"testing"
)

func benchClientRequestHeader() http.Header {
	return http.Header{
		"Accept":           {"*/*"},
		"Accept-Encoding":  {"identity"},
		"Connection":       {"keep-alive"},
		"Range":            {"bytes=1048576-"},
		"Request-Id":       {"cslq3v2m1p5s73f0abcd"},
		"User-Agent":       {"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"},
		"X-Forwarded-For":  {"203.0.113.7, 10.0.0.2"},
		"X-Forwarded-Host": {"stremthru.example.com"},
		"X-Real-Ip":        {"203.0.113.7"},
		"Cf-Connecting-Ip": {"203.0.113.7"},
		"Cf-Ray":           {"8a1b2c3d4e5f6a7b-AMS"},
		"Cf-Ipcountry":     {"NL"},
	}
}

func BenchmarkCopyHeaders(b *testing.B) {
	src := benchClientRequestHeader()

	b.Run("strip_ip_headers", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			dest := make(http.Header, len(src))
			copyHeaders(src, dest, true)
		}
	})

	b.Run("keep_ip_headers", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			dest := make(http.Header, len(src))
			copyHeaders(src, dest, false)
		}
	})
}
