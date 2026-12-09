// retry_normalizer.go
package crawler

import (
	"time"
	"regexp"
)

// NormalizeRetryBackoff normalizes retry/backoff strings to a consistent format.
func NormalizeRetryBackoff(backoff string) (string, error) {
	// Match and capture the delay portion of the retry/backoff string.
	re := regexp.MustCompile(`(\d+)(\w+)`)
	matches := re.FindStringSubmatch(backoff)
	if len(matches) < 3 {
		return "", ErrInvalidRetryBackoff
	}

	amount := matches[1]
	unit := matches[2]

	// Convert the delay to seconds and format it consistently.
	var delay time.Duration
	switch unit {
	case "s":
		delay, _ = time.ParseDuration(amount + "s")
	case "m":
		delay, _ = time.ParseDuration(amount + "m")
	case "h":
		delay, _ = time.ParseDuration(amount + "h")
	default:
		return "", ErrInvalidRetryBackoffUnit
	}

	return delay.String(), nil
}

// ErrInvalidRetryBackoff is returned when the input string is not a valid retry/backoff pattern.
var ErrInvalidRetryBackoff = errors.New("invalid retry/backoff pattern")

// ErrInvalidRetryBackoffUnit is returned when the retry/backoff unit is not recognized.
var ErrInvalidRetryBackoffUnit = errors.New("invalid retry/backoff unit")
```
