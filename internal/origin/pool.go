package origin

import (
	"context"
	"sync"
	"time"
)

// Pool reuses idle origin connections.
type Pool struct {
	mu      sync.Mutex
	idle    []*Conn
	maxIdle int
}

// Conn is a reusable origin connection.
type Conn struct {
	ID        int64
	CreatedAt time.Time
	closed    bool
}

// NewPool creates an origin connection pool.
func NewPool(maxIdle int) *Pool {
	if maxIdle <= 0 {
		maxIdle = 8
	}
	return &Pool{maxIdle: maxIdle}
}

// Acquire returns an idle connection or creates a new one.
func (p *Pool) Acquire() *Conn {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.idle) > 0 {
		conn := p.idle[len(p.idle)-1]
		p.idle = p.idle[:len(p.idle)-1]
		return conn
	}
	return &Conn{ID: time.Now().UnixNano(), CreatedAt: time.Now()}
}

// Release returns a connection to the idle pool unless it is closed.
func (p *Pool) Release(conn *Conn) {
	if conn == nil || conn.closed {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.idle) >= p.maxIdle {
		conn.closed = true
		return
	}
	p.idle = append(p.idle, conn)
}

// Close closes the pool and all idle connections.
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, conn := range p.idle {
		conn.closed = true
	}
	p.idle = nil
}

// Idle returns the number of idle connections.
func (p *Pool) Idle() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.idle)
}

// Wait is a no-op used to keep the pool usable with a context deadline.
func (p *Pool) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
