package torrent_info

import (
	"database/sql"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/pressly/goose/v3"
)

const (
	benchIndexParsedRows   = 200_000
	benchIndexUnparsedRows = 500
	benchIndexMappedRows   = 150_000
)

// setupIndexBenchDB opens a file database with the production DSN pragmas,
// applies the migrations, and seeds torrent_info and imdb_torrent: parsed rows
// first, then a small backlog of unparsed rows at the end (newest), and imdb
// mappings for the oldest parsed rows. It then runs the same optimize pragma
// as the startup migration.
func setupIndexBenchDB(b *testing.B) {
	b.Helper()

	uri, err := db.ParseConnectionURI("sqlite://" + filepath.Join(b.TempDir(), "bench.db"))
	if err != nil {
		b.Fatal(err)
	}
	sqlDB, err := sql.Open(uri.DriverName, uri.DSN(func(u *url.URL, q *url.Values) {
		u.Scheme = "file"
	}))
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

	for _, seed := range []struct {
		query string
		count int
	}{
		{
			`WITH RECURSIVE c(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM c WHERE i < ?)
			INSERT INTO torrent_info (hash, t_title, src, parser_input, parser_version, title, year)
			SELECT printf('%040x', i), 'Some.Movie.Title.' || i || '.2024.1080p.WEB-DL.DDP5.1.H.264-GRP', 'tio', 'Some.Movie.Title.' || i || '.2024.1080p.WEB-DL.DDP5.1.H.264-GRP', 1, 'some movie title ' || i, 2024 FROM c`,
			benchIndexParsedRows,
		},
		{
			`WITH RECURSIVE c(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM c WHERE i < ?)
			INSERT INTO torrent_info (hash, t_title, src)
			SELECT printf('%040x', 10000000 + i), 'Another.Show.S01E' || i || '.1080p.WEB-DL.DDP5.1.H.264-GRP', 'dht' FROM c`,
			benchIndexUnparsedRows,
		},
		{
			`WITH RECURSIVE c(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM c WHERE i < ?)
			INSERT INTO imdb_torrent (tid, hash)
			SELECT 'tt' || (1000000 + i % 50000), printf('%040x', i) FROM c`,
			benchIndexMappedRows,
		},
	} {
		if _, err := sqlDB.Exec(seed.query, seed.count); err != nil {
			b.Fatal(err)
		}
	}
	if _, err := sqlDB.Exec("PRAGMA optimize=0x10002"); err != nil {
		b.Fatal(err)
	}

	db.SetForTesting(sqlDB, b.Cleanup)
}

func BenchmarkGetUnparsed(b *testing.B) {
	setupIndexBenchDB(b)
	b.ReportAllocs()
	for b.Loop() {
		tInfos, err := GetUnparsed(0)
		if err != nil {
			b.Fatal(err)
		}
		if len(tInfos) != benchIndexUnparsedRows {
			b.Fatalf("got %d unparsed rows, want %d", len(tInfos), benchIndexUnparsedRows)
		}
	}
}

func BenchmarkGetIMDBUnmappedHashes(b *testing.B) {
	setupIndexBenchDB(b)
	want := min(10000, benchIndexParsedRows-benchIndexMappedRows)
	b.ReportAllocs()
	for b.Loop() {
		hashes, err := GetIMDBUnmappedHashes(10000)
		if err != nil {
			b.Fatal(err)
		}
		if len(hashes) != want {
			b.Fatalf("got %d unmapped hashes, want %d", len(hashes), want)
		}
	}
}
