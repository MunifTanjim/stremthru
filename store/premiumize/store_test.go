package premiumize

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newFakeDirectDownloadServer answers /transfer/directdl with one file named
// after the requested src, after a short delay, and records the highest
// number of requests it was serving at the same time.
func newFakeDirectDownloadServer(t *testing.T, delay time.Duration) (*httptest.Server, *int) {
	t.Helper()
	var mu sync.Mutex
	active, maxActive := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transfer/directdl" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		active++
		maxActive = max(maxActive, active)
		mu.Unlock()
		defer func() {
			mu.Lock()
			active--
			mu.Unlock()
		}()

		require.NoError(t, r.ParseForm())
		time.Sleep(delay)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status": "success",
			"content": []map[string]any{
				{"path": "root/" + r.Form.Get("src") + ".mkv", "size": 1, "link": "https://example.com/" + r.Form.Get("src")},
			},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, &maxActive
}

func newTestStoreClient(srv *httptest.Server) *StoreClient {
	return &StoreClient{
		Name: store.StoreNamePremiumize,
		client: NewAPIClient(&APIClientConfig{
			BaseURL:    srv.URL,
			HTTPClient: srv.Client(),
		}),
	}
}

func TestGetCachedMagnetFilesBulk(t *testing.T) {
	srv, maxActive := newFakeDirectDownloadServer(t, 50*time.Millisecond)
	c := newTestStoreClient(srv)

	magnets := []string{}
	for i := range 12 {
		magnets = append(magnets, "magnet"+strconv.Itoa(i))
	}

	filesList, err := c.getCachedMagnetFilesBulk("key", magnets, true)
	require.NoError(t, err)
	require.Len(t, filesList, len(magnets))
	for i, files := range filesList {
		require.Len(t, files, 1)
		assert.Equal(t, magnets[i]+".mkv", files[0].Name)
		assert.Equal(t, "https://example.com/"+magnets[i], files[0].Link)
	}

	assert.Greater(t, *maxActive, 1, "requests should run concurrently")
	assert.LessOrEqual(t, *maxActive, getCachedMagnetFilesConcurrency)
}

func TestGetCachedMagnetFilesBulkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"status": "error", "message": "boom"})
	}))
	t.Cleanup(srv.Close)
	c := newTestStoreClient(srv)

	_, err := c.getCachedMagnetFilesBulk("key", []string{"a", "b"}, false)
	assert.Error(t, err)
}
