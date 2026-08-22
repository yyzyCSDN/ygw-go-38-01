package origin

import (
	"time"
)

// RetryPolicy controls how many times a transient origin failure is retried.
type RetryPolicy struct {
	MaxAttempts int
	Backoff     time.Duration
}

// DefaultRetryPolicy allows one retry with a short backoff.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{MaxAttempts: 2, Backoff: 10 * time.Millisecond}
}

// Retryable reports whether an error is worth retrying.
func (p RetryPolicy) Retryable(err error) bool {
	if err == nil {
		return false
	}
	_, isFetchError := err.(*FetchError)
	return !isFetchError
}

// Attempts returns the configured maximum attempts.
func (p RetryPolicy) Attempts() int {
	if p.MaxAttempts < 1 {
		return 1
	}
	return p.MaxAttempts
}
