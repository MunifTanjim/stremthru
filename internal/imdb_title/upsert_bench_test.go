package imdb_title

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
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

// The dataset sync upserts batches of 1000 titles on SQLite.
const benchUpsertBatchSize = 1000

func BenchmarkGetUpsertQuery(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		get_upsert_query(benchUpsertBatchSize)
	}
}

func BenchmarkUpsert(b *testing.B) {
	setupBenchDB(b)

	titles := make([]IMDBTitle, benchUpsertBatchSize)
	for i := range titles {
		titles[i] = IMDBTitle{
			TId:   fmt.Sprintf("tt%07d", i),
			Title: fmt.Sprintf("Some Movie Title %d", i),
			Year:  1950 + i%75,
			Type:  string(IMDBTitleTypeMovie),
		}
	}

	b.ReportAllocs()
	for b.Loop() {
		if err := Upsert(titles); err != nil {
			b.Fatal(err)
		}
	}
}
