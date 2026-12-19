package cache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestCachedValueConcurrentUse is meant for -race: the value and its stale
// time are written by the loader while other callers read them.
func TestCachedValueConcurrentUse(t *testing.T) {
	var loads atomic.Int64
	cv := NewCachedValue(CachedValueConfig[int64]{
		Get: func() (int64, error) {
			return loads.Add(1), nil
		},
		TTL: time.Hour,
	})

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				v, err := cv.Get()
				assert.NoError(t, err)
				assert.Positive(t, v)
				cv.StaleAt()
				cv.Invalidate()
			}
		}()
	}
	wg.Wait()
}

func TestCachedValueKeepsValueOnError(t *testing.T) {
	errLoad := errors.New("load failed")
	var fail atomic.Bool
	var loads atomic.Int64
	cv := NewCachedValue(CachedValueConfig[int64]{
		Get: func() (int64, error) {
			if fail.Load() {
				return 0, errLoad
			}
			return loads.Add(1), nil
		},
		TTL: time.Hour,
	})

	v, err := cv.Get()
	assert.NoError(t, err)
	assert.Equal(t, int64(1), v)
	staleAt := cv.StaleAt()

	v, err = cv.Get()
	assert.NoError(t, err)
	assert.Equal(t, int64(1), v, "fresh value is not reloaded")

	cv.Invalidate()
	fail.Store(true)
	v, err = cv.Get()
	assert.ErrorIs(t, err, errLoad)
	assert.Equal(t, int64(1), v, "failed reload returns the previous value")
	assert.True(t, cv.StaleAt().Before(staleAt), "failed reload keeps the value stale")

	fail.Store(false)
	v, err = cv.Get()
	assert.NoError(t, err)
	assert.Equal(t, int64(2), v)
}
