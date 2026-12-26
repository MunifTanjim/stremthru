package torrent_info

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

func BenchmarkGetUpsertQuery(b *testing.B) {
	b.ReportAllocs()
	count := 0
	for b.Loop() {
		get_upsert_query(count%150 + 1)
		count++
	}
}

func BenchmarkGetUpsertParsedQuery(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		get_upsert_parsed_query(200)
	}
}

func benchUpsertItems(prefix string, n int) []TorrentInfoInsertData {
	items := make([]TorrentInfoInsertData, n)
	for i := range items {
		items[i] = TorrentInfoInsertData{
			Hash:         fmt.Sprintf("%s%032x", prefix, i),
			TorrentTitle: fmt.Sprintf("Some.Movie.Title.%d.2024.1080p.WEB-DL.DDP5.1.H.264-GRP", i),
			Size:         int64(1_000_000_000 + i),
			Indexer:      "indexer",
			Source:       TorrentInfoSourceIndexer,
			Seeders:      i % 100,
			Leechers:     i % 10,
		}
	}
	return items
}

func BenchmarkUpsert(b *testing.B) {
	setupBenchDB(b)

	// Every batch has new hashes, so nothing takes the prevRecordCache skip path.
	b.Run("insert", func(b *testing.B) {
		items := benchUpsertItems("00000000", 150)
		batch := 0
		b.ReportAllocs()
		for b.Loop() {
			prefix := fmt.Sprintf("%08x", batch)
			for i := range items {
				items[i].Hash = prefix + items[i].Hash[8:]
			}
			batch++
			if err := Upsert(items, TorrentInfoCategoryMovie, true); err != nil {
				b.Fatal(err)
			}
		}
	})

	// The same batch again: every item takes the prevRecordCache skip path.
	b.Run("skip", func(b *testing.B) {
		items := benchUpsertItems("ffffffff", 150)
		if err := Upsert(items, TorrentInfoCategoryMovie, true); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			if err := Upsert(items, TorrentInfoCategoryMovie, true); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkGetByHashes(b *testing.B) {
	setupBenchDB(b)

	const rows = 1000
	if _, err := db.Exec(`WITH RECURSIVE c(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM c WHERE i < ?)
		INSERT INTO torrent_info (hash, t_title, src, parser_input, parser_version, parsed_at, title, year, resolution, quality, codec, audio, channels, hdr, languages, seasons, episodes, size, seeders)
		SELECT printf('%040x', i), 'Some.Show.S01E' || i || '.2024.1080p.WEB-DL.DDP5.1.H.264-GRP', 'tio', 'Some.Show.S01E' || i || '.2024.1080p.WEB-DL.DDP5.1.H.264-GRP', 1, unixepoch(), 'some show', 2024, '1080p', 'WEB-DL', 'avc', 'DDP', '5.1', 'DV,HDR', 'en,fr,es', '1', (i % 24) + 1, 1000000000 + i, i % 100 FROM c`, rows); err != nil {
		b.Fatal(err)
	}
	hashes := make([]string, rows)
	for i := range hashes {
		hashes[i] = fmt.Sprintf("%040x", i+1)
	}

	const perQuery = 100
	offset := 0
	b.ReportAllocs()
	for b.Loop() {
		byHash, err := GetByHashes(hashes[offset : offset+perQuery])
		if err != nil {
			b.Fatal(err)
		}
		if len(byHash) != perQuery {
			b.Fatalf("got %d rows, want %d", len(byHash), perQuery)
		}
		offset = (offset + perQuery) % rows
	}
}
