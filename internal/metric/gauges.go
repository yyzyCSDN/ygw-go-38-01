package metric

import "sync"

// Gauges tracks instantaneous values such as entry count and byte usage.
type Gauges struct {
	mu     sync.Mutex
	values map[string]int64
}

// NewGauges creates an empty gauge set.
func NewGauges() *Gauges {
	return &Gauges{values: make(map[string]int64)}
}

// Set records a gauge value.
func (g *Gauges) Set(name string, value int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.values[name] = value
}

// Get returns a gauge value.
func (g *Gauges) Get(name string) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.values[name]
}

// Snapshot returns a copy of all gauges.
func (g *Gauges) Snapshot() map[string]int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make(map[string]int64, len(g.values))
	for k, v := range g.values {
		out[k] = v
	}
	return out
}
