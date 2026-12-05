package nntp_test

import (
	"context"
	"strings"
	"testing"
	"time"

	. "github.com/MunifTanjim/stremthru/internal/nntp"
	"github.com/MunifTanjim/stremthru/internal/nntp/nntptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

// useOnce acquires a connection, runs use on it, and releases it.
func useOnce(t *testing.T, pool *Pool, use func(t *testing.T, conn *PooledConnection)) {
	t.Helper()
	conn, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	use(t, conn)
	conn.Release()
}

// countDateOnReuse reads a body on the next connection acquired, and returns
// the number of health checks sent for it.
func countDateOnReuse(t *testing.T, server *nntptest.Server, pool *Pool) int {
	t.Helper()
	server.ClearRequestCommands()
	useOnce(t, pool, readBody)
	return server.GetRequestCommands().Count("DATE")
}

func TestPool_Acquire_HealthCheck(t *testing.T) {
	t.Run("NewConnection", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Release()

		assert.Equal(t, 1, server.GetRequestCommands().Count("DATE"))
	})

	for _, tc := range []struct {
		name        string
		setup       func(server *nntptest.Server)
		use         func(t *testing.T, conn *PooledConnection)
		healthCheck bool
	}{
		{
			name: "SkippedAfterBodyReadInFull",
			use:  readBody,
		},
		{
			name: "SkippedAfterBodyReadInFullWithRead",
			use: func(t *testing.T, conn *PooledConnection) {
				article, err := conn.Body("<msg@test>")
				require.NoError(t, err)
				// Read byte by byte up to the terminator, as a decoder that
				// stops at it does.
				var got strings.Builder
				buf := make([]byte, 1)
				for !strings.HasSuffix(got.String(), "\r\n.\r\n") {
					n, err := article.Body.Read(buf)
					require.NoError(t, err)
					got.Write(buf[:n])
				}
				require.NoError(t, article.Body.Close())
			},
		},
		{
			name: "SkippedAfterErrorStatus",
			setup: func(server *nntptest.Server) {
				server.SetResponse("BODY <missing@test>", "430 No such article")
			},
			use: func(t *testing.T, conn *PooledConnection) {
				_, err := conn.Body("<missing@test>")
				require.Error(t, err)
			},
		},
		{
			name: "SkippedAfterArticleReadInFull",
			setup: func(server *nntptest.Server) {
				server.SetResponse("ARTICLE *", "220 0 <msg@test>", []string{"Message-ID: <msg@test>", "", "line1"})
			},
			use: func(t *testing.T, conn *PooledConnection) {
				article, err := conn.Article("<msg@test>")
				require.NoError(t, err)
				body, err := article.Body.ReadAll()
				require.NoError(t, err)
				assert.Equal(t, "line1\n", string(body))
				require.NoError(t, article.Body.Close())
			},
		},
		{
			name: "SkippedAfterHead",
			setup: func(server *nntptest.Server) {
				server.SetResponse("HEAD *", "221 0 <msg@test>", []string{"Message-ID: <msg@test>", "Subject: test"})
			},
			use: func(t *testing.T, conn *PooledConnection) {
				article, err := conn.Head("<msg@test>")
				require.NoError(t, err)
				assert.Equal(t, "test", article.Headers.Get("Subject"))
			},
		},
		{
			name: "RunAfterBodyNotRead",
			use: func(t *testing.T, conn *PooledConnection) {
				article, err := conn.Body("<msg@test>")
				require.NoError(t, err)
				require.NoError(t, article.Body.Close())
			},
			healthCheck: true,
		},
		{
			name: "RunAfterBodyPartlyRead",
			use: func(t *testing.T, conn *PooledConnection) {
				article, err := conn.Body("<msg@test>")
				require.NoError(t, err)
				_, err = article.Body.Read(make([]byte, 3))
				require.NoError(t, err)
				require.NoError(t, article.Body.Close())
			},
			healthCheck: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, pool := newHealthCheckTestPool(t)
			if tc.setup != nil {
				tc.setup(server)
			}

			useOnce(t, pool, tc.use)

			dates := countDateOnReuse(t, server, pool)
			if tc.healthCheck {
				assert.GreaterOrEqual(t, dates, 1)
			} else {
				assert.Equal(t, 0, dates)
			}
		})
	}

	for _, tc := range []struct {
		name string
		drop func(server *nntptest.Server)
	}{
		{"RetriesBodyOnDroppedConnection", (*nntptest.Server).DropConnections},
		{"RetriesBodyOnConnectionDroppedWithStatus", func(server *nntptest.Server) {
			server.DropConnectionsWithStatus("400 idle timeout")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, pool := newHealthCheckTestPool(t)
			useOnce(t, pool, readBody)

			tc.drop(server)

			assert.Equal(t, 1, countDateOnReuse(t, server, pool), "the replacement connection takes the health check")
			assert.True(t, pool.IsOnline())
		})
	}

	t.Run("RetriesStatOnDroppedConnection", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)
		server.SetResponse("STAT *", "223 0 <msg@test>")
		useOnce(t, pool, readBody)

		server.DropConnections()

		useOnce(t, pool, func(t *testing.T, conn *PooledConnection) {
			_, messageId, err := conn.Stat("<msg@test>")
			require.NoError(t, err)
			assert.Equal(t, "<msg@test>", messageId)
		})
	})

	t.Run("NoRetryAfterFirstCommand", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)
		server.SetResponse("STAT *", "223 0 <msg@test>")
		useOnce(t, pool, readBody)

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Destroy()
		_, _, err = conn.Stat("<msg@test>")
		require.NoError(t, err)

		server.DropConnections()
		server.ClearRequestCommands()

		_, err = conn.Body("<msg@test>")
		require.Error(t, err)
		assert.Equal(t, 0, server.GetRequestCommands().Count("DATE"), "no replacement after the first command")
	})

	t.Run("NoRetryForCurrentArticle", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)
		useOnce(t, pool, readBody)

		server.DropConnections()
		server.ClearRequestCommands()

		conn, err := pool.Acquire(t.Context())
		require.NoError(t, err)
		defer conn.Destroy()
		_, err = conn.Body("")
		require.Error(t, err)
		assert.Equal(t, 0, server.GetRequestCommands().Count("DATE"), "a replacement has no current article")
	})

	selectGroup := func(t *testing.T, conn *PooledConnection) {
		_, err := conn.Group("alt.test")
		require.NoError(t, err)
		readBody(t, conn)
	}

	t.Run("ReplacementSelectsGroup", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)
		server.SetResponse("GROUP alt.test", "211 2 1 2 alt.test")
		useOnce(t, pool, selectGroup)

		server.DropConnections()
		server.ClearRequestCommands()

		useOnce(t, pool, func(t *testing.T, conn *PooledConnection) {
			readBody(t, conn)
			assert.Equal(t, "alt.test", conn.CurrentGroup())
		})
		assert.Equal(t, []string{"DATE", "GROUP alt.test", "BODY <msg@test>"}, []string(server.GetRequestCommands()))
	})

	t.Run("ReplacementFailsToSelectGroup", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)
		server.SetResponse("GROUP alt.test", "211 2 1 2 alt.test")
		server.SetResponse("GROUP alt.test", "411 No such group")
		useOnce(t, pool, selectGroup)

		server.DropConnections()

		useOnce(t, pool, func(t *testing.T, conn *PooledConnection) {
			_, err := conn.Body("<msg@test>")
			assert.ErrorContains(t, err, string(ErrorCodeNoSuchGroup))

			_, err = conn.Group("alt.test")
			assert.ErrorContains(t, err, "not connected", "a spent connection is not used")
		})
	})

	t.Run("ReplacementFailsWhenContextEnds", func(t *testing.T) {
		server, pool := newHealthCheckTestPool(t)
		useOnce(t, pool, readBody)

		server.DropConnections()

		ctx, cancel := context.WithCancel(t.Context())
		conn, err := pool.Acquire(ctx)
		require.NoError(t, err)
		defer conn.Release()
		cancel()
		_, err = conn.Body("<msg@test>")
		require.ErrorIs(t, err, context.Canceled)
		assert.True(t, pool.IsOnline(), "the caller's context ending is not a provider failure")

		_, err = conn.Body("<msg@test>")
		assert.ErrorContains(t, err, "not connected", "a spent connection is not used")
	})
}

func TestPool_Acquire_StaleWhenIdle(t *testing.T) {
	server := nntptest.NewServer(t, "200 NNTP Service Ready")
	server.SetResponse("AUTHINFO USER testuser", "381 Password required")
	server.SetResponse("AUTHINFO PASS testpass", "281 Authentication accepted")
	server.SetResponse("BODY *", "222 0 <msg@test>", []string{"line1", "line2"})
	server.Start(t)

	const keepAliveTime = 300 * time.Millisecond
	pool := nntptest.NewPool(t, server, &PoolConfig{
		ConnectionConfig: ConnectionConfig{
			Username:      "testuser",
			Password:      "testpass",
			KeepAliveTime: keepAliveTime,
		},
		MaxSize: 1,
	})
	connects := func() int {
		return server.GetRequestCommands().Count("AUTHINFO USER testuser")
	}

	// In use throughout, for several times keepAliveTime.
	for start := time.Now(); time.Since(start) < 3*keepAliveTime; {
		useOnce(t, pool, readBody)
		time.Sleep(keepAliveTime / 10)
	}
	assert.Equal(t, 1, connects(), "busy connection is kept")

	time.Sleep(2 * keepAliveTime)
	useOnce(t, pool, readBody)
	assert.Equal(t, 2, connects(), "idle connection is replaced")
}
