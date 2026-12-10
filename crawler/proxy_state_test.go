package crawler

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProxyStateMachine_SetProxyState(t *testing.T) {
	m := NewProxyStateMachine()
	proxy := "127.0.0.1"

	// Test setting proxy state
	m.SetProxyState(proxy, Idle)
	state, exists := m.GetProxyState(proxy)
	assert.Equal(t, Idle, state)
	assert.True(t, exists)

	// Test setting invalid proxy state
	m.SetProxyState(proxy, 99)
	state, exists = m.GetProxyState(proxy)
	assert.Equal(t, Idle, state) // No change, invalid state
	assert.True(t, exists)
}

func TestProxyStateMachine_GetProxyState(t *testing.T) {
	m := NewProxyStateMachine()
	proxy := "127.0.0.1"

	// Test getting non-existent proxy state
	state, exists := m.GetProxyState(proxy)
	assert.Equal(t, ProxyState(0), state)
	assert.False(t, exists)

	// Test getting proxy state after setting
	m.SetProxyState(proxy, Idle)
	state, exists = m.GetProxyState(proxy)
	assert.Equal(t, Idle, state)
	assert.True(t, exists)
}

func TestProxyStateMachine_TransitionProxyState(t *testing.T) {
	m := NewProxyStateMachine()
	proxy := "127.0.0.1"

	// Test transition with valid state
	m.SetProxyState(proxy, Idle)
	err := m.TransitionProxyState(proxy, idleToInUse)
	assert.NoError(t, err)
	state, exists := m.GetProxyState(proxy)
	assert.Equal(t, InUse, state)
	assert.True(t, exists)

	// Test transition with invalid state
	err = m.TransitionProxyState(proxy, inUseToFailed)
	assert.Equal(t, err, errors.New("invalid state transition from 0 to 2"))
}

func TestProxyStateMachine_TransitionToIdle(t *testing.T) {
	m := NewProxyStateMachine()
	proxy := "127.0.0.1"

	// Test transition after cooling down period
	m.TransitionToIdle(proxy)
	time.Sleep(time.Minute + time.Second) // Wait for the goroutine to finish
	state, exists := m.GetProxyState(proxy)
	assert.Equal(t, Idle, state)
	assert.True(t, exists)
}
```
