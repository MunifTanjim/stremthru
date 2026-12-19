package cache

import (
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maypok86/otter/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testClock struct {
	now atomic.Int64
}

func (c *testClock) NowNano() int64 {
	return c.now.Load()
}

func (c *testClock) Tick(time.Duration) <-chan time.Time {
	return nil
}

func (c *testClock) Advance(d time.Duration) {
	c.now.Add(int64(d))
}

// useTestClock makes the otter caches created by the test use a clock that
// moves only on Advance.
func useTestClock(t *testing.T) *testClock {
	t.Helper()
	clock := &testClock{}
	clock.now.Store(time.Now().UnixNano())
	prev := otterClock
	otterClock = clock
	t.Cleanup(func() { otterClock = prev })
	return clock
}

func useTestCacheDir(t *testing.T) {
	t.Helper()
	prev := cacheDir
	cacheDir = t.TempDir()
	t.Cleanup(func() { cacheDir = prev })
}

func newTestOtterCache(t *testing.T, conf *CacheConfig) *otterCache[string] {
	t.Helper()
	c := newOtterCache[string](conf).(*otterCache[string])
	t.Cleanup(func() { c.otter.StopAllGoroutines() })
	return c
}

func assertCached(t *testing.T, c Cache[string], key, want string) {
	t.Helper()
	var got string
	if assert.True(t, c.Get(key, &got), "%s should be cached", key) {
		assert.Equal(t, want, got)
	}
	assert.True(t, c.Has(key), "%s should be cached", key)
}

func assertNotCached(t *testing.T, c Cache[string], key string) {
	t.Helper()
	var got string
	assert.False(t, c.Get(key, &got), "%s should not be cached", key)
	assert.False(t, c.Has(key), "%s should not be cached", key)
}

func TestOtterCacheLifetime(t *testing.T) {
	useTestCacheDir(t)
	clock := useTestClock(t)

	c := newTestOtterCache(t, &CacheConfig{Name: "test_lifetime", Lifetime: time.Minute})
	require.NoError(t, c.Add("default", "a"))
	require.NoError(t, c.AddWithLifetime("shorter", "b", 10*time.Second))
	require.NoError(t, c.AddWithLifetime("longer", "c", 2*time.Minute))
	require.NoError(t, c.AddWithLifetime("forever", "d", 0))
	require.NoError(t, c.Add("rewritten", "e"))

	clock.Advance(30 * time.Second)
	assertNotCached(t, c, "shorter")
	assertCached(t, c, "default", "a")
	require.NoError(t, c.Add("rewritten", "f"))

	clock.Advance(31 * time.Second)
	assertNotCached(t, c, "default")
	assertCached(t, c, "longer", "c")
	assertCached(t, c, "rewritten", "f")

	clock.Advance(time.Minute)
	assertNotCached(t, c, "longer")
	assertNotCached(t, c, "rewritten")

	clock.Advance(365 * 24 * time.Hour)
	assertCached(t, c, "forever", "d")
}

func TestOtterCacheWithoutLifetime(t *testing.T) {
	useTestCacheDir(t)
	clock := useTestClock(t)

	c := newTestOtterCache(t, &CacheConfig{Name: "test_no_lifetime"})
	require.NoError(t, c.Add("default", "a"))
	require.NoError(t, c.AddWithLifetime("expiring", "b", time.Minute))

	clock.Advance(61 * time.Second)
	assertNotCached(t, c, "expiring")

	clock.Advance(365 * 24 * time.Hour)
	assertCached(t, c, "default", "a")
}

func TestOtterCachePersistKeepsExpiry(t *testing.T) {
	useTestCacheDir(t)
	clock := useTestClock(t)

	conf := CacheConfig{Name: "test_persist", Lifetime: time.Hour, Persist: true}
	c := newTestOtterCache(t, &conf)
	require.NoError(t, c.Add("default", "a"))
	require.NoError(t, c.AddWithLifetime("shorter", "b", 10*time.Minute))
	require.NoError(t, c.persist())

	clock.Advance(20 * time.Minute)
	loaded := newTestOtterCache(t, &conf)
	assertCached(t, loaded, "default", "a")
	assertNotCached(t, loaded, "shorter")

	clock.Advance(41 * time.Minute)
	assertNotCached(t, loaded, "default")
}

func TestOtterCacheLoadsFileWithoutExpiry(t *testing.T) {
	useTestCacheDir(t)
	clock := useTestClock(t)

	// A file saved by a cache without expiration, as before lifetimes applied.
	old := otter.Must(&otter.Options[string, string]{})
	old.Set("old", "a")
	require.NoError(t, otter.SaveCacheToFile(old, filepath.Join(cacheDir, "test_old_file.gob")))

	c := newTestOtterCache(t, &CacheConfig{Name: "test_old_file", Lifetime: time.Hour, Persist: true})
	assertCached(t, c, "old", "a")

	clock.Advance(61 * time.Minute)
	assertNotCached(t, c, "old")
}
