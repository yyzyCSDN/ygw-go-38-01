// Package lookup decides whether a request can be served from cache and in
// which state. It honors purge versions so invalidated entries never return.
package lookup

import (
	"time"

	"edgecache/internal/model"
	"edgecache/internal/purge"
	"edgecache/internal/store"
)

// Lookup answers cache checks.
type Lookup struct {
	store  *store.Store
	purges *purge.Versioner
}

// New creates a lookup backed by the store and purge versioner.
func New(st *store.Store, p *purge.Versioner) *Lookup {
	return &Lookup{store: st, purges: p}
}

// Check returns the cached entry and its state for a canonical key.
//
// Purged keys are treated as empty so the edge re-fetches them: an operator
// invalidating a key must never again be able to read the old entry, even when
// it is still within its freshness window or still resident in the store.
func (l *Lookup) Check(key string, now time.Time) (*model.CacheEntry, model.EntryState) {
	entry, ok := l.store.Get(key)
	if !ok {
		return nil, model.EntryEmpty
	}
	if l.purges.IsPurged(key) {
		return nil, model.EntryEmpty
	}
	if !store.IsExpired(entry, now) {
		return entry, model.EntryFresh
	}
	return entry, model.EntryStale
}

// CheckDecision returns a structured decision for the edge handler.
func (l *Lookup) CheckDecision(key string, now time.Time) Decision {
	entry, state := l.Check(key, now)
	return Decision{Key: key, State: state, Entry: entry}
}
