package crawler

import (
	"context"
	"time"
)

// RetryBackoffState represents the state of the retry/backoff mechanism.
type RetryBackoffState int

const (
	Idle RetryBackoffState = iota
	Retry
	Backoff
	MaxRetriesExceeded
)

func (s RetryBackoffState) String() string {
	switch s {
	case Idle:
		return "Idle"
	case Retry:
		return "Retry"
	case Backoff:
		return "Backoff"
	case MaxRetriesExceeded:
		return "MaxRetriesExceeded"
	default:
		return "Unknown"
	}
}

// RetryBackoffSM is a state machine for managing retries and backoffs.
type RetryBackoffSM struct {
 state       RetryBackoffState
 retries     int
 backoffTime time.Duration
 maxRetries  int
 maxBackoff  time.Duration
}

// NewRetryBackoffSM creates a new RetryBackoffSM with the given configuration.
func NewRetryBackoffSM(maxRetries int, maxBackoff time.Duration) *RetryBackoffSM {
	return &RetryBackoffSM{
		state:       Idle,
		retries:     0,
		backoffTime: 0,
		maxRetries:  maxRetries,
		maxBackoff:  maxBackoff,
	}
}

// Transition updates the state of the state machine based on the given context.
func (sm *RetryBackoffSM) Transition(ctx context.Context) {
	switch sm.state {
	case Idle:
		if ctx.Err() == nil {
			sm.state = Retry
		}
	case Retry:
		if ctx.Err() != nil {
			sm.state = Backoff
			sm.backoffTime = sm.backoffTime + 1
			if sm.backoffTime > sm.maxBackoff {
				sm.backoffTime = sm.maxBackoff
			}
		} else {
			sm.state = Idle
			sm.backoffTime = 0
			sm.retries++
			if sm.retries >= sm.maxRetries {
				sm.state = MaxRetriesExceeded
			}
		}
	case Backoff:
		select {
		case <-ctx.Done():
			sm.state = Retry
			sm.backoffTime = 0
		case <-time.After(sm.backoffTime):
			sm.state = Retry
			sm.backoffTime = 0
		}
	case MaxRetriesExceeded:
		// This state is final; no transition is possible.
	}
}

// Sleep returns the duration to sleep based on the current state.
func (sm *RetryBackoffSM) Sleep() time.Duration {
	switch sm.state {
	case Backoff:
		return sm.backoffTime
	default:
		return 0
	}
}
