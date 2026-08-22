package metric

import "fmt"

// Report renders the registry as text.
func (r *Registry) Report() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fmt.Sprintf("hits=%d misses=%d origin=%d hit_rate=%.2f",
		r.hits, r.misses, r.origin, r.hitRateLocked())
}

func (r *Registry) hitRateLocked() float64 {
	total := r.hits + r.misses
	if total == 0 {
		return 0
	}
	return float64(r.hits) / float64(total)
}
