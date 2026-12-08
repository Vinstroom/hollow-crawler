package crawler

import "sync/atomic"

// DedupExportStats tracks deduplication and export pipeline metrics
// using atomic counters for concurrent safety with minimal overhead.
type DedupExportStats struct {
	// Input counters
	itemsSeen    atomic.Uint64
	itemsDeduped atomic.Uint64

	// Export counters
	itemsExported    atomic.Uint64
	exportErrors     atomic.Uint64
	exportBytesTotal atomic.Uint64

	// Pipeline state
	batchesSubmitted atomic.Uint64
	batchesCompleted atomic.Uint64
}

// NewDedupExportStats creates a new DedupExportStats instance.
func NewDedupExportStats() *DedupExportStats {
	return &DedupExportStats{}
}

// RecordSeen increments the total items seen counter.
func (s *DedupExportStats) RecordSeen() {
	s.itemsSeen.Add(1)
}

// RecordDeduped increments the deduplicated items counter.
func (s *DedupExportStats) RecordDeduped() {
	s.itemsDeduped.Add(1)
}

// RecordExported increments the exported items counter and adds bytes.
func (s *DedupExportStats) RecordExported(bytes int) {
	s.itemsExported.Add(1)
	if bytes > 0 {
		s.exportBytesTotal.Add(uint64(bytes))
	}
}

// RecordExportError increments the export error counter.
func (s *DedupExportStats) RecordExportError() {
	s.exportErrors.Add(1)
}

// RecordBatchSubmitted increments the submitted batch counter.
func (s *DedupExportStats) RecordBatchSubmitted() {
	s.batchesSubmitted.Add(1)
}

// RecordBatchCompleted increments the completed batch counter.
func (s *DedupExportStats) RecordBatchCompleted() {
	s.batchesCompleted.Add(1)
}

// ItemsSeen returns the total number of items seen.
func (s *DedupExportStats) ItemsSeen() uint64 {
	return s.itemsSeen.Load()
}

// ItemsDeduped returns the number of items deduplicated.
func (s *DedupExportStats) ItemsDeduped() uint64 {
	return s.itemsDeduped.Load()
}

// ItemsExported returns the number of items exported.
func (s *DedupExportStats) ItemsExported() uint64 {
	return s.itemsExported.Load()
}

// ExportErrors returns the number of export errors.
func (s *DedupExportStats) ExportErrors() uint64 {
	return s.exportErrors.Load()
}

// ExportBytesTotal returns the total bytes exported.
func (s *DedupExportStats) ExportBytesTotal() uint64 {
	return s.exportBytesTotal.Load()
}

// BatchesSubmitted returns the number of batches submitted.
func (s *DedupExportStats) BatchesSubmitted() uint64 {
	return s.batchesSubmitted.Load()
}

// BatchesCompleted returns the number of batches completed.
func (s *DedupExportStats) BatchesCompleted() uint64 {
	return s.batchesCompleted.Load()
}

// DedupRate returns the deduplication rate as a float64 between 0 and 1.
// Returns 0 if no items have been seen.
func (s *DedupExportStats) DedupRate() float64 {
	seen := s.itemsSeen.Load()
	if seen == 0 {
		return 0
	}
	return float64(s.itemsDeduped.Load()) / float64(seen)
}

// ExportSuccessRate returns the export success rate as a float64 between 0 and 1.
// Returns 0 if no items have been exported or attempted.
func (s *DedupExportStats) ExportSuccessRate() float64 {
	exported := s.itemsExported.Load()
	if exported == 0 {
		return 0
	}
	errors := s.exportErrors.Load()
	total := exported + errors
	if total == 0 {
		return 0
	}
	return float64(exported) / float64(total)
}

// Reset clears all counters to zero.
func (s *DedupExportStats) Reset() {
	s.itemsSeen.Store(0)
	s.itemsDeduped.Store(0)
	s.itemsExported.Store(0)
	s.exportErrors.Store(0)
	s.exportBytesTotal.Store(0)
	s.batchesSubmitted.Store(0)
	s.batchesCompleted.Store(0)
}

// Snapshot returns an immutable copy of the current stats.
func (s *DedupExportStats) Snapshot() DedupExportStatsSnapshot {
	return DedupExportStatsSnapshot{
		ItemsSeen:          s.itemsSeen.Load(),
		ItemsDeduped:       s.itemsDeduped.Load(),
		ItemsExported:      s.itemsExported.Load(),
		ExportErrors:       s.exportErrors.Load(),
		ExportBytesTotal:   s.exportBytesTotal.Load(),
		BatchesSubmitted:   s.batchesSubmitted.Load(),
		BatchesCompleted:   s.batchesCompleted.Load(),
		DedupRate:          s.DedupRate(),
		ExportSuccessRate:  s.ExportSuccessRate(),
	}
}

// DedupExportStatsSnapshot is an immutable snapshot of DedupExportStats.
type DedupExportStatsSnapshot struct {
	ItemsSeen          uint64
	ItemsDeduped       uint64
	ItemsExported      uint64
	ExportErrors       uint64
	ExportBytesTotal   uint64
	BatchesSubmitted   uint64
	BatchesCompleted   uint64
	DedupRate          float64
	ExportSuccessRate  float64
}
