package nntp_test

import (
	"strings"
	"testing"
	"time"

	. "github.com/MunifTanjim/stremthru/internal/nntp"
	"github.com/MunifTanjim/stremthru/internal/nntp/nntptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func countCommands(server *nntptest.Server, cmd string) int {
	count := 0
	for _, c := range server.GetRequestCommands() {
		if c == cmd {
			count++
		}
	}
	return count
}

func newHealthCheckTestPool(t *testing.T) (*nntptest.Server, *Pool) {
	server := nntptest.NewServer(t, "200 NNTP Service Ready")
	server.SetResponse("BODY *", "222 0 <msg@test>", []string{"line1", "line2"})
	server.Start(t)
	return server, nntptest.NewPool(t, server, &PoolConfig{MaxSize: 1})
}

func readBody(t *testing.T, conn *PooledConnection) {
	t.Helper()
	article, err := conn.Body("<msg@test>")
	require.NoError(t, err)
	body, err := article.Body.ReadAll()
	require.NoError(t, err)
	assert.Equal(t, "line1\nline2\n", string(body))
	require.NoError(t, article.Body.Close())
}

func TestPool_Acquire_HealthCheck(t *testing.T) {
	t.Run("NewConnection", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Release()

		assert.Equal(t, 1, countCommands(server, "DATE"))
	})

	t.Run("SkippedAfterBodyReadInFull", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		readBody(t, conn)
		conn.Release()

		server.ClearRequestCommands()
		conn, err = pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Release()
		readBody(t, conn)

		assert.Equal(t, 0, countCommands(server, "DATE"))
	})

	t.Run("SkippedAfterBodyReadInFullWithRead", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		article, err := conn.Body("<msg@test>")
		require.NoError(t, err)
		// Read byte by byte up to the terminator, as a decoder that stops
		// at it does.
		var got strings.Builder
		buf := make([]byte, 1)
		for !strings.HasSuffix(got.String(), "\r\n.\r\n") {
			n, err := article.Body.Read(buf)
			require.NoError(t, err)
			got.Write(buf[:n])
		}
		require.NoError(t, article.Body.Close())
		conn.Release()

		server.ClearRequestCommands()
		conn, err = pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Release()
		readBody(t, conn)

		assert.Equal(t, 0, countCommands(server, "DATE"))
	})

	t.Run("RunAfterBodyNotReadInFull", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		article, err := conn.Body("<msg@test>")
		require.NoError(t, err)
		require.NoError(t, article.Body.Close())
		conn.Release()

		server.ClearRequestCommands()
		conn, err = pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Release()
		readBody(t, conn)

		assert.GreaterOrEqual(t, countCommands(server, "DATE"), 1)
	})

	t.Run("RetriesBodyOnDroppedConnection", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		readBody(t, conn)
		conn.Release()

		server.DropConnections()
		server.ClearRequestCommands()

		conn, err = pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Release()
		readBody(t, conn)

		assert.Equal(t, 1, countCommands(server, "DATE"), "the replacement connection takes the health check")
		assert.True(t, pool.IsOnline())
	})
}

func TestPool_Acquire_StaleWhenIdle(t *testing.T) {
	server := nntptest.NewServer(t, "200 NNTP Service Ready")
	server.SetResponse("AUTHINFO USER testuser", "381 Password required")
	server.SetResponse("AUTHINFO PASS testpass", "281 Authentication accepted")
	server.SetResponse("BODY *", "222 0 <msg@test>", []string{"line1", "line2"})
	server.Start(t)

	const keepAliveTime = 100 * time.Millisecond
	pool := nntptest.NewPool(t, server, &PoolConfig{
		ConnectionConfig: ConnectionConfig{
			Username:      "testuser",
			Password:      "testpass",
			KeepAliveTime: keepAliveTime,
		},
		MaxSize: 1,
	})
	connects := func() int {
		return countCommands(server, "AUTHINFO USER testuser")
	}

	// In use throughout, for several times keepAliveTime.
	for start := time.Now(); time.Since(start) < 4*keepAliveTime; {
		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		readBody(t, conn)
		conn.Release()
		time.Sleep(keepAliveTime / 10)
	}
	assert.Equal(t, 1, connects(), "busy connection is kept")

	time.Sleep(2 * keepAliveTime)
	conn, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	readBody(t, conn)
	conn.Release()
	assert.Equal(t, 2, connects(), "idle connection is replaced")
}
