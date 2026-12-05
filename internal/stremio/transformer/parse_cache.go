package stremio_transformer

import (
	"hash/maphash"

	"github.com/elastic/go-freelru"
)

// parseCache memoizes successful parses keyed by the source blob. Keys are the
// full content, so entries never go stale and need no invalidation. Cached
// values are shared across goroutines and must never be mutated.
type parseCache[K comparable, V any] struct {
	lru *freelru.SyncedLRU[K, V]
}

func newParseCache[K comparable, V any](capacity uint32) parseCache[K, V] {
	seed := maphash.MakeSeed()
	lru, err := freelru.NewSynced[K, V](capacity, func(key K) uint32 {
		return uint32(maphash.Comparable(seed, key))
	})
	if err != nil {
		panic(err)
	}
	return parseCache[K, V]{lru: lru}
}

func (c parseCache[K, V]) get(key K) (V, bool) {
	return c.lru.Get(key)
}

func (c parseCache[K, V]) add(key K, value V) {
	c.lru.Add(key, value)
}
