package cache

// getMany is GetMany for caches whose Get is local.
func getMany[V any](c Cache[V], keys []string, fn func(i int, value V, found bool)) {
	for i, key := range keys {
		var value V
		found := c.Get(key, &value)
		fn(i, value, found)
	}
}

// removeMany is RemoveMany for caches whose Remove is local.
func removeMany[V any](c Cache[V], keys []string) {
	for _, key := range keys {
		c.Remove(key)
	}
}

func (cache *LRUCache[V]) GetMany(keys []string, fn func(i int, value V, found bool)) {
	for i, key := range keys {
		cache.m.Lock()
		value, found := cache.c.Get(key)
		cache.m.Unlock()
		fn(i, value, found)
	}
}

func (cache *LRUCache[V]) RemoveMany(keys []string) {
	removeMany(cache, keys)
}

func (c *otterCache[V]) GetMany(keys []string, fn func(i int, value V, found bool)) {
	getMany(c, keys, fn)
}

func (c *otterCache[V]) RemoveMany(keys []string) {
	removeMany(c, keys)
}

func (c *diskBackedCache[V]) GetMany(keys []string, fn func(i int, value V, found bool)) {
	getMany(c, keys, fn)
}

func (c *diskBackedCache[V]) RemoveMany(keys []string) {
	removeMany(c, keys)
}
