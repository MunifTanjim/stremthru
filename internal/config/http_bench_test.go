package config

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Run with a capped iteration count (e.g. -benchtime=2000x): without
// keep-alive every iteration opens a new connection, which can exhaust
// ephemeral ports.
func BenchmarkHTTPClientSequentialGET(b *testing.B) {
	payload := []byte(`{"success":true,"data":{"id":"abcdef","status":"downloaded"}}`)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(payload)
	}))
	defer srv.Close()

	client := GetHTTPClient(TUNNEL_TYPE_NONE)
	transport := client.Transport.(*http.Transport)
	transport.TLSClientConfig = srv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	defer transport.CloseIdleConnections()

	b.ReportAllocs()
	for b.Loop() {
		res, err := client.Get(srv.URL + "/v1/torrents/info")
		if err != nil {
			b.Fatal(err)
		}
		if _, err := io.Copy(io.Discard, res.Body); err != nil {
			b.Fatal(err)
		}
		res.Body.Close()
	}
}
