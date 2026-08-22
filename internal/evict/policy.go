package evict

import "time"

// Policy controls eviction behavior.
type Policy struct {
	MaxAge time.Duration
}

// DefaultPolicy evicts entries older than the freshness horizon.
func DefaultPolicy() Policy {
	return Policy{MaxAge: 24 * time.Hour}
}

// Expired reports whether an entry is older than the horizon.
func (p Policy) Expired(storedAt time.Time, now time.Time) bool {
	return now.Sub(storedAt) > p.MaxAge
}

// Horizon returns the maximum stored age.
func (p Policy) Horizon() time.Duration {
	return p.MaxAge
}
