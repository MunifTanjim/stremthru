package cache

import (
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

type CachedValue[T any] struct {
	g       singleflight.Group
	get     func() (T, error)
	mu      sync.RWMutex
	staleAt time.Time
	ttl     time.Duration
	value   T
}

func (cv *CachedValue[T]) load() (T, time.Time) {
	cv.mu.RLock()
	defer cv.mu.RUnlock()
	return cv.value, cv.staleAt
}

func (cv *CachedValue[T]) Get() (T, error) {
	value, staleAt := cv.load()
	if staleAt.Before(time.Now()) {
		_, err, _ := cv.g.Do("", func() (any, error) {
			v, err := cv.get()
			if err != nil {
				return nil, err
			}
			cv.mu.Lock()
			cv.value = v
			cv.staleAt = time.Now().Add(cv.ttl)
			cv.mu.Unlock()
			return nil, nil
		})
		value, _ = cv.load()
		if err != nil {
			return value, err
		}
	}
	return value, nil
}

func (cv *CachedValue[T]) Invalidate() {
	cv.mu.Lock()
	cv.staleAt = time.Unix(0, 0)
	cv.mu.Unlock()
}

func (cv *CachedValue[T]) StaleAt() time.Time {
	_, staleAt := cv.load()
	return staleAt
}

type CachedValueConfig[T any] struct {
	Get func() (T, error)
	TTL time.Duration
}

func NewCachedValue[T any](conf CachedValueConfig[T]) *CachedValue[T] {
	return &CachedValue[T]{
		get:     conf.Get,
		staleAt: time.Unix(0, 0),
		ttl:     conf.TTL,
	}
}
