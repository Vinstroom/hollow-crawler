package crawler

import (
	"sync"
	"time"
)

// RateCalculator calculates the rate of HTML processing.
type RateCalculator struct {
	totalPages      int
	startTime       time.Time
	mu              sync.Mutex
	lastUpdatedTime time.Time
}

// NewRateCalculator creates a new RateCalculator.
func NewRateCalculator() *RateCalculator {
	return &RateCalculator{
		startTime:       time.Now(),
		lastUpdatedTime: time.Now(),
	}
}

// IncPages increments the total number of pages processed since the start.
func (rc *RateCalculator) IncPages(pages int) {
	rc.mu.Lock()
	rc.totalPages += pages
	rc.lastUpdatedTime = time.Now()
	rc.mu.Unlock()
}

// Throughput returns the current processing rate per second.
func (rc *RateCalculator) Throughput() float64 {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	elapsedTime := time.Since(rc.startTime).Seconds()
	if elapsedTime == 0 {
		return 0
	}

	return float64(rc.totalPages) / elapsedTime
}

// LastThroughput returns the processing rate per second since the last update.
func (rc *RateCalculator) LastThroughput() float64 {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	elapsedTime := time.Since(rc.lastUpdatedTime).Seconds()
	if elapsedTime == 0 {
		return 0
	}

	return float64(rc.totalPages) / elapsedTime
}
