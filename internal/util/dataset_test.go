package util

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/logger/log"
	"github.com/jamespfennell/xz"
)

// testDatasetLog returns a logger that drops every record.
func testDatasetLog(t *testing.T) *log.Logger {
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.DiscardHandler))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return log.New(context.Background())
}

func compressTestData(t *testing.T, archive string, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	var w io.WriteCloser
	switch archive {
	case "gz":
		w = gzip.NewWriter(&buf)
	case "xz":
		w = xz.NewWriter(&buf)
	}
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDatasetInitCorruptArchive(t *testing.T) {
	data := []byte(strings.Repeat("tt0000001\tSome Title\t2020\n", 20000))

	for _, archive := range []string{"gz", "xz"} {
		t.Run(archive, func(t *testing.T) {
			l := testDatasetLog(t)
			archived := compressTestData(t, archive, data)

			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if requests.Add(1) == 1 {
					// truncated download
					w.Write(archived[:len(archived)/2])
					return
				}
				w.Write(archived)
			}))
			defer server.Close()

			dir := t.TempDir()
			newDataset := func() *Dataset {
				return NewDataset(&DatasetConfig{
					Archive:     archive,
					DownloadDir: dir,
					IsStale:     func(time.Time) bool { return false },
					Log:         l,
					Name:        "data.tsv",
					URL:         server.URL + "/data.tsv." + archive,
				})
			}

			ds := newDataset()
			if err := ds.Init(); err == nil {
				t.Fatal("expected error for corrupt archive")
			}
			if entries, err := os.ReadDir(dir); err != nil {
				t.Fatal(err)
			} else if len(entries) != 0 {
				t.Fatalf("expected no leftover files, got %v", entries)
			}

			ds = newDataset()
			if err := ds.Init(); err != nil {
				t.Fatal(err)
			}
			if got := requests.Load(); got != 2 {
				t.Fatalf("got %d downloads, want 2", got)
			}
			extracted, err := os.ReadFile(filepath.Join(dir, ds.curr_filename))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(extracted, data) {
				t.Fatalf("extracted %d bytes, want %d", len(extracted), len(data))
			}
		})
	}
}

func TestDatasetInitErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	dir := t.TempDir()
	ds := NewDataset(&DatasetConfig{
		DownloadDir: dir,
		IsStale:     func(time.Time) bool { return false },
		Log:         testDatasetLog(t),
		Name:        "data.tsv",
		URL:         server.URL + "/data.tsv",
	})
	if err := ds.Init(); err == nil {
		t.Fatal("expected error for error response")
	}
	if entries, err := os.ReadDir(dir); err != nil {
		t.Fatal(err)
	} else if len(entries) != 0 {
		t.Fatalf("expected no leftover files, got %v", entries)
	}
}
