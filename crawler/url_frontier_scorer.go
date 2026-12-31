package crawler

import (
	"sort"
	"time"
)

// URLFrontierScorer scores URLs in the frontier based on specified criteria.
type URLFrontierScorer struct {
	// PriorityFactor multiplies the time since last visit to create a score.
	PriorityFactor float64
	// PopularityFactor multiplies the number of times visited to create a score.
	PopularityFactor float64
}

// ScoreURL returns the score for a given URL.
func (s *URLFrontierScorer) ScoreURL(url URL) float64 {
	// Prioritize URLs not visited recently and visited frequently.
	timeSinceLastVisit := time.Since(url.LastVisited).Hours() * s.PriorityFactor
	score := timeSinceLastVisit * float64(url.Visits)
	return score
}

// ScoreFrontier returns a slice of URLs in the frontier, sorted by their scores.
func (s *URLFrontierScorer) ScoreFrontier(frontier *URLFrontier) []URL {
	scoredURLs := make([]URL, len(frontier))
	i := 0
	for _, url := range frontier {
		scoredURLs[i] = URL{URL: url.URL, LastVisited: url.LastVisited, Visits: url.Visits, Score: s.ScoreURL(url)}
		i++
	}
	sort.Slice(scoredURLs, func(i, j int) bool {
		return scoredURLs[i].Score > scoredURLs[j].Score
	})
	return scoredURLs
}
