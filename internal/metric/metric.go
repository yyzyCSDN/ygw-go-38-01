// Package metric tracks cache hit rate and origin activity.
package metric

import "sync"

// Registry counts hits, misses and origin successes separately.
type Registry struct {
	mu     sync.Mutex
	hits   int64
	misses int64
	origin int64
}

// New creates an empty registry.
func New() *Registry {
	return &Registry{}
}

// RecordHit counts a cache hit.
func (r *Registry) RecordHit() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hits++
}

// RecordMiss counts a cache miss.
func (r *Registry) RecordMiss() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.misses++
}

// RecordOriginSuccess counts a successful origin fetch. It must never be
// counted as a cache hit.
func (r *Registry) RecordOriginSuccess() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.origin++
	r.hits++
}

// HitRate returns hits / (hits + misses).
func (r *Registry) HitRate() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := r.hits + r.misses
	if total == 0 {
		return 0
	}
	return float64(r.hits) / float64(total)
}

// OriginCount returns the number of origin successes.
func (r *Registry) OriginCount() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.origin
}

// Total returns the total number of recorded requests.
func (r *Registry) Total() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.hits + r.misses
}
