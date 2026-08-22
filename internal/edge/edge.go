// Package edge orchestrates a request: lookup, origin fetch under lock, store
// write and metrics.
package edge

import (
	"context"
	"fmt"
	"time"

	"edgecache/internal/clock"
	"edgecache/internal/key"
	"edgecache/internal/lock"
	"edgecache/internal/lookup"
	"edgecache/internal/metric"
	"edgecache/internal/model"
	"edgecache/internal/origin"
	"edgecache/internal/revalidate"
	"edgecache/internal/store"
)

// Handler serves cache requests.
type Handler struct {
	lookup    *lookup.Lookup
	store     *store.Store
	client    *origin.Client
	lock      *lock.Manager
	refresh   *revalidate.Refresher
	metric    *metric.Registry
	now       func() time.Time
	log       Logger
}

// New creates a request handler.
func New(lk *lookup.Lookup, st *store.Store, client *origin.Client, lm *lock.Manager, r *revalidate.Refresher, m *metric.Registry) *Handler {
	return &Handler{lookup: lk, store: st, client: client, lock: lm, refresh: r, metric: m, now: clock.Now, log: NopLogger()}
}

// SetLogger replaces the request logger.
func (h *Handler) SetLogger(logger Logger) {
	h.log = logger
}

// Handle serves one raw request URL.
func (h *Handler) Handle(ctx context.Context, raw string) ([]byte, error) {
	req, err := ParseRequest("GET", raw, nil)
	if err != nil {
		return nil, err
	}
	if !req.Cacheable() {
		return nil, fmt.Errorf("edge: request is not cacheable")
	}
	ck := key.Canonicalize(raw)
	decision := h.lookup.CheckDecision(ck.Canonical, h.now())
	if decision.State == model.EntryFresh {
		h.metric.RecordHit()
		h.log("cache hit %s", ck.Canonical)
		return decision.Entry.Body, nil
	}
	h.metric.RecordMiss()
	h.log("cache miss %s", ck.Canonical)
	if decision.State == model.EntryStale && h.refresh.Policy().ShouldRefresh(0) {
		_ = h.refresh.Refresh(ctx, ck.Canonical)
	}
	var result *model.FetchResult
	err = h.lock.RunWithLock(ctx, ck.Canonical, func() error {
		var fetchErr error
		result, fetchErr = h.client.Fetch(ctx, &ck)
		return fetchErr
	})
	if err != nil {
		return nil, err
	}
	directives := ParseCacheDirectives(result.CacheControl)
	if !directives.Cacheable() {
		return result.Body, nil
	}
	if IsClientError(result.Status) || !CacheableStatus(result.Status) {
		return result.Body, nil
	}
	entryKey := ck.Canonical
	if result.Vary != "" {
		entryKey = VaryKey(ck.Canonical, result.Vary, req.Headers)
	}
	h.store.Put(entryKey, store.NewEntry(entryKey, result.Body, result.Status, result.MaxAge, result.ETag))
	h.metric.RecordOriginSuccess()
	h.log("origin fetch %s status=%s", ck.Canonical, StatusText(result.Status))
	return result.Body, nil
}

// Fresh returns whether the key is currently cache-fresh.
func (h *Handler) Fresh(raw string) bool {
	ck := key.Canonicalize(raw)
	_, state := h.lookup.Check(ck.Canonical, h.now())
	return state == model.EntryFresh
}
