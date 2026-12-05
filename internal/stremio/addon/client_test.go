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
	const clientIP = "198.51.100.9"

	received := make(chan http.Header, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)

	baseUrl, err := url.Parse(srv.URL)
	require.NoError(t, err)

	client := NewClient(&ClientConfig{})

	for name, fetch := range map[string]func() error{
		"FetchStream": func() error {
			_, err := client.FetchStream(&FetchStreamParams{BaseURL: baseUrl, Type: "movie", Id: "tt0000001", ClientIP: clientIP})
			return err
		},
		"FetchCatalog": func() error {
			_, err := client.FetchCatalog(&FetchCatalogParams{BaseURL: baseUrl, Type: "movie", Id: "top", ClientIP: clientIP})
			return err
		},
		"FetchMeta": func() error {
			_, err := client.FetchMeta(&FetchMetaParams{BaseURL: baseUrl, Type: "movie", Id: "tt0000001", ClientIP: clientIP})
			return err
		},
		"FetchSubtitles": func() error {
			_, err := client.FetchSubtitles(&FetchSubtitlesParams{BaseURL: baseUrl, Type: "movie", Id: "tt0000001", ClientIP: clientIP})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, fetch())
			header := <-received
			assert.Equal(t, clientIP, header.Get("X-Client-Ip"))
			assert.Equal(t, clientIP, header.Get("X-Forwarded-For"))
			assert.Equal(t, clientIP, header.Get("X-Real-IP"))
		})
	}
}
