package crawler

import (
	"context"
	"time"
)

// RetryBackoffWrapper wraps the retry/backoff logic to handle deduplication and export pipeline errors.
// It uses the provided dedup interface for deduplication and the pipeline event emitter for exporting errors.
type RetryBackoffWrapper struct {
	dedup    Deduplicator
	eventEmitter *EventEmitter
}

// NewRetryBackoffWrapper returns a new instance of RetryBackoffWrapper.
func NewRetryBackoffWrapper(d Deduplicator, ee *EventEmitter) *RetryBackoffWrapper {
	return &RetryBackoffWrapper{dedup: d, eventEmitter: ee}
}

// wait handles the retry/backoff logic and emits pipeline events.
// It now takes a context for better control of the retry/backoff process.
// It returns a boolean indicating whether the context was canceled during the process.
func (r *RetryBackoffWrapper) wait(ctx context.Context, err error, maxRetry int, initialBackoff time.Duration, backoffFactor float64) (bool, error) {
	// Deduplicate the error
	if err := r.dedupe(err); err != nil {
		r.eventEmitter.emitPipelineEvent(PipelineEvent{Type: "deduplicate_error", Error: err})
	}

	backoff := initialBackoff
	for i := 0; i < maxRetry; i++ {
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		default:
			if err == nil {
				return false, nil
			}

			time.Sleep(backoff)
			backoff = time.Duration(float64(backoff) * backoffFactor)
			err = nil // Reset err for the next retry
		}
	}

	return false, err // If maxRetry is reached, return the last error
}
