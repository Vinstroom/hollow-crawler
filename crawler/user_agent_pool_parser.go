package crawler

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type UserAgentPoolParser struct {
	pools     map[string][]string
	mutex     sync.Mutex
	lastUpdated time.Time
}

func NewUserAgentPoolParser() *UserAgentPoolParser {
	return &UserAgentPoolParser{
		pools:     make(map[string][]string),
		lastUpdated: time.Now(),
	}
}

func (p *UserAgentPoolParser) Parse(agent string) ([]string, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if time.Since(p.lastUpdated) > time.Minute {
		// TODO: Update user-agent pools periodically
		p.lastUpdated = time.Now()
	}

	agents, ok := p.pools[agent]
	return agents, ok
}

func (p *UserAgentPoolParser) Update pools map[string][]string {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.pools = pools
	p.lastUpdated = time.Now()
}
