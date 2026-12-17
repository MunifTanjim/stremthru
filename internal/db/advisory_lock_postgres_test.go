package db

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

// Runs against a real PostgreSQL only when STREMTHRU_TEST_POSTGRES_URI is set,
// e.g. postgres://postgres@localhost:5432/postgres?sslmode=disable.
func setupPostgresForTesting(t *testing.T) *sql.DB {
	t.Helper()
	uri := os.Getenv("STREMTHRU_TEST_POSTGRES_URI")
	if uri == "" {
		t.Skip("STREMTHRU_TEST_POSTGRES_URI is not set")
	}
	sqlDB, err := sql.Open("pgx", uri)
	require.NoError(t, err)
	prevDialect := Dialect
	Dialect = DBDialectPostgres
	t.Cleanup(func() { Dialect = prevDialect })
	SetForTesting(sqlDB, t.Cleanup)
	return sqlDB
}

// The migration lock is held while goose runs CREATE INDEX CONCURRENTLY, which
// waits for every open transaction. The lock must therefore not hold one.
func TestPostgresAdvisoryLockDoesNotBlockCreateIndexConcurrently(t *testing.T) {
	sqlDB := setupPostgresForTesting(t)
	_, err := sqlDB.Exec("DROP TABLE IF EXISTS advisory_lock_test; CREATE TABLE advisory_lock_test AS SELECT g AS a FROM generate_series(1, 1000) g")
	require.NoError(t, err)
	t.Cleanup(func() { sqlDB.Exec("DROP TABLE IF EXISTS advisory_lock_test") })

	lock := postgresNewAdvisoryLock("test", "migration")
	require.NotNil(t, lock)
	require.True(t, lock.Acquire())

	conn, err := sqlDB.Conn(t.Context())
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(t.Context(), "SET lock_timeout = '3s'")
	require.NoError(t, err)
	_, err = conn.ExecContext(t.Context(), "CREATE INDEX CONCURRENTLY advisory_lock_test_a ON advisory_lock_test (a)")
	require.NoError(t, err, "a held advisory lock must not block CREATE INDEX CONCURRENTLY")

	var idleInTx int
	require.NoError(t, sqlDB.QueryRow("SELECT count(*) FROM pg_stat_activity WHERE state LIKE 'idle in transaction%' AND datname = current_database()").Scan(&idleInTx))
	require.Zero(t, idleInTx, "holding the lock leaves no idle transaction")

	require.True(t, lock.Release())
}

// The lock still excludes other holders, and is free again after release.
func TestPostgresAdvisoryLockExcludesOtherHolders(t *testing.T) {
	setupPostgresForTesting(t)

	first := postgresNewAdvisoryLock("test", "exclusive")
	require.NotNil(t, first)
	require.True(t, first.Acquire())

	second := postgresNewAdvisoryLock("test", "exclusive")
	require.NotNil(t, second)
	require.False(t, second.TryAcquire(), "another session cannot take a held lock")

	require.True(t, first.Release())

	third := postgresNewAdvisoryLock("test", "exclusive")
	require.NotNil(t, third)
	require.True(t, third.TryAcquire(), "a released lock can be taken again")
	require.True(t, third.Release())
}
