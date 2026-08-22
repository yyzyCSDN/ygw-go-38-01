// Package control exposes operator actions: batch purge and cache reset.
package control

import (
	"edgecache/internal/metric"
	"edgecache/internal/purge"
	"edgecache/internal/store"
)

// Control wraps operator actions.
type Control struct {
	purge  *purge.Versioner
	store  *store.Store
	metric *metric.Registry
	settings Settings
	pendingTotal int
}

// New creates the control surface.
func New(p *purge.Versioner, st *store.Store, m *metric.Registry) *Control {
	return &Control{purge: p, store: st, metric: m, settings: DefaultSettings()}
}

// Purge invalidates a batch of keys.
func (c *Control) Purge(keys []string) []string {
	all := []string{}
	valid, _ := purge.Validate(keys)
	batches := purge.Plan(valid, c.settings.PurgeLimit)
	c.pendingTotal = purge.Total(batches)
	for _, batch := range batches {
		all = append(all, c.purge.Purge(batch.Keys, nil)...)
	}
	return all
}

// PendingTotal returns the last planned purge total.
func (c *Control) PendingTotal() int {
	return c.pendingTotal
}

// Reset clears all cached entries and metrics.
func (c *Control) Reset() {
	c.store.Reset()
}

// PurgeVersion returns the current purge version.
func (c *Control) PurgeVersion() int64 {
	return c.purge.Version()
}
