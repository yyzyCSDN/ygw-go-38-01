package metric

import "sync"

// Sample is one per-minute counter bucket.
type Sample struct {
	Hits   int64
	Misses int64
	Origin int64
}

// Timeseries keeps per-minute samples.
type Timeseries struct {
	mu      sync.Mutex
	buckets map[string]*Sample
}

// NewTimeseries creates an empty timeseries.
func NewTimeseries() *Timeseries {
	return &Timeseries{buckets: make(map[string]*Sample)}
}

// Add records counters for a minute key.
func (t *Timeseries) Add(minute string, hits, misses, origin int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.buckets[minute]
	if s == nil {
		s = &Sample{}
		t.buckets[minute] = s
	}
	s.Hits += hits
	s.Misses += misses
	s.Origin += origin
}

// Minute returns a snapshot for one minute.
func (t *Timeseries) Minute(minute string) Sample {
	t.mu.Lock()
	defer t.mu.Unlock()
	if s, ok := t.buckets[minute]; ok {
		return *s
	}
	return Sample{}
}

// Minutes returns the number of tracked minutes.
func (t *Timeseries) Minutes() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.buckets)
}
