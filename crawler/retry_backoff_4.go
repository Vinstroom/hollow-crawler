package crawler

import (
	"sync"
	"time"
)

// RetryBackoff represents the retry/backoff strategy for a URL.
type RetryBackoff struct {
	NumRetries int
	Backoff    time.Duration
	LastError  error
	Lock       sync.Mutex
}

// IncRetries increases the number of retries for this URL.
func (rb *RetryBackoff) IncRetries() {
	rb.Lock.Lock()
	defer rb.Lock.Unlock()
	rb.NumRetries++
}

// Reset resets the retry/backoff strategy for this URL.
func (rb *RetryBackoff) Reset() {
	rb.Lock.Lock()
	defer rb.Lock.Unlock()
	rb.NumRetries = 0
	rb.Backoff = 0
	rb.LastError = nil
}

// SetBackoff sets the backoff duration for this URL.
// If the duration is less than the current backoff, it will be ignored.
func (rb *RetryBackoff) SetBackoff(backoff time.Duration) {
	rb.Lock.Lock()
	defer rb.Lock.Unlock()
	if backoff >= rb.Backoff {
		rb.Backoff = backoff
	}
}

// GetBackoff returns the current backoff duration for this URL.
func (rb *RetryBackoff) GetBackoff() time.Duration {
	rb.Lock.Lock()
	defer rb.Lock.Unlock()
	return rb.Backoff
}

// RecordError records the error that caused the retry for this URL.
func (rb *RetryBackoff) RecordError(err error) {
	rb.Lock.Lock()
	defer rb.Lock.Unlock()
	rb.LastError = err
}

// GetLastError returns the last recorded error for this URL.
func (rb *RetryBackoff) GetLastError() error {
	rb.Lock.Lock()
	defer rb.Lock.Unlock()
	return rb.LastError
}
