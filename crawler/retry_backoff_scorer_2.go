package crawler

import (
	"time"
)

// RetryBackoffScorer scores the next retry time based on the given data
type RetryBackoffScorer struct {
	fallbackInterval time.Duration
	maxInterval       time.Duration
	 FailureCount     int
	LastFailureTime   time.Time
}

// NewRetryBackoffScorer initializes a new scorer with the given fallback and max intervals
func NewRetryBackoffScorer(fallbackInterval, maxInterval time.Duration) *RetryBackoffScorer {
	return &RetryBackoffScorer{
		fallbackInterval: fallbackInterval,
		maxInterval:       maxInterval,
	}
}

// Score calculates the next retry time based on the failure count and last failure time
func (s *RetryBackoffScorer) Score() time.Time {
	interval := s.calculateInterval()
	return time.Now().Add(interval)
}

func (s *RetryBackoffScorer) calculateInterval() time.Duration {
	if s.FailureCount < 3 || time.Since(s.LastFailureTime) < s.fallbackInterval {
		return s.fallbackInterval
	}
	interval := s.fallbackInterval * (1 << uint(s.FailureCount-3))
	if interval > s.maxInterval {
		return s.maxInterval
	}
	return interval
}

// Reset resets the scorer's internal state
func (s *RetryBackoffScorer) Reset() {
	s.FailureCount = 0
	s.LastFailureTime = time.Time{}
}
