package job_queue

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/pressly/goose/v3"
)

const benchQueueName = "bench"

type benchJobData struct {
	Id string `json:"id"`
}

// setupBenchQueue fills the queue the way a long running instance leaves it:
// finished entries are never deleted, so done and dead rows pile up next to a
// handful of pending ones.
func setupBenchQueue(b *testing.B, finished, pending int) {
	b.Helper()

	sqlDB, err := sql.Open("sqlite3", "file:"+b.TempDir()+"/bench.db?_journal_mode=WAL&_synchronous=NORMAL")
	if err != nil {
		b.Fatal(err)
	}
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("sqlite"); err != nil {
		b.Fatal(err)
	}
	if err := goose.Up(sqlDB, "../../../migrations/sqlite"); err != nil {
		b.Fatal(err)
	}
	if _, err := sqlDB.Exec(`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?)
		INSERT INTO job_queue (name, key, payload, status, priority, process_after, cat, uat)
		SELECT ?, 'key-' || i, json_object('id', 'id-' || i), CASE WHEN i % 20 = 0 THEN 'dead' ELSE 'done' END, i % 3, unixepoch() - 86400, unixepoch() - 86400 * 30 + i, unixepoch()
		FROM s`, finished, benchQueueName); err != nil {
		b.Fatal(err)
	}
	if _, err := sqlDB.Exec(`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?)
		INSERT INTO job_queue (name, key, payload, status, priority, process_after, cat, uat)
		SELECT ?, 'pending-' || i, json_object('id', 'pending-' || i), CASE WHEN i % 2 = 0 THEN 'failed' ELSE 'queued' END, i % 3, unixepoch() - 60, unixepoch() - i, unixepoch()
		FROM s`, pending, benchQueueName); err != nil {
		b.Fatal(err)
	}
	if _, err := sqlDB.Exec(`ANALYZE`); err != nil {
		b.Fatal(err)
	}

	db.SetForTesting(sqlDB, b.Cleanup)
}

func BenchmarkPersistentJobQueue(b *testing.B) {
	for _, finished := range []int{1_000, 100_000} {
		b.Run(fmt.Sprintf("finished=%d", finished), func(b *testing.B) {
			setupBenchQueue(b, finished, 10)

			b.Run("GetFirstEntry", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					entry, err := GetFirstEntry[benchJobData](benchQueueName)
					if err != nil {
						b.Fatal(err)
					}
					if entry == nil {
						b.Fatal("no entry")
					}
				}
			})

			b.Run("EntryExists", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					exists, err := EntryExists(benchQueueName)
					if err != nil {
						b.Fatal(err)
					}
					if !exists {
						b.Fatal("no entry")
					}
				}
			})

			b.Run("GetAllPendingEntries", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					entries, err := GetAllPendingEntries[benchJobData](benchQueueName)
					if err != nil {
						b.Fatal(err)
					}
					if len(entries) != 10 {
						b.Fatalf("got %d entries", len(entries))
					}
				}
			})
		})
	}
}
