// crawler/error_helpers.go

package crawler

import "fmt"

type CrawlerErrorType string

const (
	ErrorTypeRetryLimitExceeded   CrawlerErrorType = "retry_limit_exceeded"
	ErrorTypeDeduplicationConflict CrawlerErrorType = "deduplication_conflict"
	ErrorTypeUnexpectedResponse    CrawlerErrorType = "unexpected_response"
)

type CrawlerError struct {
	ErrType CrawlerErrorType
	Err     error
}

func (ce *CrawlerError) Error() string {
	return fmt.Sprintf("crawler error: %s - %v", ce.ErrType, ce.Err)
}

func NewCrawlerError(et CrawlerErrorType, err error) *CrawlerError {
	return &CrawlerError{
		ErrType: et,
		Err:     err,
	}
}
