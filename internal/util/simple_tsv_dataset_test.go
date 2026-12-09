package util

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type testTSVRow struct {
	Key   string
	Value string
}

func newTestSimpleTSVDataset(t *testing.T, dir string, upserted *[]testTSVRow) *SimpleTSVDataset[testTSVRow] {
	l := testDatasetLog(t)
	return NewSimpleTSVDataset(&SimpleTSVDatasetConfig[testTSVRow]{
		DatasetConfig: DatasetConfig{
			DownloadDir: dir,
			Log:         l,
			URL:         "https://example.com/data.tsv",
		},
		GetRowKey: func(row []string) string { return row[0] },
		ParseRow: func(row []string) (*testTSVRow, error) {
			return &testTSVRow{Key: row[0], Value: row[1]}, nil
		},
		Writer: NewDatasetWriter(DatasetWriterConfig[testTSVRow]{
			BatchSize: 2,
			Log:       l,
			Upsert: func(items []testTSVRow) error {
				*upserted = append(*upserted, items...)
				return nil
			},
			SleepDuration: 1,
		}),
	})
}

func TestSimpleTSVDatasetLongLine(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("x", 100*1024)
	content := "a\t1\nb\t" + long + "\nc\t3\n"
	if err := os.WriteFile(filepath.Join(dir, "2026-01-01-00-data.tsv"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	upserted := []testTSVRow{}
	ds := newTestSimpleTSVDataset(t, dir, &upserted)
	ds.curr_filename = "2026-01-01-00-data.tsv"
	if err := ds.processAll(); err != nil {
		t.Fatal(err)
	}
	want := []testTSVRow{{"a", "1"}, {"b", long}, {"c", "3"}}
	if len(upserted) != len(want) {
		t.Fatalf("upserted %d rows, want %d", len(upserted), len(want))
	}
	for i := range want {
		if upserted[i] != want[i] {
			t.Fatalf("row %d: got key %q, want %q", i, upserted[i].Key, want[i].Key)
		}
	}
}

func TestSimpleTSVDatasetReadError(t *testing.T) {
	dir := t.TempDir()
	// reading a directory fails
	if err := os.Mkdir(filepath.Join(dir, "2026-01-01-00-data.tsv"), 0o755); err != nil {
		t.Fatal(err)
	}

	upserted := []testTSVRow{}
	ds := newTestSimpleTSVDataset(t, dir, &upserted)
	ds.curr_filename = "2026-01-01-00-data.tsv"
	if err := ds.processAll(); err == nil {
		t.Fatal("expected read error")
	}
}

// A last file with invalid headers is removed so that the next run imports
// the new file whole; the diff must fail instead of reading a nil reader.
func TestSimpleTSVDatasetDiffInvalidLastFile(t *testing.T) {
	dir := t.TempDir()
	last, curr := "2026-01-01-00-data.tsv", "2026-01-02-00-data.tsv"
	if err := os.WriteFile(filepath.Join(dir, last), []byte("bad\theader\na\t1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, curr), []byte("key\tvalue\na\t1\nb\t2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	upserted := []testTSVRow{}
	ds := newTestSimpleTSVDataset(t, dir, &upserted)
	ds.has_headers = true
	ds.is_valid_headers = func(headers []string) bool {
		return slices.Equal(headers, []string{"key", "value"})
	}
	ds.prev_filename, ds.curr_filename = last, curr
	if err := ds.processDiff(); err == nil {
		t.Fatal("expected error for last file with invalid headers")
	}
	if _, err := os.Stat(filepath.Join(dir, last)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("last file not removed: %v", err)
	}
	if len(upserted) != 0 {
		t.Fatalf("upserted %d rows, want 0", len(upserted))
	}
}
