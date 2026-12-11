package crawler

import (
	"fmt"
	"regexp"
	"strings"
)

// RobotsPolicyValidator validates a given RobotsPolicy.
type RobotsPolicyValidator struct{}

// Validate ensures that the given RobotsPolicy contains valid rules.
func (v *RobotsPolicyValidator) Validate(policy *RobotsPolicy) error {
	if policy == nil {
		return fmt.Errorf("null RobotsPolicy not allowed")
	}

	if len(policy.Rules) == 0 {
		return fmt.Errorf("at least one rule is required in RobotsPolicy")
	}

	for _, rule := range policy.Rules {
		if rule.UserAgent == "" {
			return fmt.Errorf("user agent cannot be empty in RobotsPolicy")
		}

		// Nothing to validate for UserAgent, as it's just a string.

		if rule.DisallowsScraping {
			// Validate that disallow rule is valid.
			if rule.DisallowRegexPattern == "" {
				return fmt.Errorf("disallow regex pattern cannot be empty if scraping is disallowed")
			}

			_, err := regexp.Compile(rule.DisallowRegexPattern)
			if err != nil {
				return fmt.Errorf("invalid disallow regex pattern: %w", err)
			}
		} else {
			// Validate that there's no disallow rule if scraping is allowed.
			if rule.DisallowRegexPattern != "" {
				return fmt.Errorf("disallow regex pattern present when scraping is allowed")
			}
		}
	}

	return nil
}
