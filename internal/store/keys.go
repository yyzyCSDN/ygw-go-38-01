package store

import "edgecache/internal/model"

// Keys returns a snapshot of the stored keys.
func (s *Store) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := make([]string, 0, len(s.entries))
	for k := range s.entries {
		keys = append(keys, k)
	}
	return keys
}

// Entry returns a copy of one entry for inspection.
func (s *Store) Entry(key string) *model.CacheEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[key]
	if !ok {
		return nil
	}
	cp := *entry
	cp.Body = append([]byte(nil), entry.Body...)
	return &cp
}
