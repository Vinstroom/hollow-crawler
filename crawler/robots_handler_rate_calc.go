package crawler

import (
	"sync"
	"time"

	"github.com/-Schollz/crawler/robots"
)

// RobotsRateCalc handles rate limiting based on robots.txt rules.
type RobotsRateCalc struct {
	robotsPolicy *robots.Policy
	mu          sync.Mutex
	crawlTimes  map[string]map[string]time.Time
}

// NewRobotsRateCalc creates a new rate calculator using the given policy.
func NewRobotsRateCalc(policy *robots.Policy) *RobotsRateCalc {
	return &RobotsRateCalc{
		robotsPolicy: policy,
		crawlTimes:   make(map[string]map[string]time.Time),
	}
}

// CanCrawl checks if a site can be crawled within the rate limits.
func (r *RobotsRateCalc) CanCrawl(url, path string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	crawlTimes, exists := r.crawlTimes[url]
	if !exists {
		crawlTimes = make(map[string]time.Time)
		r.crawlTimes[url] = crawlTimes
	}

	crawlTime, exists := crawlTimes[path]
	if !exists {
		return true
	}

	if time.Since(crawlTime).Minutes() >= r.robotsPolicy.GetCrawlDelay(path) {
		crawlTimes[path] = time.Now()
		return true
	}

	return false
}
