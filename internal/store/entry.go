package store

import (
	"time"

	"edgecache/internal/model"
)

// NewEntry builds a fresh cache entry from an origin result.
func NewEntry(key string, body []byte, status int, maxAge time.Duration, etag string) *model.CacheEntry {
	return &model.CacheEntry{
		Key:      key,
		State:    model.EntryFresh,
		Body:     append([]byte(nil), body...),
		Status:   status,
		MaxAge:   maxAge,
		StoredAt: time.Now(),
		ETag:     etag,
	}
}

// ExpireAfter returns the absolute expiry for a max-age duration.
func ExpireAfter(maxAge time.Duration) time.Time {
	return time.Now().Add(maxAge)
}

// IsExpired reports whether an entry is past its freshness window.
func IsExpired(entry *model.CacheEntry, now time.Time) bool {
	return entry == nil || now.After(entry.ExpiresAt)
}
