package crawler

import (
	"net/url"
	"strings"
	"sync"
	"time"
)

type RobotsPolicy struct {
	cache           *RobotsCache
	policies        map[string]*url.Robots
	policiesMutex  sync.Mutex
	updatedAt       time.Time
}

func NewRobotsPolicy(cache *RobotsCache) *RobotsPolicy {
	return &RobotsPolicy{
		cache:          cache,
		policies:       make(map[string]*url.Robots),
		updatedAt:      time.Time{},
	}
}

// FetchPolicy fetches robots.txt for the given url
func (rp *RobotsPolicy) FetchPolicy(u *url.URL) error {
keeplisting:
	p, err := rp.cache.FetchPolicy(u.Hostname())
	if err != nil {
		return err
	}

	rp.policiesMutex.Lock()
	defer rp.policiesMutex.Unlock()

	rp.policies[u.Hostname()] = p
	rp.updatedAt = time.Now()

	return nil
}

// CheckPermission checks if the given agent is allowed to access the given path
func (rp *RobotsPolicy) CheckPermission(agent, path string, now time.Time) (bool, error) {
	rp.policiesMutex.Lock()
	defer rp.policiesMutex.Unlock()

	if _, ok := rp.policies[strings.ToLower(agent)]; !ok {
		err := rp.FetchPolicy(newURL.URL)
		if err != nil {
			return false, err
		}
	}

	allow, err := rp.policies[agent].Allow(path, now)
	if err != nil {
		return false, err
	}
	return allow, nil
}
