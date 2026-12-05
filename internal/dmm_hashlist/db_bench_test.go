package dmm_hashlist

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/pressly/goose/v3"
)

// A sync run checks every hashlist file of the repository against the
// processed ones; on a long running instance almost all are processed.
func BenchmarkCheckProcessed(b *testing.B) {
	const processed = 20_000
	const fresh = 100

	sqlDB, err := sql.Open("sqlite3", "file:"+b.TempDir()+"/bench.db?_journal_mode=WAL&_synchronous=NORMAL")
	if err != nil {
		b.Fatal(err)
	}
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("sqlite"); err != nil {
		b.Fatal(err)
	}
	if err := goose.Up(sqlDB, "../../migrations/sqlite"); err != nil {
		b.Fatal(err)
	}
	if _, err := sqlDB.Exec(`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?)
		INSERT INTO dmm_hashlist (id, entry_count) SELECT printf('%08x-0000-0000-0000-000000000000', i), i % 500 FROM s`, processed); err != nil {
		b.Fatal(err)
	}
	db.SetForTesting(sqlDB, b.Cleanup)

	ids := make([]string, processed+fresh)
	for i := range ids {
		ids[i] = fmt.Sprintf("%08x-0000-0000-0000-000000000000", i+1)
	}

	b.ReportAllocs()
	for b.Loop() {
		count := 0
		processedIds, err := ListIds()
		if err != nil {
			b.Fatal(err)
		}
		for _, id := range ids {
			if _, exists := processedIds[id]; exists {
				count++
			}
		}
		if count != processed {
			b.Fatalf("got %d processed", count)
		}
	}
}
