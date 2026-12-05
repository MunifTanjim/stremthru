package debridlink

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/MunifTanjim/stremthru/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newFakeServer serves itemCount items on both list endpoints, paginated
// like Debrid-Link: 0-based page, only the page count is reported, and a
// page past the end is empty.
func newFakeServer(t *testing.T, itemCount int) (*httptest.Server, *[]int) {
	t.Helper()
	requestedPages := []int{}
	handler := func(newItem func(id string) any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			perPage, _ := strconv.Atoi(r.URL.Query().Get("perPage"))
			requestedPages = append(requestedPages, page)

			pages := (itemCount + perPage - 1) / perPage
			items := []any{}
			for i := page * perPage; i < min((page+1)*perPage, itemCount); i++ {
				items = append(items, newItem(strconv.Itoa(i)))
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{
				"success":    true,
				"value":      items,
				"pagination": map[string]any{"page": page, "pages": pages},
			})
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/v2/seedbox/list", handler(func(id string) any {
		return SeedboxTorrent{Id: id, DownloadPercent: 100}
	}))
	mux.Handle("/v2/downloader/list", handler(func(id string) any {
		return DownloaderLink{ID: id}
	}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &requestedPages
}

func newTestStoreClient(srv *httptest.Server) *StoreClient {
	return &StoreClient{
		Name: store.StoreNameDebridLink,
		client: NewAPIClient(&APIClientConfig{
			BaseURL:    srv.URL,
			HTTPClient: srv.Client(),
		}),
	}
}

func idRange(from, to int) []string {
	ids := []string{}
	for i := from; i < to; i++ {
		ids = append(ids, strconv.Itoa(i))
	}
	return ids
}

type listTestCase struct {
	name      string
	itemCount int
	offset    int
	limit     int
	wantIds   []string
	wantTotal int
	wantPages []int
}

var listTestCases = []listTestCase{
	{"empty", 0, 0, 100, idRange(0, 0), 0, []int{0}},
	{"single page", 50, 0, 100, idRange(0, 50), 50, []int{0}},
	{"walk to last page", 150, 0, 500, idRange(0, 150), 150, []int{0, 1}},
	{"last page exactly full", 200, 0, 500, idRange(0, 200), 200, []int{0, 1}},
	{"stop before last page", 150, 0, 10, idRange(0, 10), 200, []int{0}},
	{"offset inside first page", 150, 50, 100, idRange(50, 150), 150, []int{0, 1}},
	{"offset on page boundary", 150, 100, 10, idRange(100, 110), 150, []int{1}},
	{"offset past items in last page", 150, 180, 10, idRange(0, 0), 150, []int{1}},
	{"offset past last page", 150, 250, 10, idRange(0, 0), 200, []int{2}},
	{"negative offset", 150, -1, 10, idRange(0, 10), 200, []int{0}},
	{"negative limit", 150, 0, -1, idRange(0, 0), 200, []int{0}},
}

func TestListMagnets(t *testing.T) {
	for _, tc := range listTestCases {
		t.Run(tc.name, func(t *testing.T) {
			srv, requestedPages := newFakeServer(t, tc.itemCount)
			data, err := newTestStoreClient(srv).ListMagnets(&store.ListMagnetsParams{
				Offset: tc.offset,
				Limit:  tc.limit,
			})
			require.NoError(t, err)

			ids := []string{}
			for _, item := range data.Items {
				ids = append(ids, item.Id)
			}
			assert.Equal(t, tc.wantIds, ids)
			assert.Equal(t, tc.wantTotal, data.TotalItems)
			assert.Equal(t, tc.wantPages, *requestedPages)
		})
	}
}

func TestListWebz(t *testing.T) {
	for _, tc := range listTestCases {
		t.Run(tc.name, func(t *testing.T) {
			srv, requestedPages := newFakeServer(t, tc.itemCount)
			data, err := newTestStoreClient(srv).ListWebz(&store.ListWebzParams{
				Offset: tc.offset,
				Limit:  tc.limit,
			})
			require.NoError(t, err)

			ids := []string{}
			for _, item := range data.Items {
				ids = append(ids, item.Id)
			}
			assert.Equal(t, tc.wantIds, ids)
			assert.Equal(t, tc.wantTotal, data.TotalItems)
			assert.Equal(t, tc.wantPages, *requestedPages)
		})
	}
}
