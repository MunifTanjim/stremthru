package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/matchlab"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func setupMatchLabQueueDB(t *testing.T) {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/sqlite"))
	db.SetForTesting(sqlDB, t.Cleanup)
}

// fakeMatchLab answers /match per title and counts the calls.
func fakeMatchLab(t *testing.T) (map[string]int, *sync.Mutex) {
	t.Helper()
	calls := map[string]int{}
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Title string }
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		mu.Lock()
		calls[body.Title]++
		mu.Unlock()
		switch {
		case strings.HasPrefix(body.Title, "Rejected"):
			http.Error(w, "bad title", http.StatusUnprocessableEntity)
		case strings.HasPrefix(body.Title, "Unavailable"):
			http.Error(w, "down", http.StatusServiceUnavailable)
		default:
			fmt.Fprint(w, `{"sid_start":"tt0111161","sid_end":"tt0111161","asid_start":null,"asid_end":null}`)
		}
	}))
	t.Cleanup(server.Close)
	client, err := matchlab.NewClient(server.URL, 5*time.Second, 4)
	require.NoError(t, err)
	previous := matchlab.Default
	matchlab.Default = client
	t.Cleanup(func() { matchlab.Default = previous })
	return calls, &mu
}

func insertQueuedTorrent(t *testing.T, digit, title string, retryAt any) string {
	t.Helper()
	hash := strings.Repeat(digit, 40)
	_, err := db.Exec(
		"INSERT INTO torrent_info (hash, t_title, src, parser_input, parser_version, matchlab_retry_at) VALUES (?, ?, ?, ?, ?, ?)",
		hash, title, "dht", title, matchlab.ParserVersion, retryAt,
	)
	require.NoError(t, err)
	return hash
}

func queueState(t *testing.T, hash string) (mapped bool, retryIn time.Duration) {
	t.Helper()
	var mappedAt, retryAt sql.Null[db.Timestamp]
	require.NoError(t, db.QueryRow("SELECT matchlab_mapped_at, matchlab_retry_at FROM torrent_info WHERE hash = ?", hash).Scan(&mappedAt, &retryAt))
	if retryAt.Valid {
		retryIn = time.Until(retryAt.V.Time)
	}
	return mappedAt.Valid, retryIn
}

// A run maps every new torrent once, spaces out failed ones by their kind of
// failure, and ends; an immediate second run finds nothing to do.
func TestMatchLabQueueRunEndsAndBacksOffFailures(t *testing.T) {
	setupMatchLabQueueDB(t)
	calls, mu := fakeMatchLab(t)

	good := []string{}
	for i, digit := range []string{"1", "2", "3", "4", "5", "6"} {
		good = append(good, insertQueuedTorrent(t, digit, fmt.Sprintf("Good Movie %d 2020", i), nil))
	}
	rejected := insertQueuedTorrent(t, "a", "Rejected Title", nil)
	unavailable := insertQueuedTorrent(t, "b", "Unavailable Title", nil)
	dueRetry := insertQueuedTorrent(t, "c", "Good Retry 2019", db.Timestamp{Time: time.Now().Add(-time.Minute)})

	require.NoError(t, runMatchLabQueue(logger.Scoped("test")))

	for _, hash := range append(good, dueRetry) {
		mapped, _ := queueState(t, hash)
		require.True(t, mapped, hash)
	}
	mapped, retryIn := queueState(t, rejected)
	require.False(t, mapped)
	require.InDelta(t, (7 * 24 * time.Hour).Hours(), retryIn.Hours(), 0.1, "a rejected title waits like a no-match")
	mapped, retryIn = queueState(t, unavailable)
	require.False(t, mapped)
	require.InDelta(t, time.Hour.Hours(), retryIn.Hours(), 0.1, "a transient failure waits past one run")

	mu.Lock()
	for title, n := range calls {
		require.Equal(t, 1, n, "each torrent is tried once per run: %s", title)
	}
	total := len(calls)
	mu.Unlock()
	require.Equal(t, 9, total)

	require.NoError(t, runMatchLabQueue(logger.Scoped("test")))
	mu.Lock()
	defer mu.Unlock()
	for title, n := range calls {
		require.Equal(t, 1, n, "a second run retries nothing early: %s", title)
	}
}

func TestMatchLabRetryDelayByFailure(t *testing.T) {
	require.Equal(t, 7*24*time.Hour, matchLabRetryDelay(fmt.Errorf("match: %w", matchlab.ErrPermanent)))
	require.Equal(t, 24*time.Hour, matchLabRetryDelay(fmt.Errorf("match: %w", context.DeadlineExceeded)))
	require.Equal(t, time.Hour, matchLabRetryDelay(errors.New("connection reset")))
	require.True(t, matchLabRunContinues(1))
	require.False(t, matchLabRunContinues(0))
}

// The full (parser_version, hash) index made Postgres walk every parsed
// torrent to find pending ones; the migration removes it.
func TestMatchLabParserVersionIndexIsDropped(t *testing.T) {
	setupMatchLabQueueDB(t)
	var count int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_torrent_info_matchlab_parser_version'").Scan(&count))
	require.Zero(t, count)
}
