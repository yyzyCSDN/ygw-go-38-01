// Package store owns the cached entries, their freshness windows and the
// capacity budget. Put computes the expiry from the origin-provided max-age.
package store

import (
	"sync"
	"time"

	"edgecache/internal/model"
)

// Store keeps cached entries in memory.
type Store struct {
	mu       sync.Mutex
	entries  map[string]*model.CacheEntry
	maxBytes int64
	used     int64
}

// New creates a store with the given byte budget.
func New(maxBytes int64) *Store {
	return &Store{entries: make(map[string]*model.CacheEntry), maxBytes: maxBytes}
}

// Get returns the entry for a canonical key.
func (s *Store) Get(key string) (*model.CacheEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[key]
	return entry, ok
}

// Put stores an entry, computing its expiry from the max-age duration.
func (s *Store) Put(key string, entry *model.CacheEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeLocked(key)
	size := SizeOf(key, entry.Body)
	if !Fits(s.used, size, s.maxBytes) {
		return
	}
	entry.ExpiresAt = ExpireAfter(entry.MaxAge)
	entry.State = model.EntryFresh
	s.entries[key] = entry
	s.used += int64(size)
}

// Delete removes an entry.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeLocked(key)
}

// Count returns the number of cached entries.
func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.entries)
}

// Used returns the current byte usage.
func (s *Store) Used() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.used
}

// Budget returns the configured byte budget.
func (s *Store) Budget() int64 {
	return s.maxBytes
}

// Refresh updates the expiry of an existing entry.
func (s *Store) Refresh(key string, maxAge time.Duration, etag string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[key]
	if !ok {
		return
	}
	entry.MaxAge = maxAge
	entry.ExpiresAt = time.Now().Add(maxAge)
	if etag != "" {
		entry.ETag = etag
	}
	entry.State = model.EntryFresh
}

func (s *Store) removeLocked(key string) {
	entry, ok := s.entries[key]
	if !ok {
		return
	}
	s.used -= int64(entry.Size())
	if s.used < 0 {
		s.used = 0
	}
	delete(s.entries, key)
}

// Reset clears all entries and usage accounting.
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = make(map[string]*model.CacheEntry)
	s.used = 0
}
