package crawler

import (
	"fmt"
	"sync"
	"time"
)

// URLFrontierStats contains statistics about the URL frontier.
type URLFrontierStats struct {
	urlFrontier *URLFrontier
	startTime    time.Time
	mu           sync.Mutex
 totalURLs      int
 newURLs        int
 dupURLs        int
 processedURLs int
}

// NewURLFrontierStats creates a new URLFrontierStats instance.
func NewURLFrontierStats(urlFrontier *URLFrontier) *URLFrontierStats {
	return &URLFrontierStats{
		urlFrontier: urlFrontier,
		startTime:    time.Now(),
	}
}

// Update updates the statistics with the given URL action.
func (s *URLFrontierStats) Update(action URLFrontierAction) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch action.Type {
	case URLFrontierAdd:
		s.totalURLs++
		if action eradicated {
			s.dupURLs++
		} else {
			s.newURLs++
		}
	case URLFrontierProcess:
		s.processedURLs++
	}
}

// Stats returns the current statistics.
func (s *URLFrontierStats) Stats() (time.Duration, int, int, int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return time.Since(s.startTime), s.totalURLs, s.newURLs, s.dupURLs, s.processedURLs
}

// String returns a string representation of the statistics.
func (s *URLFrontierStats) String() string {
	duration, totalURLs, newURLs, dupURLs, processedURLs := s.Stats()
	return fmt.Sprintf("URL Frontier Stats: %v\nTotal URLs: %d\nNew URLs: %d\nDuplicate URLs: %d\nProcessed URLs: %d",
		duration, totalURLs, newURLs, dupURLs, processedURLs)
}
