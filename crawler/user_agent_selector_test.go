package crawler

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestUserAgentSelector_Select(t *testing.T) {
	uaPool := []string{"User-Agent-1", "User-Agent-2", "User-Agent-3"}
	s := NewUserAgentSelector(uaPool)

	// Test initial selection
	ua := s.Select()
	assert.Contains(t, uaPool, ua)

	// Test selection after one hour
	time.Sleep(1 * time.Hour)
	ua = s.Select()
	assert.Equal(t, ua, "User-Agent-1") // Expect the last used UA as it hasn't been an hour since last selection

	// Test selection after two hours
	time.Sleep(2 * time.Hour)
	ua = s.Select()
	assert.NotEqual(t, ua, "User-Agent-1") // Expect a different UA as it has been more than an hour since last selection
}
