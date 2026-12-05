package stremio_wrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// levelRecorder is a slog handler keeping the messages logged at error level.
type levelRecorder struct {
	mu     sync.Mutex
	errors []string
}

func (h *levelRecorder) Enabled(context.Context, slog.Level) bool { return true }
func (h *levelRecorder) WithAttrs([]slog.Attr) slog.Handler       { return h }
func (h *levelRecorder) WithGroup(string) slog.Handler            { return h }
func (h *levelRecorder) Handle(_ context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError {
		h.mu.Lock()
		h.errors = append(h.errors, r.Message)
		h.mu.Unlock()
	}
	return nil
}

func TestUpstreamFetchesAreCancelledWithRequest(t *testing.T) {
	for name, fetch := range map[string]func(ud UserData, ctx *Ctx, r *http.Request) error{
		"stream": func(ud UserData, ctx *Ctx, r *http.Request) error {
			_, err := ud.fetchStream(ctx, r, "movie", "test:request-context.json")
			return err
		},
		"catalog": func(ud UserData, ctx *Ctx, r *http.Request) error {
			_, err := ud.fetchCatalog(ctx, r, "movie", "top", "")
			return err
		},
		"subtitles": func(ud UserData, ctx *Ctx, r *http.Request) error {
			_, err := ud.fetchSubtitles(ctx, r, "movie", "tt0000001", "")
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			started := make(chan struct{}, 1)
			cancelled := make(chan struct{}, 1)
			release := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				started <- struct{}{}
				select {
				case <-release:
				case <-r.Context().Done():
					cancelled <- struct{}{}
				}
			}))
			t.Cleanup(srv.Close)
			t.Cleanup(func() { close(release) })
			baseUrl, err := url.Parse(srv.URL)
			require.NoError(t, err)

			ud := UserData{Upstreams: []UserDataUpstream{{baseUrl: baseUrl}}}
			logs := &levelRecorder{}
			ctx := &Ctx{Log: &logger.Logger{L: slog.New(logs)}}
			reqCtx, cancel := context.WithCancel(context.Background())
			defer cancel()
			r := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(reqCtx)

			done := make(chan error, 1)
			go func() { done <- fetch(ud, ctx, r) }()

			wait := func(ch <-chan struct{}, what string) {
				t.Helper()
				select {
				case <-ch:
				case <-time.After(5 * time.Second):
					t.Fatalf("timed out waiting for %s", what)
				}
			}
			wait(started, "upstream request")
			cancel()
			wait(cancelled, "upstream request cancellation")
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("fetch did not return after the request was cancelled")
			}
			logs.mu.Lock()
			defer logs.mu.Unlock()
			assert.Empty(t, logs.errors, "client going away must not be logged as an error")
		})
	}
}

func TestFetchErrorLevel(t *testing.T) {
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	clientGone := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(gone)
	clientPresent := httptest.NewRequest(http.MethodGet, "/", nil)
	upstreamErr := errors.New("upstream returned 500")

	assert.Equal(t, logger.LevelDebug, fetchErrorLevel(clientGone, &url.Error{Op: "Get", URL: "http://upstream", Err: context.Canceled}))
	assert.Equal(t, logger.LevelError, fetchErrorLevel(clientPresent, &url.Error{Op: "Get", URL: "http://upstream", Err: context.DeadlineExceeded}), "upstream timeout while the client waits")
	assert.Equal(t, logger.LevelError, fetchErrorLevel(clientGone, upstreamErr), "non-context failure")
	assert.Equal(t, logger.LevelError, fetchErrorLevel(clientPresent, upstreamErr))
}
