package crawler

import (
	"math/rand"
	"sync"
	"time"
)

// UserAgentPool represents a pool of user-agents.
type UserAgentPool struct {
	agents   []string
	mu       sync.Mutex
	rotation time.Duration
	rand     *rand.Rand
}

// NewUserAgentPool creates a new user-agent pool with the given agents and rotation duration.
func NewUserAgentPool(agents []string, rotation time.Duration) *UserAgentPool {
	return &UserAgentPool{
		agents:   agents,
		rotation: rotation,
		rand:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Get returns a random user-agent from the pool and rotates the pool after the specified duration.
func (p *UserAgentPool) Get() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	index := p.rand.Intn(len(p.agents))
	ua := p.agents[index]

	// Rotate the pool after the specified duration.
	if time.Since(p.agents[0].RotationTime) > p.rotation {
		p.agents = append(p.agents[1:], p.agents[0])
		p.agents[0].RotationTime = time.Now()
	}

	return ua
}

// UserAgent represents a single user-agent in the pool.
type UserAgent struct {
	String    string
	RotationTime time.Time
}
