package crawler

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateHTML(t *testing.T) {
	t.Run("well-formed HTML", func(t *testing.T) {
		htmlContent := "<html><head></head><body></body></html>"
		err := ValidateHTML(context.Background(), "https://example.com", htmlContent)
		assert.NoError(t, err)
	})

	t.Run("not well-formed HTML", func(t *testing.T) {
		htmlContent := "invalid html content"
		err := ValidateHTML(context.Background(), "https://example.com", htmlContent)
	 assert.ErrorAs(t, err, &HTMLValidationError{})
	})

	t.Run("non-200 status code", func(t *testing.T) {
		resp := &http.Response{
			StatusCode: 500,
			Request:    &http.Request{URL: &url.URL{Host: "example.com"}},
		}
		err := ValidateResponseHTML(context.Background(), resp)
		assert.ErrorAs(t, err, &HTMLValidationError{})
	})

	t.Run("failed to read response body", func(t *testing.T) {
		resp := &http.Response{
			StatusCode: http.StatusOK,
			Body:       &badReader{},
			Request:    &http.Request{URL: &url.URL{Host: "example.com"}},
		}
		err := ValidateResponseHTML(context.Background(), resp)
		assert.ErrorAs(t, err, &HTMLValidationError{})
	})
}

type badReader struct{}

func (badReader) Read(p []byte) (n int, err error) {
	return 0, assert.AnError
}
