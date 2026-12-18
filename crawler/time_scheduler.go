package crawler

import (
	"time"
)

// TimeScheduler manages scheduling of tasks based on time/date.
type TimeScheduler struct {
	nextCrawlTime time.Time
}

// NewTimeScheduler initializes a new TimeScheduler with the given start time.
func NewTimeScheduler(startTime time.Time) *TimeScheduler {
	return &TimeScheduler{
		nextCrawlTime: startTime,
	}
}

// CanCrawl checks if it's time to crawl based on the last crawl time and the defined schedule.
func (ts *TimeScheduler) CanCrawl(lastCrawlTime time.Time) bool {
	currentTime := time.Now()
	if currentTime.After(ts.nextCrawlTime) {
		ts.nextCrawlTime = ts.calculateNextCrawlTime(currentTime)
		return true
	}
	return false
}

// SetLastCrawlTime updates the last crawl time and adjusts the next crawl time if necessary.
func (ts *TimeScheduler) SetLastCrawlTime(lastCrawlTime time.Time) {
	ts.nextCrawlTime = ts.calculateNextCrawlTime(lastCrawlTime)
}

// calculateNextCrawlTime calculates the time for the next crawl based on the current time and the desired schedule.
func (ts *TimeScheduler) calculateNextCrawlTime(currentTime time.Time) time.Time {
	// Implement the desired schedule logic here.
	// For simplicity, let's assume a daily schedule starting from midnight.
	return currentTime.Add(24 * time.Hour)
}
