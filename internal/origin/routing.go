package origin

import "sync"

// Router picks an upstream transport for each fetch.
type Router struct {
	mu       sync.Mutex
	upstream []Transport
	next     int
}

// NewRouter creates a router with one primary upstream.
func NewRouter(primary Transport) *Router {
	return &Router{upstream: []Transport{primary}}
}

// Add registers an additional upstream.
func (r *Router) Add(t Transport) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.upstream = append(r.upstream, t)
}

// Next returns the next upstream in round-robin order.
func (r *Router) Next() Transport {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.upstream) == 0 {
		return nil
	}
	t := r.upstream[r.next%len(r.upstream)]
	r.next++
	return t
}

// Count returns the number of registered upstreams.
func (r *Router) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.upstream)
}

// Reset restores the router to a single primary upstream.
func (r *Router) Reset(primary Transport) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.upstream = []Transport{primary}
	r.next = 0
}
