package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/pressly/goose/v3"
)

// openBenchSQLite opens a file database through Open, so the pool gets the
// production DSN pragmas and pool settings, and applies the migrations.
func openBenchSQLite(b *testing.B) *DB {
	b.Helper()

	// dsnModifiers and the dialect globals are fixed at init from the
	// configured database URI, so a non-SQLite process cannot open SQLite here.
	if Dialect != DBDialectSQLite {
		b.Skip("requires the SQLite dialect")
	}

	uri, err := ParseConnectionURI("sqlite://" + filepath.Join(b.TempDir(), "bench.db"))
	if err != nil {
		b.Fatal(err)
	}
	prevConnUri, prevDialect := connUri, Dialect
	prevDB, prevURI, prevOnClose := db.DB, db.URI, db.onClose
	connUri, Dialect = uri, uri.Dialect
	database := Open()
	b.Cleanup(func() {
		database.DB.Close()
		connUri, Dialect = prevConnUri, prevDialect
		db.DB, db.URI, db.onClose = prevDB, prevURI, prevOnClose
	})

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("sqlite"); err != nil {
		b.Fatal(err)
	}
	if err := goose.Up(database.DB, "../../migrations/sqlite"); err != nil {
		b.Fatal(err)
	}
	return database
}

// Bursts of concurrent reads, each burst finishing before the next starts, so
// every connection goes idle in between. Each read scans the table, so the
// reads of a burst overlap. It reports how many connections the pool opened
// per burst.
func BenchmarkSQLitePoolBurst(b *testing.B) {
	const burst = 8
	const rows = 1000

	database := openBenchSQLite(b)
	if _, err := Exec(`WITH RECURSIVE c(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM c WHERE i < ?)
		INSERT INTO torrent_info (hash, t_title, src) SELECT printf('%040x', i), 'Some.Movie.' || i || '.2024.1080p.WEB-DL.x264-GRP', 'tio' FROM c`, rows); err != nil {
		b.Fatal(err)
	}

	before := database.Stats()

	bursts := 0
	b.ReportAllocs()
	for b.Loop() {
		var wg sync.WaitGroup
		for i := range burst {
			pattern := fmt.Sprintf("%%.%d%%", (bursts*burst+i)%10)
			wg.Go(func() {
				var count int
				if err := QueryRow(`SELECT count(*) FROM torrent_info WHERE t_title LIKE ?`, pattern).Scan(&count); err != nil {
					b.Error(err)
				}
			})
		}
		wg.Wait()
		bursts++
	}

	after := database.Stats()
	closed := func(s sql.DBStats) int64 { return s.MaxIdleClosed + s.MaxIdleTimeClosed + s.MaxLifetimeClosed }
	connsOpened := int64(after.OpenConnections-before.OpenConnections) + closed(after) - closed(before)
	b.ReportMetric(float64(connsOpened)/float64(bursts), "conns-opened/op")
}
