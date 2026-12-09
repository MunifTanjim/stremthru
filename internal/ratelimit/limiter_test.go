package ratelimit

import (
	"database/sql"
	"sync"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) {
	t.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/sqlite"))

	db.SetForTesting(sqlDB, t.Cleanup)
}

func TestNewLimiterByIdConcurrentFirstCallsShareLimiter(t *testing.T) {
	setupTestDB(t)

	cfg, err := Create(t.Name(), 10, "1m")
	require.NoError(t, err)
	t.Cleanup(func() { cachedLimiterById.Delete(cfg.Id) })

	const n = 32
	limiters := make([]*Limiter, n)
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			limiters[i], errs[i] = NewLimiterById(cfg.Id)
		})
	}
	close(start)
	wg.Wait()

	cached, ok := cachedLimiterById.Load(cfg.Id)
	require.True(t, ok)
	for i := range n {
		require.NoError(t, errs[i])
		require.Same(t, cached.(*Limiter), limiters[i], "caller %d got a limiter that is not the cached one", i)
	}
}
