package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cacheEntries map[string]cacheEntry
	mux          sync.Mutex
}

func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.cacheEntries[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	entry, ok := c.cacheEntries[key]
	if !ok {
		return nil, ok
	}
	return entry.val, ok
}

func (c *Cache) reap(interval time.Duration) {
	c.mux.Lock()
	defer c.mux.Unlock()
	now := time.Now()
	for key, entry := range c.cacheEntries {
		if now.Sub(entry.createdAt) > interval {
			delete(c.cacheEntries, key)
		}
	}
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		cacheEntries: map[string]cacheEntry{},
		mux:          sync.Mutex{},
	}

	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			cache.reap(interval)
		}
	}()

	return &cache
}
