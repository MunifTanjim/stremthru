package stremio_addon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/request"
	"github.com/MunifTanjim/stremthru/stremio"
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

// blockingAddon serves every request only once release is closed, reporting
// each received request on started and each request cancelled by the client
// on cancelled.
type blockingAddon struct {
	started   chan struct{}
	cancelled chan struct{}
	release   chan struct{}
	baseUrl   *url.URL
}

func newBlockingAddon(t *testing.T) *blockingAddon {
	a := &blockingAddon{
		started:   make(chan struct{}, 8),
		cancelled: make(chan struct{}, 8),
		release:   make(chan struct{}),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.started <- struct{}{}
		select {
		case <-a.release:
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"streams":[{"name":"s1","url":"https://example.com/1"}],"metas":[{"id":"tt1"}]}`))
		case <-r.Context().Done():
			a.cancelled <- struct{}{}
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() {
		select {
		case <-a.release:
		default:
			close(a.release)
		}
	})
	baseUrl, err := url.Parse(srv.URL)
	require.NoError(t, err)
	a.baseUrl = baseUrl
	return a
}

func receive[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

func fetchStreamWaiters(key string) int {
	fetchStreamGroup.mu.Lock()
	defer fetchStreamGroup.mu.Unlock()
	if c, ok := fetchStreamGroup.calls[key]; ok {
		return c.waiters
	}
	return 0
}

type fetchStreamResult struct {
	res request.APIResponse[stremio.StreamHandlerResponse]
	err error
}

func startFetchStream(client *Client, ctx context.Context, baseUrl *url.URL) <-chan fetchStreamResult {
	done := make(chan fetchStreamResult, 1)
	go func() {
		res, err := client.FetchStream(&FetchStreamParams{
			Ctx:     Ctx{Context: ctx},
			BaseURL: baseUrl,
			Type:    "movie",
			Id:      "tt0000001.json",
		})
		done <- fetchStreamResult{res, err}
	}()
	return done
}

func TestFetchStreamSharedCallSurvivesLeavingWaiter(t *testing.T) {
	addon := newBlockingAddon(t)
	client := NewClient(&ClientConfig{})
	key := addon.baseUrl.JoinPath("stream/movie/tt0000001.json").String()

	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	doneA := startFetchStream(client, ctxA, addon.baseUrl)
	receive(t, addon.started, "upstream request")

	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelB()
	doneB := startFetchStream(client, ctxB, addon.baseUrl)
	require.Eventually(t, func() bool { return fetchStreamWaiters(key) == 2 }, 5*time.Second, time.Millisecond)

	cancelA()
	resA := receive(t, doneA, "leaving waiter")
	assert.ErrorIs(t, resA.err, context.Canceled)

	close(addon.release)
	resB := receive(t, doneB, "remaining waiter")
	require.NoError(t, resB.err)
	require.Len(t, resB.res.Data.Streams, 1)
	assert.Equal(t, "s1", resB.res.Data.Streams[0].Name)
	assert.Empty(t, addon.cancelled, "shared upstream request must not be cancelled")
	assert.Len(t, addon.started, 0, "waiters must share one upstream request")
}

func TestFetchStreamSharedCallCancelledWhenAllWaitersLeave(t *testing.T) {
	addon := newBlockingAddon(t)
	client := NewClient(&ClientConfig{})
	key := addon.baseUrl.JoinPath("stream/movie/tt0000001.json").String()

	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	doneA := startFetchStream(client, ctxA, addon.baseUrl)
	receive(t, addon.started, "upstream request")

	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelB()
	doneB := startFetchStream(client, ctxB, addon.baseUrl)
	require.Eventually(t, func() bool { return fetchStreamWaiters(key) == 2 }, 5*time.Second, time.Millisecond)

	cancelA()
	assert.ErrorIs(t, receive(t, doneA, "first waiter").err, context.Canceled)
	cancelB()
	assert.ErrorIs(t, receive(t, doneB, "last waiter").err, context.Canceled)

	receive(t, addon.cancelled, "upstream request cancellation")

	// a later caller starts a fresh upstream request instead of joining the cancelled one
	close(addon.release)
	resC := receive(t, startFetchStream(client, context.Background(), addon.baseUrl), "new caller")
	require.NoError(t, resC.err)
	require.Len(t, resC.res.Data.Streams, 1)
}

func TestFetchCatalogCancelledWithRequest(t *testing.T) {
	addon := newBlockingAddon(t)
	client := NewClient(&ClientConfig{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := client.FetchCatalog(&FetchCatalogParams{
			Ctx:     Ctx{Context: ctx},
			BaseURL: addon.baseUrl,
			Type:    "movie",
			Id:      "top",
		})
		done <- err
	}()
	receive(t, addon.started, "upstream request")

	cancel()
	receive(t, addon.cancelled, "upstream request cancellation")
	assert.ErrorIs(t, receive(t, done, "fetch"), context.Canceled)
}
