package crawler

import (
	"net/url"
	"strings"
)

// InputValidator validates input URLs.
type InputValidator struct{}

// Validate checks if a URL is valid and well-formed.
func (iv *InputValidator) Validate(u string) error {
	_, err := url.ParseRequestURI(u)
	if err != nil {
		return &InvalidURLError/u
	}
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return nil
	}
	return &MissingProtocolError{u}
}

// InvalidURLError is returned when the URL is not well-formed.
type InvalidURLError struct {
	URL string
}

func (e *InvalidURLError) Error() string {
	return "invalid URL: " + e.URL
}

// MissingProtocolError is returned when the URL is missing a protocol.
type MissingProtocolError struct {
	URL string
}

func (e *MissingProtocolError) Error() string {
	return "missing protocol in URL: " + e.URL
}
