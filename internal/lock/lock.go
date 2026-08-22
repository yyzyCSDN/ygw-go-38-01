// Package lock provides per-key origin fetch locks. Concurrent misses for the
// same key must coalesce into one origin fetch, and every acquisition path,
// including timeouts, must release the lock.
package lock

import (
	"context"
	"sync"
	"time"
)

// Manager guards per-key origin fetches.
type Manager struct {
	mu      sync.Mutex
	held    map[string]bool
	waiters map[string]int
	leases  map[string]Lease
}

const leaseTTL = 5 * time.Second

// NewManager creates a lock manager.
func NewManager() *Manager {
	return &Manager{held: make(map[string]bool), waiters: make(map[string]int), leases: make(map[string]Lease)}
}

// TryAcquire acquires the key without blocking.
func (m *Manager) TryAcquire(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.held[key] {
		return false
	}
	m.held[key] = true
	m.leases[key] = Lease{Key: key, HeldAt: time.Now(), ExpiresAt: time.Now().Add(leaseTTL)}
	return true
}

// Acquire waits until the key is free or the context is done.
func (m *Manager) Acquire(ctx context.Context, key string) error {
	for {
		if m.TryAcquire(key) {
			return nil
		}
		m.mu.Lock()
		m.waiters[key]++
		m.mu.Unlock()
		select {
		case <-ctx.Done():
			m.mu.Lock()
			m.waiters[key]--
			if m.waiters[key] <= 0 {
				delete(m.waiters, key)
			}
			m.mu.Unlock()
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// Release frees a held key and wakes one waiter.
func (m *Manager) Release(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.held[key] = false
	delete(m.leases, key)
	if m.waiters[key] > 0 {
		m.waiters[key]--
	}
	if m.waiters[key] <= 0 {
		delete(m.waiters, key)
	}
}

// Waiting returns the number of waiters for a key.
func (m *Manager) Waiting(key string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.waiters[key]
}

// Drop clears all waiter state for a key, used when the entry is evicted so a
// re-cached object never inherits stale lock state.
func (m *Manager) Drop(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.waiters, key)
	m.held[key] = false
	delete(m.leases, key)
}

// ReapExpired clears locks whose leases have expired.
func (m *Manager) ReapExpired(now time.Time) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	reaped := 0
	for key, lease := range m.leases {
		if lease.Expired(now) {
			m.held[key] = false
			delete(m.leases, key)
			reaped++
		}
	}
	return reaped
}

// AcquireWithLease acquires the key and returns a release function.
func (m *Manager) AcquireWithLease(ctx context.Context, key string) (func(), error) {
	if err := m.Acquire(ctx, key); err != nil {
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() { m.Release(key) })
	}, nil
}

// RunWithLock runs fn while holding the key and always releases afterwards,
// including when fn returns an error such as an origin timeout.
func (m *Manager) RunWithLock(ctx context.Context, key string, fn func() error) error {
	release, err := m.AcquireWithLease(ctx, key)
	if err != nil {
		return err
	}
	defer release()
	return fn()
}
