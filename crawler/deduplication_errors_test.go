package crawler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDeduplicationError_Error(t *testing.T) {
	testCases := []struct {
		name   string
		e      *DeduplicationError
		want   string
	}{
		{
			name: "ErrDeduplicationDocNil",
			e:    ErrDeduplicationDocNil,
			want: "failed to handle deduplication scenario: document is nil",
		},
		{
			name: "ErrDeduplicationHashError",
			e: &DeduplicationError{
				err:  ErrDeduplicationHashError,
				doc: &Document{URL: "https://example.com"},
			},
			want: "failed to process https://example.com: failed to hash document content",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.e.Error())
		})
	}
}

func TestDeduplicationErrors_Doc(t *testing.T) {
	testCases := []struct {
		name string
		e    *DeduplicationError
		want *Document
	}{
		{
			name: "ErrDeduplicationDocNil",
			e:    ErrDeduplicationDocNil,
			want: nil,
		},
		{
			name: "ErrDeduplicationHashError",
			e: &DeduplicationError{
				err:  ErrDeduplicationHashError,
				doc: &Document{URL: "https://example.com"},
			},
			want: &Document{URL: "https://example.com"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.e.Doc())
		})
	}
}
