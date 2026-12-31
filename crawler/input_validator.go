package crawler

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// ErrInvalidURL is returned when the input URL is invalid.
var ErrInvalidURL = errors.New("invalid URL")

// inputValidationState represents the state of the input validation process.
type inputValidationState int

const (
	waitingForURL inputValidationState = iota
	validatingURL
	waitingForUserAgent
	validatingUserAgent
	waitingForProxyURL
	validatingProxyURL
	done
)

type inputValidator struct {
	state           inputValidationState
	url, userAgent, proxyURL string
	err              error
	userAgentPool    []string // New field for user-agent pool
	userAgentIndex   int      // New field for user-agent pool index
}

// ValidateInput uses a state machine to validate the given URL, user agent, and proxy URL.
func ValidateInput(u, proxyURL string, userAgentPool []string) error {
	validating := &inputValidator{url: u, proxyURL: proxyURL, userAgentPool: userAgentPool, state: waitingForURL}
	for validating.state != done {
		switch validating.state {
		case waitingForURL:
			if validating.url == "" {
				validating.err = errors.New("empty URL")
			} else {
				validating.state = validatingURL
			}
		case validatingURL:
			_, validating.err = validateURL(validating.url)
			if validating.err == nil {
				validating.state = waitingForUserAgent
			}
		case waitingForUserAgent:
			if len(validating.userAgentPool) == 0 {
				validating.err = errors.New("empty user agent pool")
			} else {
				if validating.userAgentIndex >= len(validating.userAgentPool) {
					validating.userAgentIndex = 0 // Reset index if out of bounds
				}
				validating.userAgent = validating.userAgentPool[validating.userAgentIndex]
				validating.userAgentIndex++ // Increment index for next iteration
				validating.state = validatingUserAgent
			}
		case validatingUserAgent:
			validating.err = validateUserAgent(validating.userAgent)
			if validating.err == nil {
				validating.state = waitingForProxyURL
			}
		case waitingForProxyURL:
			if validating.proxyURL == "" || validating.proxyURL == proxyURL {
				validating.state = done
			} else {
				validating.state = validatingProxyURL
			}
		case validatingProxyURL:
			_, validating.err = validateProxyURL(validating.proxyURL)
			if validating.err == nil {
				validating.state = done
			}
		}
	}
	return validating.err
}

func validateURL(u string) (*url.URL, error) {
	parsedURL, err := url.ParseRequestURI(u)
	if err != nil {
		return nil, ErrInvalidURL
	}
	if parsedURL.Scheme == "" {
		return nil, ErrInvalidURL
	}
	return parsedURL, nil
}

func validateUserAgent(userAgent string) error {
	patterns := []struct {
		re  *regexp.Regexp
		err error
	}{
		{regexp.MustCompile(`^\S+\s* problém$`), errors.New("user agent contains non-ASCII characters")},
		{regexp.MustCompile(`^\.+$`), errors.New("user agent contains only dots")},
		{regexp.MustCompile(`\s`), errors.New("user agent contains whitespace")},
	}
	for _, p := range patterns {
		if p.re.MatchString(userAgent) {
			return p.err
		}
	}
	return nil
}

func validateProxyURL(proxyURL string) (*url.URL, error) {
	parsedURL, err := url.ParseRequestURI(proxyURL)
	if err != nil {
		return nil, errors.New("invalid proxy URL")
	}
	if parsedURL.Scheme == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return nil, errors.New("proxy URL does not start with 'http://' or 'https://'")
	}
	return parsedURL, nil
}
