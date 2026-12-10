package crawler

import (
	"fmt"
	"time"
)

// CrawlErrorType is an enum for the types of CrawlErrors.
type CrawlErrorType int

const (
	// NoError indicates no specific error.
	NoError CrawlErrorType = iota
	// RateLimitError indicates a rate limit hit.
	RateLimitError
	// TimeoutError indicates a timeout condition.
	TimeoutError
	// RobotsExcludedError indicates exclusion by robots.txt rules.
	RobotsExcludedError
	// UnknownError indicates an unknown error.
	UnknownError
)

// String returns a string representation of the CrawlErrorType.
func (e CrawlErrorType) String() string {
	switch e {
	case NoError:
		return "no error"
	case RateLimitError:
		return "rate limit error"
	case TimeoutError:
		return "timeout error"
	case RobotsExcludedError:
		return "robots.txt exclusion error"
	case UnknownError:
		return "unknown error"
	default:
		return "unknown error type"
	}
}

// CrawlError holds the hierarchy of errors produced by the crawler pipeline.
type CrawlError struct {
	Type        CrawlErrorType
	Message     string
	Retryable   bool
	Inner       error
	RetryAfter  time.Duration
}

// Error returns a string representation of the CrawlError.
func (e *CrawlError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Type, e.Message)
}

// NewCrawlError creates a basic CrawlError.
func NewCrawlError(t CrawlErrorType, msg string) *CrawlError {
	return &CrawlError{Type: t, Message: msg, Retryable: false, Inner: nil}
}

// NewRetryableError creates a CrawlError that should trigger a retry.
func NewRetryableError(t CrawlErrorType, msg string) *CrawlError {
	return &CrawlError{Type: t, Message: msg, Retryable: true, Inner: nil}
}

// NewWrappedError wraps an existing error into a CrawlError.
func NewWrappedError(t CrawlErrorType, msg string, inner error) *CrawlError {
	return &CrawlError{Type: t, Message: msg, Retryable: false, Inner: inner}
}

// IsRetryable returns true if the error indicates a retry is possible.
func IsRetryable(err *CrawlError) bool {
	return err.Retryable
}

// RateLimitError is a convenience constructor for 429-like errors.
func RateLimitError(wait time.Duration) *CrawlError {
	return &CrawlError{
		Type:       RateLimitError,
		Message:    fmt.Sprintf("rate limited, retry after %v", wait),
		Retryable:   true,
		Inner:      nil,
		RetryAfter: wait,
	}
}

// TimeoutError is a convenience constructor for timeout conditions.
func TimeoutError(url string, dur time.Duration) *CrawlError {
	return &CrawlError{
		Type:       TimeoutError,
		Message:    fmt.Sprintf("timeout fetching %s after %v", url, dur),
		Retryable:   true,
		Inner:      nil,
	}
}

// RobotsExcludedError is a convenience constructor for robots.txt denial.
func RobotsExcludedError(url string) *CrawlError {
	return &CrawlError{
		Type:       RobotsExcludedError,
		Message:    fmt.Sprintf("robots.txt excludes %s", url),
		Retryable:   false,
		Inner:      nil,
	}
}

// RetryAfter returns the duration until the next retry is allowed for RateLimitError.
func (e *CrawlError) RetryAfter() time.Duration {
	if e.Type == RateLimitError {
		return e.RetryAfter
	}
	return 0
}

// ErrorStats holds statistics about errors.
type ErrorStats struct {
	Total   map[CrawlErrorType]int
	Details map[CrawlErrorType]map[string]int
}

// IncrementErrorStats increments the statistics for the given error.
func IncrementErrorStats(err *CrawlError) {
	if err.Type != NoError {
		if _, ok := errorStats[err.Type]; !ok {
			errorStats[err.Type] = make(map[string]int)
		}
		errorStats[err.Type]++
		if err.Message != "" {
			errorStats[err.Type][err.Message]++
		}
	}
}

// TotalCount returns the total number of errors encountered so far.
func TotalCount(errType CrawlErrorType) int {
	if _, ok := errorStats[errType]; ok {
		return errorStats[errType]
	}
	return 0
}

// ErrorDetails returns the count of specific error messages for the given type.
func ErrorDetails(errType CrawlErrorType) map[string]int {
	if errType == NoError {
		return nil
	}
	return errorStats[errType]
}

var errorStats = make(map[CrawlErrorType]map[string]int)
