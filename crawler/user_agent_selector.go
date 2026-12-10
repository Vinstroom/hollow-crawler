package crawler

import (
	"fmt"
	"math/rand"
	"time"
)

// UserAgentSelector selects a user agent from the pool based on a specific strategy.
type UserAgentSelector struct {
	pool          []string
	lastSelected  int
	lastSelectedAt time.Time
}

// NewUserAgentSelector returns a new UserAgentSelector with the given user agent pool.
func NewUserAgentSelector(userAgentPool []string) *UserAgentSelector {
	return &UserAgentSelector{
		pool:          userAgentPool,
		lastSelected:  rand.Intn(len(userAgentPool)),
		lastSelectedAt: time.Now(),
	}
}

// Select returns a randomly selected user agent from the pool that hasn't been used recently.
// If no user agent has been used recently, it returns the one used last.
func (s *UserAgentSelector) Select() string {
	now := time.Now()
	if now.Sub(s.lastSelectedAt).Hours() > 1 {
		s.lastSelected = rand.Intn(len(s.pool))
		s.lastSelectedAt = now
	}

	selectedUA := s.pool[s.lastSelected]
	fmt.Printf("Selected user agent: %s\n", selectedUA)
	return selectedUA
}
