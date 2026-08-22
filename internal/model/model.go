// Package model defines the core cache entry, key and fetch types shared by
// the edge cache pipeline.
package model

import "time"

// EntryState describes the lifecycle of a cached object.
type EntryState int

const (
	// EntryEmpty means no object is cached for the key.
	EntryEmpty EntryState = iota
	// EntryLoading means an origin fetch is in flight for the key.
	EntryLoading
	// EntryFresh means the object is within its freshness window.
	EntryFresh
	// EntryStale means the object is past freshness but still usable.
	EntryStale
	// EntryEvicted means the object was removed by capacity eviction.
	EntryEvicted
)

func (s EntryState) String() string {
	switch s {
	case EntryEmpty:
		return "empty"
	case EntryLoading:
		return "loading"
	case EntryFresh:
		return "fresh"
	case EntryStale:
		return "stale"
	case EntryEvicted:
		return "evicted"
	default:
		return "unknown"
	}
}

// CacheEntry is one cached object.
type CacheEntry struct {
	Key       string
	State     EntryState
	Body      []byte
	Status    int
	MaxAge    time.Duration
	StoredAt  time.Time
	ExpiresAt time.Time
	ETag      string
	Version   int64
}

// Size returns the approximate memory footprint of the entry.
func (e *CacheEntry) Size() int {
	return len(e.Key) + len(e.Body) + 128
}

// Fresh reports whether the entry is within its freshness window.
func (e *CacheEntry) Fresh(now time.Time) bool {
	return e.State == EntryFresh && now.Before(e.ExpiresAt)
}

// Stale reports whether the entry is past freshness but still present.
func (e *CacheEntry) Stale(now time.Time) bool {
	return e.State != EntryEmpty && !e.Fresh(now)
}

// CacheKey is the normalized identity of a request.
type CacheKey struct {
	Raw         string
	Canonical   string
	Fingerprint uint64
}

// FetchResult is the outcome of an origin fetch.
type FetchResult struct {
	Status   int
	Body     []byte
	MaxAge   time.Duration
	ETag     string
	Vary     string
	CacheControl string
	NotModified bool
}

// IsError reports whether the origin response is a server error that must
// never be cached.
func (r *FetchResult) IsError() bool {
	return r.Status >= 500
}
