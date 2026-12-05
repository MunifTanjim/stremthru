package cache

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDiskBackedCache(t *testing.T, conf *CacheConfig) *diskBackedCache[string] {
	t.Helper()
	conf.DiskBacked = true
	c := newDiskBackedCache[string](conf).(*diskBackedCache[string])
	t.Cleanup(func() { c.otter.StopAllGoroutines() })
	return c
}

func TestDiskBackedCacheLifetime(t *testing.T) {
	useTestCacheDir(t)
	clock := useTestClock(t)

	c := newTestDiskBackedCache(t, &CacheConfig{Name: "test_disk_lifetime", Lifetime: time.Minute})
	require.NoError(t, c.Add("default", "a"))
	require.NoError(t, c.AddWithLifetime("longer", "b", time.Hour))
	require.NoError(t, c.AddWithLifetime("forever", "c", 0))

	clock.Advance(61 * time.Second)
	assertNotCached(t, c, "default")
	assertCached(t, c, "longer", "b")

	c.otter.CleanUp()
	assert.NoFileExists(t, c.getFilePath("default"))
	assert.FileExists(t, c.getFilePath("longer"))

	clock.Advance(365 * 24 * time.Hour)
	assertNotCached(t, c, "longer")
	assertCached(t, c, "forever", "c")

	c.otter.CleanUp()
	assert.NoFileExists(t, c.getFilePath("longer"))
	assert.FileExists(t, c.getFilePath("forever"))
}

func TestDiskBackedCacheReAddAfterExpiry(t *testing.T) {
	useTestCacheDir(t)
	clock := useTestClock(t)

	c := newTestDiskBackedCache(t, &CacheConfig{Name: "test_disk_readd", Lifetime: time.Minute})
	require.NoError(t, c.Add("key", "old"))

	// The expired entry is still in the cache until the clean up removes it,
	// which must not remove the file of the new entry.
	clock.Advance(61 * time.Second)
	require.NoError(t, c.Add("key", "new"))
	c.otter.CleanUp()

	assertCached(t, c, "key", "new")
	assert.FileExists(t, c.getFilePath("key"))
}

func TestDiskBackedCacheReplace(t *testing.T) {
	useTestCacheDir(t)

	c := newTestDiskBackedCache(t, &CacheConfig{Name: "test_disk_replace"})
	require.NoError(t, c.Add("key", "old"))
	require.NoError(t, c.Add("key", "new"))
	c.otter.CleanUp()

	assertCached(t, c, "key", "new")
	entries, err := os.ReadDir(c.dir)
	require.NoError(t, err)
	if assert.Len(t, entries, 1) {
		assert.Equal(t, "key", entries[0].Name())
	}
}

// TestDiskBackedCacheConcurrentGetDuringAdd reads each key while it is added.
// A read must not see the entry before its file is complete, or it drops the
// entry and leaves the file behind without one.
func TestDiskBackedCacheConcurrentGetDuringAdd(t *testing.T) {
	useTestCacheDir(t)

	c := newTestDiskBackedCache(t, &CacheConfig{Name: "test_disk_concurrent"})
	value := strings.Repeat("x", 256<<10)

	const keyCount = 200
	var current atomic.Int64
	current.Store(-1)
	done := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
				}
				var got string
				if c.Get("key"+strconv.FormatInt(current.Load(), 10), &got) && got != value {
					t.Error("partial value")
					return
				}
			}
		}()
	}
	for i := range keyCount {
		current.Store(int64(i))
		require.NoError(t, c.Add("key"+strconv.Itoa(i), value))
	}
	close(done)
	wg.Wait()

	for i := range keyCount {
		key := "key" + strconv.Itoa(i)
		_, hasEntry := c.otter.GetEntryQuietly(key)
		_, err := os.Stat(c.getFilePath(key))
		hasFile := err == nil
		assert.Equal(t, hasEntry, hasFile, "%s: entry %v, file %v", key, hasEntry, hasFile)
		assertCached(t, c, key, value)
	}
}
