package crawler

import (
	"html"
	"testing"
	"time"
)

type timeStampTestCase struct {
	name          string
	htmlStr       string
	expected     string
	retryInterval time.Duration
	retryCount    int
}

func TestTimeStamp(t *testing.T) {
	testCases := []timeStampTestCase{
		{
			name:          "no_time_tags",
			htmlStr:       "<p>No time tags here</p>",
			expected:      "",
		},
		{
			name:          "invalid_dates",
			htmlStr:       `<time datetime="invalid">Invalid</time>`,
			expected:      "",
		},
		{
			name:          "future_dates",
			htmlStr:       `<time datetime="2100-01-01T00:00:00Z">Future</time>`,
			expected:      "",
		},
		{
			name:          "multiple_dates",
			htmlStr:       `<time datetime="2022-01-01T00:00:00Z">Old</time><time datetime="2020-01-01T00:00:00Z">Newer</time>`,
			expected:      "Published on Older on January 1, 2020",
		},
		{
			name:          "multiple_invalid_dates",
			htmlStr:       `<time datetime="2020-01-01T00:00:00Z">Old</time><time>Invalid</time>`,
			expected:      "Published on Older on January 1, 2020",
		},
		{
			name:          "hostname_unavailable",
			htmlStr:       "<p>Hostname unavailable</p>",
			expected:      "",
			retryInterval: 1 * time.Second,
			retryCount:    3,
		},
		{
			name:          "emptySTAMP",
			htmlStr:       "<p>Empty STAMP</p>",
			expected:      "",
			retryInterval: 1 * time.Second,
			retryCount:    1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := retryBackoff(func() string {
				return TimeStamp(tc.htmlStr)
			}, tc.retryInterval, tc.retryCount, t)

			if result != tc.expected {
				t.Errorf("Expected %q, got %q", tc.expected, result)
			}
		})
	}
}

// retryBackoff is a function to retry a function with a given interval and count
func retryBackoff(f func() string, interval time.Duration, count int, t testing.TB) string {
	for i := 0; i < count; i++ {
		res := f()
		if res != "" {
			return res
		}
		time.Sleep(interval)
	}
	t.Fatalf("Function did not return expected result after %d retries", count)
	return ""
}
