package store

import "sort"

// LRUCandidates returns up to limit keys ordered by stored time, oldest
// first. The evictor uses this to reclaim capacity deterministically.
func (s *Store) LRUCandidates(limit int) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	type item struct {
		key string
		at  int64
	}
	items := make([]item, 0, len(s.entries))
	for key, entry := range s.entries {
		items = append(items, item{key: key, at: entry.StoredAt.UnixNano()})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].at < items[j].at })
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	keys := make([]string, 0, len(items))
	for _, it := range items {
		keys = append(keys, it.key)
	}
	return keys
}

// Oldest returns the stored timestamp of the oldest entry.
func (s *Store) Oldest() (string, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var oldestKey string
	var oldestAt int64
	for key, entry := range s.entries {
		if oldestKey == "" || entry.StoredAt.UnixNano() < oldestAt {
			oldestKey = key
			oldestAt = entry.StoredAt.UnixNano()
		}
	}
	return oldestKey, oldestAt
}
