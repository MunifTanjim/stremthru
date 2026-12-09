package realdebrid

import (
	"testing"

	"github.com/MunifTanjim/stremthru/internal/request"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/stretchr/testify/assert"
)

func TestIdHashMapCacheDoesNotMutateSharedMap(t *testing.T) {
	c := NewStoreClient(&StoreClientConfig{})
	params := &store.ListMagnetsParams{Ctx: request.Ctx{APIKey: t.Name()}}
	const hash = "0123456789abcdef0123456789abcdef01234567"

	c.addIdHashMapCache(params, "id1", hash)

	// AddMagnet ranges over the cached map without holding the lock.
	seen := map[string]bool{}
	assert.True(t, c.idsByHashCache.Get(c.getCacheKey(params, hash), &seen))

	c.addIdHashMapCache(params, "id2", hash)
	assert.Equal(t, map[string]bool{"id1": true}, seen)

	c.removeIdHashMapCache(params, "id1", hash)
	assert.Equal(t, map[string]bool{"id1": true}, seen)

	current := map[string]bool{}
	assert.True(t, c.idsByHashCache.Get(c.getCacheKey(params, hash), &current))
	assert.Equal(t, map[string]bool{"id2": true}, current)

	c.removeIdHashMapCache(params, "id2", hash)
	assert.False(t, c.idsByHashCache.Get(c.getCacheKey(params, hash), &current))
}
