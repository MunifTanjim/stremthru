package worker

import (
	"database/sql"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/pressly/goose/v3"
)

func setupTestDB(t *testing.T) {
	t.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("sqlite"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(sqlDB, "../../migrations/sqlite"); err != nil {
		t.Fatal(err)
	}

	db.SetForTesting(sqlDB, t.Cleanup)
}

func testExec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

// testSyncedJobTracker returns a job tracker whose last job is done now.
func testSyncedJobTracker(t *testing.T, name string) *JobTracker[struct{}] {
	t.Helper()
	tracker := NewJobTracker[struct{}](name, 24*time.Hour)
	if err := tracker.Set("test", "done", "", nil); err != nil {
		t.Fatal(err)
	}
	return tracker
}

// testMapExecutor returns the executor of a mapper worker without scheduling
// the worker.
func testMapExecutor(name string, init func(conf *WorkerConfig) *Worker) (func(w *Worker) error, *Worker) {
	conf := &WorkerConfig{Name: name, Disabled: true}
	init(conf)
	return conf.Executor, &Worker{Log: logger.Scoped("worker/" + name)}
}

// seedTestUnmappedTorrents inserts count parsed torrents without title.
func seedTestUnmappedTorrents(t *testing.T, count int) {
	t.Helper()
	testExec(t, `WITH RECURSIVE c(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM c WHERE i < ?)
		INSERT INTO torrent_info (hash, t_title, src, parser_input, parser_version)
		SELECT printf('%040x', i), printf('Torrent.%d', i), 'tio', printf('Torrent.%d', i), 1 FROM c`, count-1)
}

func runExecutorWithTimeout(t *testing.T, executor func(w *Worker) error, w *Worker, timeout time.Duration) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- executor(w) }()
	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		t.Fatalf("executor did not return within %s", timeout)
		return nil
	}
}

func TestMapIMDBTorrentWorkerStopsWithoutProgress(t *testing.T) {
	setupTestDB(t)
	syncIMDBJobTracker = testSyncedJobTracker(t, "test-sync-imdb")
	t.Cleanup(func() { syncIMDBJobTracker = nil })

	// a full batch of hashes that can never be mapped
	seedTestUnmappedTorrents(t, 10000)
	testExec(t, `CREATE TRIGGER fail_imdb_torrent_insert BEFORE INSERT ON imdb_torrent BEGIN SELECT RAISE(ABORT, 'insert failed'); END`)

	executor, w := testMapExecutor("map-imdb-torrent", InitMapIMDBTorrentWorker)
	if err := runExecutorWithTimeout(t, executor, w, 10*time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestMapAniDBTorrentWorkerCollectsChunkErrors(t *testing.T) {
	setupTestDB(t)
	syncAniDBTitlesJobTracker = testSyncedJobTracker(t, "test-sync-anidb-titles")
	syncAniDBTVDBEpisodeMapJobTracker = testSyncedJobTracker(t, "test-sync-anidb-tvdb-episode-map")
	syncAnimeAPIJobTracker = testSyncedJobTracker(t, "test-sync-animeapi")
	syncManamiAnimeDatabaseJobTracker = testSyncedJobTracker(t, "test-sync-manami")
	t.Cleanup(func() {
		syncAniDBTitlesJobTracker = nil
		syncAniDBTVDBEpisodeMapJobTracker = nil
		syncAnimeAPIJobTracker = nil
		syncManamiAnimeDatabaseJobTracker = nil
	})

	// a full batch, split into 10 chunks that all fail concurrently
	seedTestUnmappedTorrents(t, 10000)
	testExec(t, `CREATE TRIGGER fail_anidb_torrent_insert BEFORE INSERT ON anidb_torrent BEGIN SELECT RAISE(ABORT, 'upsert failed'); END`)

	executor, w := testMapExecutor("map-anidb-torrent", InitMapAniDBTorrentWorker)
	err := runExecutorWithTimeout(t, executor, w, 30*time.Second)
	if err == nil {
		t.Fatal("expected error")
	}
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		t.Fatalf("expected joined errors, got %v", err)
	}
	if got := len(joined.Unwrap()); got != 10 {
		t.Fatalf("got %d errors, want 10: %v", got, err)
	}
	for _, e := range joined.Unwrap() {
		if !strings.HasPrefix(e.Error(), "failed to map anidb torrent: ") {
			t.Fatalf("unexpected error: %v", e)
		}
	}
}

// A failed run is finalized by ErrFunc in its own goroutine, concurrently with
// the next scheduled run.
func TestWorkerRunsAfterFailedRuns(t *testing.T) {
	setupTestDB(t)

	name := "test-worker-failed-runs"
	WorkerDetailsById[name] = &WorkerDetail{Title: "Test"}
	t.Cleanup(func() { delete(WorkerDetailsById, name) })

	var calls, inflight atomic.Int32
	succeeded := make(chan struct{})
	w := NewWorker(&WorkerConfig{
		Name:     name,
		Interval: 5 * time.Millisecond,
		Executor: func(w *Worker) error {
			switch calls.Add(1) {
			case 1, 2:
				return errors.New("boom")
			case 3:
				close(succeeded)
			}
			return nil
		},
		ShouldSkip: func() bool {
			inflight.Add(1)
			return false
		},
		OnEnd: func() { inflight.Add(-1) },
	})

	select {
	case <-succeeded:
	case <-time.After(10 * time.Second):
		t.Fatal("worker did not run after failed runs")
	}
	w.scheduler.Stop()
	for idle := 0; idle < 2; {
		time.Sleep(20 * time.Millisecond)
		if inflight.Load() == 0 {
			idle++
		} else {
			idle = 0
		}
	}

	job, err := w.jobTracker.GetLast()
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Status != "done" {
		t.Fatalf("got last job %+v, want done", job)
	}
}
