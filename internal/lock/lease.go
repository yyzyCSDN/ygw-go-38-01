package lock

import "time"

// Lease describes one held lock.
type Lease struct {
	Key       string
	HeldAt    time.Time
	ExpiresAt time.Time
}

// Expired reports whether the lease is past its expiry.
func (l *Lease) Expired(now time.Time) bool {
	return l != nil && now.After(l.ExpiresAt)
}

// Remaining returns the time left on the lease.
func (l *Lease) Remaining(now time.Time) time.Duration {
	if l == nil {
		return 0
	}
	return l.ExpiresAt.Sub(now)
}
