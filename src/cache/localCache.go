package cache

import (
	"time"

	"github.com/patrickmn/go-cache"
)

// this is just for typing purposes, go cache uses a typical
// map[string]interface{}
// I dont want to have something LIKE that in my code XD
type LocalCache[T any] struct {
	cache *cache.Cache
}

func (c *LocalCache[T]) Get(key string) (T, bool) {
	v, ok := c.cache.Get(key)
	if !ok {
		return *new(T), false
	}
	return v.(T), true
}
func (c *LocalCache[T]) Set(key string, value T, duration time.Duration) {
	c.cache.Set(key, value, duration)
}

// SetIfAbsent stores value only when key is not present. It is atomic with
// respect to other SetIfAbsent callers.
func (c *LocalCache[T]) SetIfAbsent(key string, value T, duration time.Duration) bool {
	return c.cache.Add(key, value, duration) == nil
}
func (c *LocalCache[T]) Delete(key string) {
	c.cache.Delete(key)
}
func NewLocalCache[T any](defaultExpiration time.Duration, cleanupInterval time.Duration) *LocalCache[T] {
	c := cache.New(defaultExpiration, cleanupInterval)
	return &LocalCache[T]{cache: c}
}
