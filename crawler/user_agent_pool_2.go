package crawler

import (
	"math/rand"
	"sync"
	"time"
)

// UserAgentPool represents a pool of user agents.
type UserAgentPool struct {
	agents         []string
	sampler        func() string
	samplerMu      sync.Mutex
	reloadInterval time.Duration
	reloadTicker   *time.Ticker
}

// NewUserAgentPool creates a new user-agent pool with the given user agents and sampling function.
// If reloadInterval is set, the pool will automatically refresh itself with the given function after the interval.
func NewUserAgentPool(agents []string, sampler func() string, reloadInterval time.Duration) *UserAgentPool {
	pool := &UserAgentPool{
		agents:         agents,
		sampler:        sampler,
		reloadInterval: reloadInterval,
	}

	if reloadInterval > 0 {
		pool.reloadTicker = time.NewTicker(reloadInterval)
		go pool.refresh()
	}

	return pool
}

// Sample returns a random user agent from the pool.
func (p *UserAgentPool) Sample() string {
	p.samplerMu.Lock()
	defer p.samplerMu.Unlock()

	if p.sampler != nil {
		return p.sampler()
	}

	return p.agents[rand.Intn(len(p.agents))]
}

// refresh is run as a goroutine to periodically update the user agent pool.
func (p *UserAgentPool) refresh() {
	for range p.reloadTicker.C {
		p.update()
	}
}

// update refreshes the user agent pool with the given function.
func (p *UserAgentPool) update() {
	newAgents := p.sampler()
	p.samplerMu.Lock()
	p.agents = newAgents
	p.samplerMu.Unlock()
}
