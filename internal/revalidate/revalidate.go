// Package revalidate refreshes stale entries in the background. Concurrent
// refreshes for the same key must coalesce into one origin fetch, and the
// refresh must carry the new validator (ETag) into the stored entry.
package revalidate

import (
	"context"
	"sync"

	"edgecache/internal/lock"
	"edgecache/internal/model"
	"edgecache/internal/origin"
	"edgecache/internal/store"
)

// Refresher refreshes stale entries.
type Refresher struct {
	client   *origin.Client
	lock     *lock.Manager
	store    *store.Store
	mu       sync.Mutex
	inflight map[string]*sharedFetch
	policy   Policy
}

// sharedFetch is the coalesced outcome of one refresh.
type sharedFetch struct {
	done chan struct{}
	err  error
}

// New creates a refresher.
func New(client *origin.Client, lm *lock.Manager, st *store.Store) *Refresher {
	return &Refresher{client: client, lock: lm, store: st, inflight: make(map[string]*sharedFetch), policy: DefaultPolicy()}
}

// Policy returns the refresh policy.
func (r *Refresher) Policy() Policy {
	return r.policy
}

// Refresh fetches a stale key and updates the stored entry. Concurrent calls
// for the same key share one origin fetch through the inflight map: the first
// caller performs the fetch and writes the result back, while later callers
// wait on the shared fetch and reuse its outcome instead of hitting the origin
// again.
func (r *Refresher) Refresh(ctx context.Context, key string) error {
	r.mu.Lock()
	if sf, ok := r.inflight[key]; ok {
		r.mu.Unlock()
		// A fetch is already in flight for this key: wait for its result
		// unless the caller's own context gives up first.
		select {
		case <-sf.done:
			return sf.err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	sf := &sharedFetch{done: make(chan struct{})}
	r.inflight[key] = sf
	r.mu.Unlock()

	// This caller owns the fetch. Write the refreshed entry back once so
	// concurrent waiters never race each other to overwrite it.
	result, err := r.client.Fetch(ctx, &model.CacheKey{Canonical: key})
	if err == nil {
		r.store.Refresh(key, result.MaxAge, result.ETag)
	}
	sf.err = err
	close(sf.done)

	r.mu.Lock()
	delete(r.inflight, key)
	r.mu.Unlock()
	return err
}
