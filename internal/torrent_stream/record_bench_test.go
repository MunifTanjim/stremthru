package torrent_stream

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/pressly/goose/v3"
)

// setupBenchDB is setupTestDB for benchmarks: an in-memory database with the
// production migrations.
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

func BenchmarkGetRecordQuery(b *testing.B) {
	b.ReportAllocs()
	count := 0
	for b.Loop() {
		get_record_query(count%150 + 1)
		count++
	}
}

// 30 torrents with 5 files each: one full Record chunk.
func benchRecordItems() []InsertData {
	items := make([]InsertData, 0, 150)
	for t := range 30 {
		hash := fmt.Sprintf("%040x", t)
		for f := range 5 {
			items = append(items, InsertData{
				Hash: hash,
				File: File{
					Path:   fmt.Sprintf("/Some.Show.S01.1080p.WEB-DL.DDP5.1.H.264-GRP/Some.Show.S01E%02d.1080p.WEB-DL.DDP5.1.H.264-GRP.mkv", f+1),
					Idx:    f,
					Size:   int64(1_000_000_000 + f),
					SId:    fmt.Sprintf("tt%07d:1:%d", t, f+1),
					Source: "rd",
				},
			})
		}
	}
	return items
}

func BenchmarkRecord(b *testing.B) {
	setupBenchDB(b)

	// Every chunk has new hashes, so nothing takes the prevRecordCache skip path.
	b.Run("insert", func(b *testing.B) {
		items := benchRecordItems()
		batch := 0
		b.ReportAllocs()
		for b.Loop() {
			prefix := fmt.Sprintf("%08x", batch)
			for i := range items {
				items[i].Hash = prefix + items[i].Hash[8:]
			}
			batch++
			if err := Record(items, true); err != nil {
				b.Fatal(err)
			}
		}
	})

	// The same chunk again: every item takes the prevRecordCache skip path.
	b.Run("skip", func(b *testing.B) {
		items := benchRecordItems()
		for i := range items {
			items[i].Hash = "ffffffff" + items[i].Hash[8:]
		}
		if err := Record(items, true); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			if err := Record(items, true); err != nil {
				b.Fatal(err)
			}
		}
	})
}
