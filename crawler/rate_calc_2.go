package crawler

import (
	"fmt"
	"time"
)

// RateCalc calculates HTML extraction rates and implements retry/backoff.
type RateCalc struct {
	extractStarts int
	extractEnds   int
	startTime     time.Time
	retryCount    int       // Tracks retries
	retryLimit    int       // Max retries before giving up
	backoffDelay  time.Duration // Initial delay between retries
}

// NewRateCalc returns a new RateCalc instance with default retry limit and backoff delay.
func NewRateCalc() *RateCalc {
	return &RateCalc{
		startTime:    time.Now(),
		retryLimit:   3, // Default retry limit
		backoffDelay: 5 * time.Second, // Default backoff delay
	}
}

// OnExtractStart increments extractStarts and updates the start time.
func (r *RateCalc) OnExtractStart() {
	r.extractStarts++
	r.startTime = time.Now()
}

// OnExtractEnd increments extractEnds and resets retry count.
func (r *RateCalc) OnExtractEnd() {
	r.extractEnds++
	r.resetRetryCount() // Reset retry count
}

// RetryBackoff waits for the calculated backoff duration before retrying.
func (r *RateCalc) RetryBackoff() {
	backoff := r.backoffDelay * time.Duration(1<<uint(r.retryCount))
	time.Sleep(backoff)

	// Cap backoff delay to prevent exponential growth
	if r.backoffDelay > time.Hour {
		r.backoffDelay = time.Hour
	}

	r.retryCount++
	if r.retryCount > r.retryLimit {
		log.Warningf("Gave up after %d retries for extraction", r.retryLimit)
		r.resetRetryCount() // Reset retry count if max retries reached
	}
}

// resetRetryCount resets retry count and backoff delay.
func (r *RateCalc) resetRetryCount() {
	r.retryCount = 0
	r.backoffDelay = 5 * time.Second // Reset backoff delay
}

// Rate returns the current extraction rate (extracted per second) and related statistics.
func (r *RateCalc) Rate() (float64, int, int) {
	elapsed := time.Since(r.startTime).Seconds()
	rate := float64(r.extractEnds) / elapsed
	return rate, r.extractStarts - r.extractEnds, r.retryCount
}

// Format returns a human-readable string representing the extraction rate and statistics.
func (r *RateCalc) Format() string {
	rate, incomplete, retries := r.Rate()

	return fmt.Sprintf(
		"Extraction rate: %.2f extracted/s\nIncomplete: %d\nTotal retries: %d",
		rate,
		incomplete,
		retries,
	)
}

// TotalExtracted returns the total number of extracted HTMLs.
func (r *RateCalc) TotalExtracted() int {
	return r.extractEnds
}
