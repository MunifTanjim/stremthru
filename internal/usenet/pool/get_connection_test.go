package usenet_pool

import (
	"context"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/nntp"
	"github.com/MunifTanjim/stremthru/internal/nntp/nntptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newBusyTwoProviderPool returns a pool of two providers of one connection
// each, and the connections that keep both busy.
func newBusyTwoProviderPool(t *testing.T) (*Pool, [2]*nntp.Pool, [2]*nntp.PooledConnection) {
	t.Helper()
	var pools [2]*nntp.Pool
	var conns [2]*nntp.PooledConnection
	for i := range pools {
		server := nntptest.NewServer(t, "200 NNTP Service Ready")
		server.Start(t)
		pools[i] = nntptest.NewPool(t, server, &nntp.PoolConfig{MaxSize: 1})
		conn, err := pools[i].Acquire(t.Context())
		require.NoError(t, err)
		conns[i] = conn
		t.Cleanup(conn.Release) // before the pool closes, which waits for it
	}
	usenetPool := &Pool{
		Log: logger.Scoped("test/usenet/pool"),
		providers: []*providerPool{
			{Pool: pools[0]},
			{Pool: pools[1]},
		},
		segmentCache: getNoopSegmentCache(),
	}
	return usenetPool, pools, conns
}

func requireNoAcquired(t *testing.T, pools [2]*nntp.Pool) {
	t.Helper()
	require.Eventually(t, func() bool {
		return pools[0].Stat().AcquiredResources() == 0 && pools[1].Stat().AcquiredResources() == 0
	}, time.Second, time.Millisecond, "no connection is left acquired")
}

func TestGetConnection_WaitsOnAllProviders(t *testing.T) {
	usenetPool, pools, conns := newBusyTwoProviderPool(t)

	type result struct {
		conn *nntp.PooledConnection
		err  error
	}
	done := make(chan result, 1)
	go func() {
		conn, err := usenetPool.GetConnection(t.Context(), nil, 0, false)
		done <- result{conn, err}
	}()

	select {
	case r := <-done:
		t.Fatalf("got a connection while all are busy: %v", r.err)
	case <-time.After(50 * time.Millisecond):
	}

	conns[1].Release()

	var r result
	select {
	case r = <-done:
	case <-time.After(2 * time.Second):
		conns[0].Release()
		if r = <-done; r.err == nil {
			r.conn.Release()
		}
		t.Fatal("waiter did not get the connection freed by the second provider")
	}
	require.NoError(t, r.err)
	assert.Equal(t, pools[1].Id(), r.conn.ProviderId())
	assert.Equal(t, int32(1), pools[0].Stat().AcquiredResources(), "first provider stays busy")

	r.conn.Release()
	conns[0].Release()
	requireNoAcquired(t, pools)
}

func TestGetConnection_WaitCanceled(t *testing.T) {
	for _, tc := range []struct {
		name   string
		newCtx func(context.Context) (context.Context, context.CancelFunc)
		err    error
	}{
		{"Canceled", func(ctx context.Context) (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(ctx)
			time.AfterFunc(50*time.Millisecond, cancel)
			return ctx, cancel
		}, context.Canceled},
		{"DeadlineExceeded", func(ctx context.Context) (context.Context, context.CancelFunc) {
			return context.WithTimeout(ctx, 50*time.Millisecond)
		}, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usenetPool, pools, conns := newBusyTwoProviderPool(t)

			ctx, cancel := tc.newCtx(t.Context())
			defer cancel()
			conn, err := usenetPool.GetConnection(ctx, nil, 0, false)
			require.ErrorIs(t, err, tc.err)
			assert.Nil(t, conn)

			// The callers' context ending is no failure of a provider.
			assert.True(t, pools[0].IsOnline())
			assert.True(t, pools[1].IsOnline())

			conns[0].Release()
			conns[1].Release()
			requireNoAcquired(t, pools)
		})
	}
}
