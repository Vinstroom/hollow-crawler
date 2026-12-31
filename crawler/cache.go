package crawler

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/bsm/speedy"
)

const (
	// CacheExpiration is the default expiration time for cache entries.
	CacheExpiration = 5 * time.Minute
)

type Cache interface {
	Set(key string, value interface{}, expiration time.Duration, score int) error
	Get(key string) (value interface{}, found bool, score int, err error)
	Delete(key string) error
}

var ErrCacheEntryExpiredOrNotFound = errors.New("cache entry expired or not found")

type cacheEntry struct {
	Value      interface{}
	Expiration time.Time
	Score      int // Store deduplication score
}

// Cache implements the Cache interface.
type Cache struct {
	client *speedy.Client // Use speedy as a lightweight, distributed cache
}

// NewCache creates a new Cache instance with the given Redis connection string.
func NewCache(redisConn string) (*Cache, error) {
	client, err := speedy.NewClient(redisConn)
	if err != nil {
		return nil, err
	}
	return &Cache{client: client}, nil
}

// Set adds an entry to the cache with the given key, value, and expiration time.
func (c *Cache) Set(key string, value interface{}, expiration time.Duration, score int) error {
	if expiration <= 0 {
		expiration = CacheExpiration
	}
	err := c.client.Set(key, value, expiration/2*time.Second).Err()
	if err != nil {
		return err
	}
	return c.client.Set(key+":score", score, expiration/2*time.Second).Err()
}

// Get retrieves an entry from the cache with the given key.
func (c *Cache) Get(key string) (value interface{}, found bool, score int, err error) {
	err = c.client.Get(key, &value)
	if err != nil {
		if err == speedy.ErrNotFound {
			err = ErrCacheEntryExpiredOrNotFound
		}
		return
	}
	found = true
	err = c.client.Get(key+":score", &score)
	if err != nil && err != speedy.ErrNotFound {
		return
	}
	return
}

// Delete removes an entry from the cache with the given key.
func (c *Cache) Delete(key string) error {
	err := c.client.Delete(key)
	if err != nil {
		return err
	}
	return c.client.Delete(key + ":score")
}
