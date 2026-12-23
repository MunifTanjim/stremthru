package shared

import (
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/logger"
)

type benchDiscardResponseWriter struct {
	header http.Header
}

func (w *benchDiscardResponseWriter) Header() http.Header { return w.header }

func (w *benchDiscardResponseWriter) Write(p []byte) (int, error) { return len(p), nil }

func (w *benchDiscardResponseWriter) WriteHeader(statusCode int) {}

func BenchmarkRootServerContext(b *testing.B) {
	// at Info level, the request log of a 200 response is disabled
	prevDefault, prevReqLog := slog.Default(), reqLog
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelInfo})))
	reqLog = logger.Scoped("http")
	b.Cleanup(func() {
		slog.SetDefault(prevDefault)
		reqLog = prevReqLog
	})

	handler := RootServerContext(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	baseReq, err := http.NewRequest(http.MethodGet, "http://stremthru.example.com/v0/store/magnets/check?magnet=abcdef0123456789abcdef0123456789abcdef01&sid=tt0111161%3A1%3A2&client_ip=203.0.113.7", nil)
	if err != nil {
		b.Fatal(err)
	}
	baseReq.RemoteAddr = "203.0.113.50:51234"
	baseHeader := http.Header{
		"Accept":                          {"application/json"},
		"Accept-Encoding":                 {"gzip"},
		"User-Agent":                      {"Stremio/4.4.168"},
		"X-Forwarded-For":                 {"203.0.113.7, 10.0.0.2"},
		"X-Stremthru-Store-Name":          {"realdebrid"},
		"X-Stremthru-Store-Authorization": {"Bearer ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"},
	}

	w := &benchDiscardResponseWriter{header: http.Header{}}

	b.ReportAllocs()
	for b.Loop() {
		clear(w.header)
		r := *baseReq
		r.Header = baseHeader.Clone()
		handler.ServeHTTP(w, &r)
	}
}
