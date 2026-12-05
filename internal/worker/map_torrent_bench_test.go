package worker

import (
	"database/sql"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/pressly/goose/v3"
)

func setupBenchDB(b *testing.B) {
	b.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("sqlite"); err != nil {
		b.Fatal(err)
	}
	if err := goose.Up(sqlDB, "../../migrations/sqlite"); err != nil {
		b.Fatal(err)
	}

	db.SetForTesting(sqlDB, b.Cleanup)
}

func benchExec(b *testing.B, query string, args ...any) {
	b.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		b.Fatal(err)
	}
}

// benchSyncedJobTracker returns a job tracker whose last job is done now.
func benchSyncedJobTracker(b *testing.B, name string) *JobTracker[struct{}] {
	b.Helper()
	tracker := NewJobTracker[struct{}](name, 24*time.Hour)
	if err := tracker.Set("bench", "done", "", nil); err != nil {
		b.Fatal(err)
	}
	return tracker
}

// benchMapExecutor returns the executor of a mapper worker without scheduling
// the worker.
func benchMapExecutor(b *testing.B, name string, init func(conf *WorkerConfig) *Worker) (func(w *Worker) error, *Worker) {
	b.Helper()
	conf := &WorkerConfig{Name: name, Disabled: true}
	init(conf)
	return conf.Executor, &Worker{Log: logger.Scoped("worker/" + name)}
}

// Parsed torrents: 50 shows with 20 episodes each, and 1000 movies with a
// title of their own.
func seedBenchTorrents(b *testing.B, showTorrentTitle, showTitle string) {
	b.Helper()
	benchExec(b, `WITH RECURSIVE c(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM c WHERE i < 999)
		INSERT INTO torrent_info (hash, t_title, src, parser_input, parser_version, title, seasons, episodes)
		SELECT printf('%040x', i), printf('`+showTorrentTitle+`.%d.S01E%02d.1080p.WEB-DL-GRP', i / 20, i % 20 + 1), 'tio', printf('`+showTorrentTitle+`.%d.S01E%02d.1080p.WEB-DL-GRP', i / 20, i % 20 + 1), 1, printf('`+showTitle+` %d', i / 20), '1', i % 20 + 1 FROM c`)
	benchExec(b, `WITH RECURSIVE c(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM c WHERE i < 999)
		INSERT INTO torrent_info (hash, t_title, src, parser_input, parser_version, title, year)
		SELECT printf('%040x', 100000 + i), printf('Some.Movie.%d.2020.1080p.WEB-DL-GRP', i), 'tio', printf('Some.Movie.%d.2020.1080p.WEB-DL-GRP', i), 1, printf('some movie %d', i), 2020 FROM c`)
}

func BenchmarkMapIMDBTorrentWorker(b *testing.B) {
	setupBenchDB(b)
	syncIMDBJobTracker = benchSyncedJobTracker(b, "bench-sync-imdb")
	b.Cleanup(func() { syncIMDBJobTracker = nil })

	benchExec(b, `WITH RECURSIVE c(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM c WHERE i < 49)
		INSERT INTO imdb_title (tid, type, title, orig_title, year, is_adult)
		SELECT printf('tt%07d', i), 'tvSeries', printf('Some Show %d', i), '', 2010 + i % 10, false FROM c`)
	benchExec(b, `WITH RECURSIVE c(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM c WHERE i < 999)
		INSERT INTO imdb_title (tid, type, title, orig_title, year, is_adult)
		SELECT printf('tt%07d', 1000 + i), 'movie', printf('Some Movie %d', i), '', 2020, false FROM c`)
	benchExec(b, `INSERT INTO imdb_title_fts(imdb_title_fts) VALUES('rebuild')`)
	seedBenchTorrents(b, "Some.Show", "Some Show")

	executor, w := benchMapExecutor(b, "map-imdb-torrent", InitMapIMDBTorrentWorker)

	b.ReportAllocs()
	for b.Loop() {
		if err := executor(w); err != nil {
			b.Fatal(err)
		}

		b.StopTimer()
		var mapped int
		if err := db.QueryRow("SELECT count(*) FROM imdb_torrent WHERE tid != ''").Scan(&mapped); err != nil {
			b.Fatal(err)
		}
		if mapped != 2000 {
			b.Fatalf("mapped %d torrents, want 2000", mapped)
		}
		benchExec(b, "DELETE FROM imdb_torrent")
		benchExec(b, "UPDATE torrent_info SET category = ''")
		b.StartTimer()
	}
}

func BenchmarkMapAniDBTorrentWorker(b *testing.B) {
	setupBenchDB(b)
	syncAniDBTitlesJobTracker = benchSyncedJobTracker(b, "bench-sync-anidb-titles")
	syncAniDBTVDBEpisodeMapJobTracker = benchSyncedJobTracker(b, "bench-sync-anidb-tvdb-episode-map")
	syncAnimeAPIJobTracker = benchSyncedJobTracker(b, "bench-sync-animeapi")
	syncManamiAnimeDatabaseJobTracker = benchSyncedJobTracker(b, "bench-sync-manami")
	b.Cleanup(func() {
		syncAniDBTitlesJobTracker = nil
		syncAniDBTVDBEpisodeMapJobTracker = nil
		syncAnimeAPIJobTracker = nil
		syncManamiAnimeDatabaseJobTracker = nil
	})

	benchExec(b, `WITH RECURSIVE c(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM c WHERE i < 49)
		INSERT INTO anidb_title (tid, ttype, tlang, value, season, year, type)
		SELECT 1000 + i, 'main', 'x-jat', printf('Anime Show %d', i), '1', '2020', 'tv' FROM c`)
	benchExec(b, `INSERT INTO anidb_title_fts(anidb_title_fts) VALUES('rebuild')`)
	benchExec(b, `WITH RECURSIVE c(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM c WHERE i < 49)
		INSERT INTO anidb_tvdb_episode_map (anidb_id, tvdb_id, anidb_season, tvdb_season, start, end, offset, before, map)
		SELECT 1000 + i, 5000 + i, 1, 1, 0, 0, 0, '', '' FROM c`)
	seedBenchTorrents(b, "Anime.Show", "Anime Show")

	executor, w := benchMapExecutor(b, "map-anidb-torrent", InitMapAniDBTorrentWorker)

	b.ReportAllocs()
	for b.Loop() {
		if err := executor(w); err != nil {
			b.Fatal(err)
		}

		b.StopTimer()
		var mapped int
		if err := db.QueryRow("SELECT count(DISTINCT hash) FROM anidb_torrent WHERE tid != ''").Scan(&mapped); err != nil {
			b.Fatal(err)
		}
		if mapped != 1000 {
			b.Fatalf("mapped %d torrents, want 1000", mapped)
		}
		benchExec(b, "DELETE FROM anidb_torrent")
		b.StartTimer()
	}
}
