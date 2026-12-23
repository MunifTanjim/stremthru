package shared

import (
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/config"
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

type benchProxyResponseWriter struct {
	header http.Header
}

func (w *benchProxyResponseWriter) Header() http.Header { return w.header }

func (w *benchProxyResponseWriter) Write(p []byte) (int, error) { return len(p), nil }

func (w *benchProxyResponseWriter) WriteHeader(statusCode int) {}

// benchChunkedBody serves size bytes in reads of at most 16KB (one TLS record),
// and hides io.WriterTo like the http.Transport response body does.
type benchChunkedBody struct {
	remaining int
}

var benchChunk = make([]byte, 16*1024)

func (b *benchChunkedBody) Read(p []byte) (int, error) {
	if b.remaining == 0 {
		return 0, io.EOF
	}
	n := min(len(p), len(benchChunk), b.remaining)
	copy(p[:n], benchChunk)
	b.remaining -= n
	return n, nil
}

func (b *benchChunkedBody) Close() error { return nil }

type benchProxyRoundTripper struct {
	size int
}

func (rt benchProxyRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		Status:     "206 Partial Content",
		StatusCode: http.StatusPartialContent,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header: http.Header{
			"Accept-Ranges":  {"bytes"},
			"Content-Length": {strconv.Itoa(rt.size)},
			"Content-Range":  {"bytes 1048576-" + strconv.Itoa(1048576+rt.size-1) + "/4294967296"},
			"Content-Type":   {"video/x-matroska"},
			"Etag":           {`"5f8d0a1b-100000000"`},
			"Last-Modified":  {"Mon, 02 Dec 2024 10:00:00 GMT"},
		},
		ContentLength: int64(rt.size),
		Body:          &benchChunkedBody{remaining: rt.size},
		Request:       req,
	}, nil
}

func BenchmarkProxyResponse(b *testing.B) {
	const size = 1 << 20

	client := proxyHttpClientByTunnelType[config.TUNNEL_TYPE_NONE]
	origTransport := client.Transport
	client.Transport = benchProxyRoundTripper{size: size}
	b.Cleanup(func() {
		client.Transport = origTransport
	})

	baseReq, err := http.NewRequest(http.MethodGet, "http://stremthru.example.com/v0/proxy/token/file.mkv", nil)
	if err != nil {
		b.Fatal(err)
	}
	baseReq.Header = benchClientRequestHeader()

	dw := &benchProxyResponseWriter{header: http.Header{}}
	w := &responseWriter{ResponseWriter: dw}

	b.SetBytes(size)
	b.ReportAllocs()
	for b.Loop() {
		clear(dw.header)
		n, err := ProxyResponse(w, baseReq, "https://download.example-debrid.com/d/ABCDEFGHIJKLMNOP/file.mkv", config.TUNNEL_TYPE_NONE)
		if err != nil || n != size {
			b.Fatalf("unexpected result: %d, %v", n, err)
		}
	}
}
