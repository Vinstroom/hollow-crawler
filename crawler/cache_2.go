package crawler

import (
	"sync"
	"time"
)

// Cache is a simple decorator that adds caching behavior to the Deduplicator.
type Cache struct {
	d Deduplicator
	cache map[string]*time.Time
	mutex sync.Mutex
}

// NewCache returns a new Cache decorator.
func NewCache(d Deduplicator) *Cache {
	return &Cache{
		d:    d,
		cache: make(map[string]*time.Time),
	}
}

// Deduplicate checks if the URL has been crawled within the last 24 hours.
func (c *Cache) Deduplicate(url string) bool {
	c.mutex.Lock()
	t, exists := c.cache[url]
	c.mutex.Unlock()

	if exists && time.Since(*t) < 24*time.Hour {
		return true
	}

	return c.d.Deduplicate(url)
}

// CacheURL caches the URL's crawling time.
func (c *Cache) CacheURL(url string) {
	c.mutex.Lock()
	c.cache[url] = &time.Now()
	c.mutex.Unlock()
}
