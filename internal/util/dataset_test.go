package util

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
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

type readerFunc func(p []byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// The file must only appear once complete, so that a run killed mid-write
// does not leave a partial file that the next run takes as downloaded.
func TestWriteFileOnlyExposesCompleteFile(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "2026-01-01-00-data.tsv")
	r := io.MultiReader(strings.NewReader("first part\n"), readerFunc(func(p []byte) (int, error) {
		if _, err := os.Stat(filePath); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("file visible before the write completed: %v", err)
		}
		return copy(p, "second part\n"), io.EOF
	}))
	if err := writeFile(filePath, r); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "first part\nsecond part\n" {
		t.Fatalf("got %q", content)
	}
	if _, err := os.Stat(filePath + partialFileSuffix); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("partial file left behind: %v", err)
	}
}

func TestDatasetCleanupRemovesStalePartialFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"2026-01-01-00-data.tsv", "2026-01-01-03-data.tsv.partial", "2026-01-01-06-data.tsv.partial"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ds := NewDataset(&DatasetConfig{
		DownloadDir: dir,
		Log:         testDatasetLog(t),
		Name:        "data.tsv",
		URL:         "https://example.com/data.tsv",
	})
	ds.prev_filename = "2026-01-01-00-data.tsv"
	ds.curr_filename = "2026-01-01-06-data.tsv"
	if err := ds.cleanup(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	want := []string{"2026-01-01-00-data.tsv", "2026-01-01-06-data.tsv.partial"}
	if !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}
