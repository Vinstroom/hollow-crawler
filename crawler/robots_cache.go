package crawler

import (
	"sync"
	"time"
)

// robotsCache is a simple caching decorator for robots policies.
type robotsCache struct {
	policy   robotsPolicy
	cached   map[string]*robotsPolicy
	cacheMutex sync.Mutex
	expiry    time.Duration
}

func newRobotsCache(p robotsPolicy, expiry time.Duration) *robotsCache {
	return &robotsCache{
		policy:  p,
		expiry:  expiry,
		cached:  make(map[string]*robotsPolicy),
	}
}

// Handle checks the cache first, then fetches and caches the robots policy.
func (c *robotsCache) Handle(u string, agent string, allowed bool) (bool, time.Time, error) {
	c.cacheMutex.Lock()
	defer c.cacheMutex.Unlock()

	if t, ok := c.cached[u]; ok && time.Since(t.lastFetched) < c.expiry {
		return t.Allowed(agent, allowed)
	}

	t, err := c.policy.Handle(u, agent, allowed)
	if err != nil {
		return false, time.Time{}, err
	}

	c.cached[u] = t
	return t.Allowed(agent, allowed)
}
