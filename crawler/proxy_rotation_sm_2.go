// Package crawler provides a state machine for proxy rotation and improved HTML extraction helpers.
package crawler

import (
	"errors"
	"fmt"
	"time"
)

// ProxyRotationSM is a state machine for managing proxy rotation.
type ProxyRotationSM struct {
	state     ProxyState
	transitionTime time.Time
}

// NewProxyRotationSM initializes a new ProxyRotationSM.
func NewProxyRotationSM() *ProxyRotationSM {
	return &ProxyRotationSM{
		state:     InitialProxyState,
		transitionTime: time.Now(),
	}
}

// Transition updates the state machine based on the given action.
func (sm *ProxyRotationSM) Transition(action ProxyAction) error {
	switch sm.state {
	case InitialProxyState:
		if action != StartRotation {
			return errors.New("invalid action for InitialProxyState")
		}
		sm.state = ProxyRotationInProgress
	case ProxyRotationInProgress:
		if action == StartRotation {
			return errors.New("already in ProxyRotationInProgress state")
		}
		sm.state = FinishedProxyRotation
	case FinishedProxyRotation:
		if action == StopRotation {
			return errors.New("already in FinishedProxyRotation state")
		}
		sm.state = InitialProxyState
	default:
		return errors.New("unknown proxy state")
	}
	sm.transitionTime = time.Now()
	return nil
}

// GetCurrentState returns the current state of the proxy rotation.
func (sm *ProxyRotationSM) GetCurrentState() ProxyState {
	return sm.state
}

// GetLastTransitionTime returns the time of the last state transition.
func (sm *ProxyRotationSM) GetLastTransitionTime() time.Time {
	return sm.transitionTime
}

// String returns a human-readable representation of the current state and last transition time.
func (sm *ProxyRotationSM) String() string {
	return fmt.Sprintf("Proxy rotation state: %s, Last transition: %s", sm.state, sm.transitionTime.Format(time.RFC3339))
}
