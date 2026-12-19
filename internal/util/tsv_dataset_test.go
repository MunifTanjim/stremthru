package util

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTSVDatasetReadError(t *testing.T) {
	dir := t.TempDir()
	// reading a directory fails
	if err := os.Mkdir(filepath.Join(dir, "2026-01-01-00-data.tsv"), 0o755); err != nil {
		t.Fatal(err)
	}

	l := testDatasetLog(t)
	ds := NewTSVDataset(&TSVDatasetConfig[testTSVRow]{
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
			Log:           l,
			Upsert:        func(items []testTSVRow) error { return nil },
			SleepDuration: 1,
		}),
	})
	ds.curr_filename = "2026-01-01-00-data.tsv"

	done := make(chan error, 1)
	go func() { done <- ds.processAll() }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected read error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("processAll did not return")
	}
}
