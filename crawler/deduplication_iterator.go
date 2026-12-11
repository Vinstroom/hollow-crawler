package crawler

import (
	"context"
	"hash/fnv"
	"time"

	"golang.org/x/time/rate"
)

type DeduplicationIterator struct {
	dedupCache *DedupCache
	ch         chan *ExtractedContent
	ctx        context.Context
	rateTicker *time.Ticker
	backoff    time.Duration
	closed     bool
}

// NewDeduplicationIterator creates a new DeduplicationIterator instance with a rate limiter and backoff duration.
func NewDeduplicationIterator(dedupCache *DedupCache, ctx context.Context, rateLimit, backoff time.Duration) *DeduplicationIterator {
	return &DeduplicationIterator{
		dedupCache: dedupCache,
		ch:         make(chan *ExtractedContent),
		ctx:        ctx,
		rateTicker: time.NewTicker(rateLimit),
		backoff:    backoff,
	}
}

// Next returns the next extracted content if available, nil if exhausted or rate limited.
func (di *DeduplicationIterator) Next() *ExtractedContent {
	if di.isDone() {
		return nil
	}

	<-di.rateTicker.C // Wait for the next tick
	time.Sleep(di.backoff) // Apply backoff if needed

	select {
	case di.ch <- struct{}{}:
		select {
		case res := <-di.ch:
			return res
		case <-di.ctx.Done():
			return nil
		}
	default:
		<-di.ctx.Done()
		return nil
	}
}

// Close stops the iterator, cleans up resources, and stops the rate ticker.
func (di *DeduplicationIterator) Close() {
	di.rateTicker.Stop()
	close(di.ch)
}

// ExtractContent takes an extracted content, adds it to the deduplication cache, and limits the rate of addition using rateTicker.
func (di *DeduplicationIterator) ExtractContent(content *ExtractedContent) {
	hash := fnv.New32()
	hash.Write([]byte(content.URL))
	cacheKey := hash.Sum32()

	<-di.rateTicker.C // Wait for the next tick
	time.Sleep(di.backoff) // Apply backoff if needed

	di.dedupCache.Set(cacheKey, content)
	di.ch <- content
}

// isDone checks if the context is done or the channel is closed.
func (di *DeduplicationIterator) isDone() bool {
	select {
	case <-di.ctx.Done():
		return true
	default:
		return false
	}
}
