package crawler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDedupPipelineParser_ParseDedupPipeline(t *testing.T) {
	parser := &DedupPipelineParser{}

	testCases := []struct {
		name     string
		input    []byte
		expected error
	}{
		{
			name:     "parsing not implemented",
			input:    []byte("test data"),
			expected: errors.New("parsing deduplication pipeline data is not implemented yet"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parser.ParseDedupPipeline(tc.input)
			assert.Equal(t, tc.expected, err)
		})
	}
}
