package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	time time.Time
	val  []byte
}

type Cache struct {
	interval time.Duration
	entries  map[string]cacheEntry
	mu       sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{interval: interval, entries: map[string]cacheEntry{}, mu: sync.Mutex{}}
	go cache.reapLoop()

	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	defer c.mu.Unlock()

	c.mu.Lock()
	c.entries[key] = cacheEntry{time: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	defer c.mu.Unlock()

	c.mu.Lock()
	entry, ok := c.entries[key]
	if !ok {
		return []byte{}, false
	}
	return entry.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker((c.interval))

	for range ticker.C {
		for key, entry := range c.entries {
			if time.Since(entry.time) > c.interval {
				delete(c.entries, key)
			}
		}
	}
}
