package crawler

import (
	"testing"
)

func TestScoreURL(t *testing.T) {
	testCases := []struct {
		url    string
		score  DedupScore
	}{
		{"", DedupScoreMin},
		{"example.com", 60},
		{"example.com/path", 55},
		{"example.com/path?param=value", 45},
		{strings.Repeat("/", 11), 45},
		{strings.Repeat("a", 101), 100},
		{strings.Repeat("a", 2049), 90},
		{strings.Repeat("a", 3000), DedupScoreMin + 10},
	}

	for _, tc := range testCases {
		score := ScoreURL(tc.url)
		if score != tc.score {
			t.Errorf("ScoreURL(%q) = %d; want %d", tc.url, score, tc.score)
		}
	}
}
