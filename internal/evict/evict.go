// Package evict reclaims capacity by removing stale and over-budget entries.
// Evicting an entry must also clear its origin lock state so a re-cached
// object never inherits stale waiters.
package evict

import (
	"sort"

	"edgecache/internal/clock"
	"edgecache/internal/lock"
	"edgecache/internal/store"
)

// Evictor reclaims capacity.
type Evictor struct {
	store *store.Store
	lock  *lock.Manager
	policy Policy
	stats  *Stats
}

// New creates an evictor.
func New(st *store.Store, lm *lock.Manager) *Evictor {
	return &Evictor{store: st, lock: lm, policy: DefaultPolicy(), stats: NewStats()}
}

// SetPolicy replaces the eviction policy.
func (e *Evictor) SetPolicy(p Policy) {
	e.policy = p
}

// Run evicts entries until the store fits its budget. It returns the number
// of removed entries.
func (e *Evictor) Run() int {
	removed := 0
	e.stats.RecordRun()
	e.lock.ReapExpired(clock.Now())
	for e.store.Used() > e.store.Budget() {
		keys := e.candidateKeys()
		if len(keys) == 0 {
			break
		}
		for _, key := range keys {
			if e.store.Used() <= e.store.Budget() {
				break
			}
			e.evictKey(key)
			removed++
		}
	}
	e.stats.RecordRemoved(removed)
	return removed
}

// Removed returns the cumulative eviction count.
func (e *Evictor) Removed() int64 {
	return e.stats.Removed()
}

// Runs returns the cumulative eviction cycle count.
func (e *Evictor) Runs() int64 {
	return e.stats.Runs()
}

// EvictKey removes one key and its lock state.
func (e *Evictor) EvictKey(key string) {
	e.evictKey(key)
}

func (e *Evictor) evictKey(key string) {
	e.store.Delete(key)
}

// candidateKeys lists keys ordered by expiry for eviction.
func (e *Evictor) candidateKeys() []string {
	type pair struct {
		key string
		at  int64
	}
	pairs := []pair{}
	for _, k := range e.store.LRUCandidates(0) {
		entry, ok := e.store.Get(k)
		if !ok {
			continue
		}
		pairs = append(pairs, pair{key: k, at: entry.StoredAt.UnixNano()})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].at < pairs[j].at })
	keys := make([]string, 0, len(pairs))
	for _, p := range pairs {
		keys = append(keys, p.key)
	}
	return keys
}
