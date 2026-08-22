// Package purge implements versioned cache invalidation. A purge bumps a
// monotonically increasing version and marks every key in the batch with it;
// lookup refuses entries that carry a version at or below the purge version.
package purge

import "sync"

// Versioner tracks purge versions and invalidated keys.
type Versioner struct {
	mu      sync.Mutex
	version int64
	purged  map[string]int64
	recent  []string
}

// New creates an empty versioner.
func New() *Versioner {
	return &Versioner{purged: make(map[string]int64)}
}

// Version returns the current purge version.
func (v *Versioner) Version() int64 {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.version
}

// IsPurged reports whether a key was invalidated at the current version.
func (v *Versioner) IsPurged(key string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	version, ok := v.purged[key]
	return ok && version >= v.version
}

// Purge invalidates a batch of keys atomically. When the failure hook marks a
// key as failing, the whole batch must be left untouched so a partial purge
// never leaves a mixed version state.
func (v *Versioner) Purge(keys []string, fail func(string) bool) []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	done := make([]string, 0, len(keys))
	for _, key := range keys {
		if fail != nil && fail(key) {
			return done
		}
		v.version++
		v.purged[key] = v.version
		done = append(done, key)
	}
	return done
}
