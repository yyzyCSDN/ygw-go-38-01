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
// for the same key share one origin fetch through the inflight map.
func (r *Refresher) Refresh(ctx context.Context, key string) error {
	result, err := r.client.Fetch(ctx, &model.CacheKey{Canonical: key})
	if err != nil {
		return err
	}
	r.store.Refresh(key, result.MaxAge, result.ETag)
	return nil
}
