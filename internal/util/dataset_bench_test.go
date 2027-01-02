package util

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/logger/log"
)

// benchDatasetLog returns a logger that drops every record.
func benchDatasetLog(b *testing.B) *log.Logger {
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.DiscardHandler))
	b.Cleanup(func() { slog.SetDefault(prev) })
	return log.New(context.Background())
}

type benchDatasetTitle struct {
	Id    string
	Title string
	Year  int
	Adult bool
}

func newBenchDatasetWriter(l *log.Logger) *DatasetWriter[benchDatasetTitle] {
	return NewDatasetWriter(DatasetWriterConfig[benchDatasetTitle]{
		BatchSize:     1000,
		Log:           l,
		Upsert:        func([]benchDatasetTitle) error { return nil },
		SleepDuration: 1, // 0 means the default 250ms
	})
}

// writeBenchTSV writes an IMDB title.basics like file. Rows whose index is a
// multiple of changeEvery get a different title (0 changes nothing).
func writeBenchTSV(b *testing.B, path string, rows, changeEvery int) {
	b.Helper()
	var sb strings.Builder
	sb.WriteString("tconst\ttitleType\tprimaryTitle\toriginalTitle\tisAdult\tstartYear\tendYear\truntimeMinutes\tgenres\n")
	for i := range rows {
		title := fmt.Sprintf("Some Movie Title %d", i)
		if changeEvery > 0 && i%changeEvery == 0 {
			title += " (Changed)"
		}
		fmt.Fprintf(&sb, "tt%08d\tmovie\t%s\t%s\t0\t%d\t\\N\t%d\tDrama,Thriller\n", i, title, title, 1950+i%75, 80+i%60)
	}
	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		b.Fatal(err)
	}
}

func newBenchSimpleTSVDataset(dir string, l *log.Logger) *SimpleTSVDataset[benchDatasetTitle] {
	return NewSimpleTSVDataset(&SimpleTSVDatasetConfig[benchDatasetTitle]{
		DatasetConfig: DatasetConfig{
			DownloadDir: dir,
			Log:         l,
			URL:         "https://example.com/title.basics.tsv",
		},
		GetRowKey: func(row []string) string {
			return row[0]
		},
		HasHeaders: true,
		IsValidHeaders: func(headers []string) bool {
			return len(headers) == 9 && headers[0] == "tconst"
		},
		ParseRow: func(row []string) (*benchDatasetTitle, error) {
			nilValue := `\N`
			id, err := TSVGetValue(row, 0, "", nilValue)
			if err != nil {
				return nil, err
			}
			title, err := TSVGetValue(row, 2, "", nilValue)
			if err != nil {
				return nil, err
			}
			adult, err := TSVGetValue(row, 4, false, nilValue)
			if err != nil {
				return nil, err
			}
			year, err := TSVGetValue(row, 5, 0, nilValue)
			if err != nil {
				return nil, err
			}
			return &benchDatasetTitle{Id: id, Title: title, Year: year, Adult: adult}, nil
		},
		Writer: newBenchDatasetWriter(l),
	})
}

const benchDatasetRows = 20_000

func BenchmarkSimpleTSVDataset(b *testing.B) {
	dir := b.TempDir()
	l := benchDatasetLog(b)
	writeBenchTSV(b, filepath.Join(dir, "prev.tsv"), benchDatasetRows, 0)
	writeBenchTSV(b, filepath.Join(dir, "curr.tsv"), benchDatasetRows, 10)

	b.Run("all", func(b *testing.B) {
		ds := newBenchSimpleTSVDataset(dir, l)
		ds.curr_filename = "curr.tsv"
		b.ReportAllocs()
		for b.Loop() {
			ds.w = newBenchDatasetWriter(l)
			if err := ds.processAll(); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("diff", func(b *testing.B) {
		ds := newBenchSimpleTSVDataset(dir, l)
		ds.prev_filename = "prev.tsv"
		ds.curr_filename = "curr.tsv"
		b.ReportAllocs()
		for b.Loop() {
			ds.w = newBenchDatasetWriter(l)
			if err := ds.processDiff(); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkJSONDataset(b *testing.B) {
	dir := b.TempDir()
	l := benchDatasetLog(b)
	items := make([]benchDatasetTitle, benchDatasetRows)
	for i := range items {
		items[i] = benchDatasetTitle{Id: fmt.Sprintf("tt%08d", i), Title: fmt.Sprintf("Some Movie Title %d", i), Year: 1950 + i%75}
	}
	blob, err := json.Marshal(items)
	if err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "curr.json"), blob, 0o644); err != nil {
		b.Fatal(err)
	}

	ds := NewJSONDataset(&JSONDatasetConfig[benchDatasetTitle]{
		DatasetConfig: DatasetConfig{
			DownloadDir: dir,
			Log:         l,
			URL:         "https://example.com/titles.json",
		},
		GetSeq: func(blob []byte) (iter.Seq[*benchDatasetTitle], error) {
			var items []benchDatasetTitle
			if err := json.Unmarshal(blob, &items); err != nil {
				return nil, err
			}
			return func(yield func(*benchDatasetTitle) bool) {
				for i := range items {
					if !yield(&items[i]) {
						return
					}
				}
			}, nil
		},
		GetItemKey: func(item *benchDatasetTitle) string {
			return item.Id
		},
		IsItemEqual: func(a, b *benchDatasetTitle) bool {
			return *a == *b
		},
	})
	ds.curr_filename = "curr.json"

	b.ReportAllocs()
	for b.Loop() {
		ds.w = newBenchDatasetWriter(l)
		if err := ds.processAll(); err != nil {
			b.Fatal(err)
		}
	}
}
