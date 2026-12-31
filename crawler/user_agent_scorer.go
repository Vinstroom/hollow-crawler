package crawler

import (
	"sort"
	"time"
)

// UserAgentScore represents the score given to a user agent based on various criteria.
type UserAgentScore struct {
	// Total requests made using this user agent.
	TotalRequests int
	// Last request time using this user agent.
	LastRequestTime time.Time
	// Success requests made using this user agent.
	SuccessRequests int
	// Failed requests made using this user agent.
	FailedRequests int
}

// UserAgentScorer scores user agents based on their performance and recency.
type UserAgentScorer struct {
	// DecayFactor controls how quickly scores decay over time. Higher values decay faster.
	DecayFactor float64
}

// Score calculates the score for a user agent.
func (s *UserAgentScorer) Score(ua string, stats UserAgentStats) float64 {
	// Calculate recency score (higher if last request was more recent).
	recencyScore := 1 - (float64(time.Since(stats.LastRequestTime)) / (24 * time.Hour))

	// Calculate success rate (higher if more requests were successful).
	successRate := float64(stats.SuccessRequests) / float64(stats.TotalRequests)

	// Calculate failure rate (higher if more requests failed).
	failureRate := 1 - successRate

	// Calculate a combined score based on recency and success rate.
	score := (recencyScore * (1 - s.DecayFactor) + successRate * s.DecayFactor) / 2

	return score
}

// ScoreUserAgents scores a list of user agents and returns them sorted by score.
func (s *UserAgentScorer) ScoreUserAgents(uaPool *UserAgentPool) []UserAgent {
	scores := make(map[string]float64)
	for ua, stats := range uaPool.UserAgentStats {
		scores[ua] = s.Score(ua, stats)
	}

	// Sort user agents by score.
	uas := make([]UserAgent, 0, len(scores))
	for ua, score := range scores {
		uas = append(uas, UserAgent{Name: ua, Score: score})
	}
	sort.Slice(uas, func(i, j int) bool {
		return uas[i].Score > uas[j].Score
	})

	return uas
}
