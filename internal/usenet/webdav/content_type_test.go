package usenet_webdav

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/webdav"
)

// listingFS serves its files at the root, as content entries, and records
// the offsets of the reads of their content. Opening a file reads nothing:
// x/net/webdav opens each file of a listing for its properties anyway.
type listingFS struct {
	entries []os.FileInfo
	data    []byte

	mu          sync.Mutex
	readOffsets []int64
}

func newListingFS(names ...string) *listingFS {
	fs := &listingFS{data: bytes.Repeat([]byte{0x1A, 0x45, 0xDF, 0xA3}, 1024)}
	for _, name := range names {
		fs.entries = append(fs.entries, &contentEntryInfo{entry: &ContentEntry{
			Name:    name,
			Size:    int64(len(fs.data)),
			ModTime: time.Unix(1700000000, 0),
		}})
	}
	return fs
}

func (fs *listingFS) Mkdir(ctx context.Context, name string, perm os.FileMode) error {
	return os.ErrPermission
}

func (fs *listingFS) RemoveAll(ctx context.Context, name string) error {
	return os.ErrPermission
}

func (fs *listingFS) Rename(ctx context.Context, oldName, newName string) error {
	return os.ErrPermission
}

func (fs *listingFS) Stat(ctx context.Context, name string) (os.FileInfo, error) {
	name = path.Clean("/" + name)
	if name == "/" {
		return &rootDirInfo{}, nil
	}
	for _, entry := range fs.entries {
		if "/"+entry.Name() == name {
			return entry, nil
		}
	}
	return nil, os.ErrNotExist
}

func (fs *listingFS) OpenFile(ctx context.Context, name string, flag int, perm os.FileMode) (webdav.File, error) {
	name = path.Clean("/" + name)
	if name == "/" {
		return &webdavDir{info: &rootDirInfo{}, entries: fs.entries}, nil
	}
	info, err := fs.Stat(ctx, name)
	if err != nil {
		return nil, err
	}
	return &recordingFile{Reader: bytes.NewReader(fs.data), info: info, fs: fs}, nil
}

type recordingFile struct {
	*bytes.Reader
	info os.FileInfo
	fs   *listingFS
}

func (f *recordingFile) Read(p []byte) (int, error) {
	f.fs.mu.Lock()
	f.fs.readOffsets = append(f.fs.readOffsets, f.Size()-int64(f.Len()))
	f.fs.mu.Unlock()
	return f.Reader.Read(p)
}

func (f *recordingFile) Close() error                             { return nil }
func (f *recordingFile) Readdir(count int) ([]os.FileInfo, error) { return nil, os.ErrInvalid }
func (f *recordingFile) Stat() (os.FileInfo, error)               { return f.info, nil }
func (f *recordingFile) Write(p []byte) (int, error)              { return 0, os.ErrPermission }

func TestPropfindListingDoesNotReadFiles(t *testing.T) {
	fs := newListingFS("Movie.2024.1080p.mkv", "Movie.2024.1080p.nfo", "Movie.2024.1080p.par2")
	handler := &webdav.Handler{FileSystem: fs, LockSystem: webdav.NewMemLS()}

	r := httptest.NewRequest("PROPFIND", "/", nil)
	r.Header.Set("Depth", "1")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	require.Equal(t, http.StatusMultiStatus, w.Code)
	assert.Empty(t, fs.readOffsets, "a listing must not read the files")
	assert.Contains(t, w.Body.String(), "video/x-matroska")
	assert.Contains(t, w.Body.String(), "application/octet-stream", "unknown extension")
}

func TestRangeRequestDoesNotReadFileStart(t *testing.T) {
	fs := newListingFS("Movie.2024.1080p.mkv")
	handler := withContentType(&webdav.Handler{FileSystem: fs, LockSystem: webdav.NewMemLS()})

	r := httptest.NewRequest(http.MethodGet, "/Movie.2024.1080p.mkv", nil)
	r.Header.Set("Range", "bytes=1000-1999")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	require.Equal(t, http.StatusPartialContent, w.Code)
	assert.Equal(t, "video/x-matroska", w.Header().Get("Content-Type"))
	assert.Equal(t, []int64{1000}, fs.readOffsets, "only the requested range is read")
}
