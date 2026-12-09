package crawler

import (
	"fmt"
	"net/http"
	"time"
)

// retryRobotPolicy returns a retry policy for robots.txt rules.
func retryRobotPolicy(policy *RobotsPolicy, client *http.Client) retryBackoff {
	return func(attempt int) (time.Duration, error) {
		if attempt > maxRetryAttempts {
			return 0, fmt.Errorf("maximum retry attempts reached for robots.txt")
		}

		rate, err := policy.CrawlDelay()
		if err != nil {
			return 0, err
		}

		time.Sleep(time.Duration(rate) * time.Second)
		return time.Duration(attempt) * time.Second * 60, nil
	}
}
