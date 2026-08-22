package lookup

import "edgecache/internal/model"

// Decision is the outcome of a cache check.
type Decision struct {
	Key   string
	State model.EntryState
	Entry *model.CacheEntry
}

// Cacheable reports whether the decision allows serving from cache.
func (d Decision) Cacheable() bool {
	return d.State == model.EntryFresh || d.State == model.EntryStale
}

// Miss reports whether the decision requires an origin fetch.
func (d Decision) Miss() bool {
	return d.State == model.EntryEmpty
}
