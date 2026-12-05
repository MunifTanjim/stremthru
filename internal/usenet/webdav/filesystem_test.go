package usenet_webdav

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/usenet/nzb_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubGetAllNZBInfos replaces getAllNZBInfos with a function that returns
// the next result of results on each call, and returns the call count.
func stubGetAllNZBInfos(t *testing.T, results ...func() ([]nzb_info.NZBInfo, error)) *int {
	t.Helper()

	calls := 0
	prev := getAllNZBInfos
	getAllNZBInfos = func() ([]nzb_info.NZBInfo, error) {
		result := results[min(calls, len(results)-1)]
		calls++
		return result()
	}
	t.Cleanup(func() {
		getAllNZBInfos = prev
	})
	return &calls
}

// serveWithListing runs fn inside a request handled by withNZBInfoListing.
func serveWithListing(fn func(ctx context.Context)) {
	handler := withNZBInfoListing(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fn(r.Context())
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestGetNZBInfos(t *testing.T) {
	infos := []nzb_info.NZBInfo{{Name: "a"}, {Name: "b"}}

	t.Run("reads once per request", func(t *testing.T) {
		calls := stubGetAllNZBInfos(t, func() ([]nzb_info.NZBInfo, error) { return infos, nil })

		serveWithListing(func(ctx context.Context) {
			for range 3 {
				got, err := getNZBInfos(ctx)
				require.NoError(t, err)
				assert.Equal(t, infos, got)
			}
		})
		assert.Equal(t, 1, *calls)

		serveWithListing(func(ctx context.Context) {
			_, err := getNZBInfos(ctx)
			require.NoError(t, err)
		})
		assert.Equal(t, 2, *calls, "each request should read again")
	})

	t.Run("keeps an empty listing", func(t *testing.T) {
		calls := stubGetAllNZBInfos(t, func() ([]nzb_info.NZBInfo, error) { return nil, nil })

		serveWithListing(func(ctx context.Context) {
			for range 3 {
				got, err := getNZBInfos(ctx)
				require.NoError(t, err)
				assert.Empty(t, got)
			}
		})
		assert.Equal(t, 1, *calls)
	})

	t.Run("does not keep a failed read", func(t *testing.T) {
		errRead := errors.New("read failed")
		calls := stubGetAllNZBInfos(t,
			func() ([]nzb_info.NZBInfo, error) { return nil, errRead },
			func() ([]nzb_info.NZBInfo, error) { return infos, nil },
		)

		serveWithListing(func(ctx context.Context) {
			_, err := getNZBInfos(ctx)
			require.ErrorIs(t, err, errRead)

			got, err := getNZBInfos(ctx)
			require.NoError(t, err)
			assert.Equal(t, infos, got)

			_, err = getNZBInfos(ctx)
			require.NoError(t, err)
		})
		assert.Equal(t, 2, *calls)
	})

	t.Run("reads on every call without a listing", func(t *testing.T) {
		calls := stubGetAllNZBInfos(t, func() ([]nzb_info.NZBInfo, error) { return infos, nil })

		for range 2 {
			_, err := getNZBInfos(context.Background())
			require.NoError(t, err)
		}
		assert.Equal(t, 2, *calls)
	})
}
