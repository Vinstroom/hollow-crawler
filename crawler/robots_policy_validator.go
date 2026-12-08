package crawler

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// RobotPolicyValidator validates user agent against robot policies.
type RobotPolicyValidator struct {
	robotPolicies map[string]*RobotPolicy
}

// NewRobotPolicyValidator returns a new RobotPolicyValidator instance.
func NewRobotPolicyValidator(robotPolicies map[string]*RobotPolicy) *RobotPolicyValidator {
	return &RobotPolicyValidator{robotPolicies: robotPolicies}
}

// Validate checks if the given user agent is allowed to access the given url based on robot policies.
// It returns nil if the user agent is allowed, otherwise an error.
func (v *RobotPolicyValidator) Validate(urlStr string, userAgent string) error {
	url, err := url.Parse(urlStr)
	if err != nil {
		return err
	}
	host := url.Host

	robotPolicy, exists := v.robotPolicies[host]
	if !exists {
		return errors.New("no robot policy found for the given URL")
	}

	uaMatches, err := robotPolicy.agentDisallowRegexp.FindStringIndex(userAgent)
	if err != nil {
		return err
	}

	if uaMatches != nil {
		return errors.New("user agent is disallowed by the robot policy")
	}

	uaMatches, err = robotPolicy.agentAllowRegexp.FindStringIndex(userAgent)
	if err != nil {
		return err
	}

	if uaMatches == nil {
		return errors.New("user agent is not allowed by the robot policy")
	}

	return nil
}
