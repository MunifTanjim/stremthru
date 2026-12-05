package nntp_test

import (
	"testing"
	"time"

	. "github.com/MunifTanjim/stremthru/internal/nntp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func requireNoneAcquired(t *testing.T, pools ...*Pool) {
	t.Helper()
	require.Eventually(t, func() bool {
		for _, pool := range pools {
			if pool.Stat().AcquiredResources() != 0 {
				return false
			}
		}
		return true
	}, time.Second, time.Millisecond, "no connection is left acquired")
}

func TestAcquireFirst(t *testing.T) {
	t.Run("NoPools", func(t *testing.T) {
		conn, err := AcquireFirst(t.Context(), nil)
		require.ErrorIs(t, err, ErrNoPools)
		assert.Nil(t, conn)
	})

	t.Run("LateConnectionsGoBack", func(t *testing.T) {
		_, poolA := newHealthCheckTestPool(t)
		_, poolB := newHealthCheckTestPool(t)
		pools := []*Pool{poolA, poolB}

		// Both pools have a free connection, so the waiter on the pool that
		// loses often acquires one too.
		const calls = 100
		for range calls {
			conn, err := AcquireFirst(t.Context(), pools)
			require.NoError(t, err)
			conn.Release()
			requireNoneAcquired(t, pools...)
		}

		acquired := poolA.Stat().AcquireCount() + poolB.Stat().AcquireCount()
		require.Greater(t, acquired, int64(calls), "some connections were acquired late")
		assert.Equal(t, int32(1), poolA.Stat().TotalResources())
		assert.Equal(t, int32(1), poolB.Stat().TotalResources())
	})

	t.Run("ReplacesDroppedConnectionAfterReturn", func(t *testing.T) {
		serverA, poolA := newHealthCheckTestPool(t)
		serverB, poolB := newHealthCheckTestPool(t)
		useOnce(t, poolA, readBody)
		useOnce(t, poolB, readBody)

		// The connection returned skips the health check, and its
		// replacement is acquired with the context it holds.
		serverA.DropConnections()
		serverB.DropConnections()

		conn, err := AcquireFirst(t.Context(), []*Pool{poolA, poolB})
		require.NoError(t, err)
		readBody(t, conn)
		conn.Release()

		assert.True(t, poolA.IsOnline())
		assert.True(t, poolB.IsOnline())
		requireNoneAcquired(t, poolA, poolB)
	})
}
