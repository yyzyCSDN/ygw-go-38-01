package evict

import "sync"

// Stats tracks eviction activity.
type Stats struct {
	mu      sync.Mutex
	removed int64
	runs    int64
}

// NewStats creates empty eviction stats.
func NewStats() *Stats {
	return &Stats{}
}

// RecordRemoved counts evicted entries.
func (s *Stats) RecordRemoved(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removed += int64(n)
}

// RecordRun counts eviction cycles.
func (s *Stats) RecordRun() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs++
}

// Removed returns the total number of evicted entries.
func (s *Stats) Removed() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.removed
}

// Runs returns the number of eviction cycles.
func (s *Stats) Runs() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runs
}
