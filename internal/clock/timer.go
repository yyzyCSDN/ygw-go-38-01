package clock

import "time"

// Timer is a deadline helper built on the injectable clock.
type Timer struct {
	Deadline time.Time
}

// NewTimer creates a timer expiring after d.
func NewTimer(d time.Duration) Timer {
	return Timer{Deadline: Now().Add(d)}
}

// Expired reports whether the timer has passed.
func (t Timer) Expired() bool {
	return Now().After(t.Deadline)
}

// Remaining returns the time until expiry.
func (t Timer) Remaining() time.Duration {
	return t.Deadline.Sub(Now())
}
