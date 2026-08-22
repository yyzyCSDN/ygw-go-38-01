package lookup

import (
	"time"

	"edgecache/internal/model"
)

// EstimatedTTL returns how long an entry remains fresh.
func EstimatedTTL(entry *model.CacheEntry, now time.Time) time.Duration {
	if entry == nil {
		return 0
	}
	remaining := entry.ExpiresAt.Sub(now)
	if remaining < 0 {
		return 0
	}
	return remaining
}

// Age returns how long the entry has been stored.
func Age(entry *model.CacheEntry, now time.Time) time.Duration {
	if entry == nil {
		return 0
	}
	return now.Sub(entry.StoredAt)
}
