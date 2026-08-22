package revalidate

import "time"

// Policy decides when a stale entry should be refreshed synchronously.
type Policy struct {
	MaxStale time.Duration
}

// DefaultPolicy allows stale entries to be served while being refreshed.
func DefaultPolicy() Policy {
	return Policy{MaxStale: 30 * time.Second}
}

// ShouldRefresh reports whether a synchronous refresh is required.
func (p Policy) ShouldRefresh(staleFor time.Duration) bool {
	return staleFor <= p.MaxStale
}

// AllowedStale returns how long an entry may stay stale.
func (p Policy) AllowedStale() time.Duration {
	return p.MaxStale
}
