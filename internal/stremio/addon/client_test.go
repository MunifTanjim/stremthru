package stremio_addon

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientForwardsClientIPHeaders(t *testing.T) {
	received := make(chan http.Header, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"test","name":"Test","version":"0.0.1"}`))
	}))
	t.Cleanup(srv.Close)

	baseUrl, err := url.Parse(srv.URL)
	require.NoError(t, err)

	client := NewClient(&ClientConfig{})

	calls := map[string]func(clientIP string) error{
		"GetManifest": func(clientIP string) error {
			_, err := client.GetManifest(&GetManifestParams{BaseURL: baseUrl, ClientIP: clientIP})
			return err
		},
		"FetchStream": func(clientIP string) error {
			_, err := client.FetchStream(&FetchStreamParams{BaseURL: baseUrl, Type: "movie", Id: "tt0000001", ClientIP: clientIP})
			return err
		},
		"FetchCatalog": func(clientIP string) error {
			_, err := client.FetchCatalog(&FetchCatalogParams{BaseURL: baseUrl, Type: "movie", Id: "top", ClientIP: clientIP})
			return err
		},
		"FetchMeta": func(clientIP string) error {
			_, err := client.FetchMeta(&FetchMetaParams{BaseURL: baseUrl, Type: "movie", Id: "tt0000001", ClientIP: clientIP})
			return err
		},
		"FetchSubtitles": func(clientIP string) error {
			_, err := client.FetchSubtitles(&FetchSubtitlesParams{BaseURL: baseUrl, Type: "movie", Id: "tt0000001", ClientIP: clientIP})
			return err
		},
		"ProxyResource": func(clientIP string) error {
			r := httptest.NewRequest("GET", "/meta/movie/tt0000001.json", nil)
			r.Header.Set("X-Forwarded-For", "203.0.113.1")
			r.Header.Set("X-Real-IP", "203.0.113.1")
			w := httptest.NewRecorder()
			client.ProxyResource(w, r, &ProxyResourceParams{BaseURL: baseUrl, Resource: "meta", Type: "movie", Id: "tt0000001", ClientIP: clientIP})
			if w.Code != http.StatusOK {
				return assert.AnError
			}
			return nil
		},
	}

	for _, clientIP := range []string{"198.51.100.9", ""} {
		for name, call := range calls {
			t.Run(name+"/client_ip="+clientIP, func(t *testing.T) {
				err := call(clientIP)
				var header http.Header
				select {
				case header = <-received:
				default:
				}
				require.NoError(t, err)
				require.NotNil(t, header, "upstream did not receive the request")

				var expected []string
				if clientIP != "" {
					expected = []string{clientIP}
				}
				for _, name := range []string{"X-Client-Ip", "X-Forwarded-For", "X-Real-IP"} {
					assert.Equal(t, expected, header.Values(name), name)
				}
			})
		}
	}
}
