package cache

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDiskBackedCache(t *testing.T) *diskBackedCache[string] {
	t.Helper()

	prevCacheDir := cacheDir
	cacheDir = t.TempDir()
	t.Cleanup(func() {
		cacheDir = prevCacheDir
	})

	return newDiskBackedCache[string](&CacheConfig{
		Name:       "test",
		MaxSize:    1 << 20,
		DiskBacked: true,
	}).(*diskBackedCache[string])
}

func TestDiskBackedCache_Get(t *testing.T) {
	t.Run("hit", func(t *testing.T) {
		c := newTestDiskBackedCache(t)
		require.NoError(t, c.Add("key", "value"))

		var value string
		assert.True(t, c.Get("key", &value))
		assert.Equal(t, "value", value)
	})

	t.Run("miss after remove", func(t *testing.T) {
		c := newTestDiskBackedCache(t)
		require.NoError(t, c.Add("key", "value"))
		c.Remove("key")

		var value string
		assert.False(t, c.Get("key", &value))
	})

	t.Run("miss for file without entry", func(t *testing.T) {
		c := newTestDiskBackedCache(t)
		require.NoError(t, c.Add("key", "value"))
		data, err := os.ReadFile(c.getFilePath("key"))
		require.NoError(t, err)
		c.Remove("key")
		// The file is left behind, as when its entry is removed between the
		// Set and the write in AddWithLifetime.
		require.NoError(t, os.WriteFile(c.getFilePath("key"), data, 0644))

		var value string
		assert.False(t, c.Get("key", &value))
	})

	t.Run("miss for entry without file", func(t *testing.T) {
		c := newTestDiskBackedCache(t)
		require.NoError(t, c.Add("key", "value"))
		require.NoError(t, os.Remove(c.getFilePath("key")))

		var value string
		assert.False(t, c.Get("key", &value))
		assert.False(t, c.Has("key"), "entry should be dropped")
	})
}
