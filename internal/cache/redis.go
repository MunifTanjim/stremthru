package cache

import (
	"context"
	"time"

	"github.com/MunifTanjim/stremthru/internal/redis"
	"github.com/elastic/go-freelru"
	rc "github.com/go-redis/cache/v9"
	goredis "github.com/redis/go-redis/v9"
)

var (
	_ Cache[any] = (*RedisCache[any])(nil)
)

type localCache struct {
	c *freelru.LRU[string, []byte]
}

func (lc localCache) Set(key string, value []byte) {
	lc.c.Add(key, value)
}

func (lc localCache) Get(key string) ([]byte, bool) {
	return lc.c.Get(key)
}

func (lc localCache) Del(key string) {
	lc.c.Remove(key)
}

func newLocalCache(capacity uint32, lifetime time.Duration) localCache {
	lru, err := freelru.New[string, []byte](capacity, CacheHashKeyString)
	if err != nil {
		panic(err)
	}
	lru.SetLifetime(lifetime)
	return localCache{c: lru}
}

type RedisCache[V any] struct {
	c        *rc.Cache
	redis    *goredis.Client
	name     string
	lifetime time.Duration
}

func (cache *RedisCache[V]) GetName() string {
	return cache.name
}

func (cache *RedisCache[V]) Has(key string) bool {
	return cache.c.Exists(context.Background(), cache.name+":"+key)
}

func (cache *RedisCache[V]) Add(key string, value V) error {
	if key == "" {
		return nil
	}

	err := cache.c.Set(&rc.Item{
		Key:   cache.name + ":" + key,
		Value: value,
		TTL:   cache.lifetime,
	})
	return err
}

func (cache *RedisCache[V]) AddWithLifetime(key string, value V, lifetime time.Duration) error {
	// go-redis/cache replaces a ttl below a second with its 1h default
	if key == "" || lifetime < time.Second {
		return nil
	}

	err := cache.c.Set(&rc.Item{
		Key:   cache.name + ":" + key,
		Value: value,
		TTL:   lifetime,
	})
	return err
}

func (cache *RedisCache[V]) Get(key string, value *V) bool {
	err := cache.c.Get(context.Background(), cache.name+":"+key, value)
	if err != nil {
		return false
	}
	return true
}

func (cache *RedisCache[V]) Remove(key string) {
	cache.c.Delete(context.Background(), cache.name+":"+key)
}

func (cache *RedisCache[V]) redisKeys(keys []string) []string {
	redisKeys := make([]string, len(keys))
	for i, key := range keys {
		redisKeys[i] = cache.name + ":" + key
	}
	return redisKeys
}

// GetMany looks up all keys in one round trip.
func (cache *RedisCache[V]) GetMany(keys []string, fn func(i int, value V, found bool)) {
	if len(keys) == 0 {
		return
	}
	values, err := cache.redis.MGet(context.Background(), cache.redisKeys(keys)...).Result()
	for i := range keys {
		var value V
		found := false
		if err == nil {
			if b, ok := values[i].(string); ok {
				found = cache.c.Unmarshal([]byte(b), &value) == nil
			}
		}
		fn(i, value, found)
	}
}

// RemoveMany removes all keys in one round trip.
func (cache *RedisCache[V]) RemoveMany(keys []string) {
	if len(keys) == 0 {
		return
	}
	cache.redis.Del(context.Background(), cache.redisKeys(keys)...)
}

func newRedisCache[V any](conf *CacheConfig) *RedisCache[V] {
	redisClient := redis.GetClient()
	if redisClient == nil {
		errMsg := "failed to create cache"
		if conf.Name != "" {
			errMsg += ": " + conf.Name
		}
		panic(errMsg)
	}

	if conf.Lifetime == 0 {
		conf.Lifetime = 5 * time.Minute
	}

	cache := &RedisCache[V]{
		c: rc.New(&rc.Options{
			Redis: redisClient,
			// LocalCache: newLocalCache(1024, conf.Lifetime/2),
		}),
		redis:    redisClient,
		name:     conf.Name,
		lifetime: conf.Lifetime,
	}

	return cache
}
