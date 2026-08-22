// Package origin fetches objects from the upstream, classifies responses and
// exposes the freshness metadata consumed by the cache.
package origin

import (
	"context"
	"time"

	"edgecache/internal/clock"
	"edgecache/internal/model"
	"edgecache/internal/store"
)

// Transport performs the actual HTTP-like round trip.
type Transport interface {
	RoundTrip(ctx context.Context, req *model.CacheKey) (*model.FetchResult, error)
}

// Client wraps a transport with timeout handling.
type Client struct {
	transport Transport
	timeout   time.Duration
	pool      *Pool
	retry     RetryPolicy
	router    *Router
}

// NewClient creates an origin client.
func NewClient(t Transport, timeout time.Duration) *Client {
	return &Client{transport: t, timeout: timeout, pool: NewPool(8), retry: DefaultRetryPolicy(), router: NewRouter(t)}
}

// Fetch retrieves an object. Server errors are surfaced as errors so the
// caller never caches them.
func (c *Client) Fetch(ctx context.Context, key *model.CacheKey) (*model.FetchResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	deadline := clock.NewTimer(c.timeout)
	var result *model.FetchResult
	var err error
	for attempt := 0; attempt < c.retry.Attempts(); attempt++ {
		conn := c.pool.Acquire()
		upstream := c.router.Next()
		if upstream == nil {
			upstream = c.transport
		}
		result, err = upstream.RoundTrip(ctx, key)
		c.pool.Release(conn)
		if err == nil {
			break
		}
		if !c.retry.Retryable(err) || attempt+1 >= c.retry.Attempts() {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.retry.Backoff):
		}
	}
	if err != nil {
		return nil, err
	}
	if deadline.Expired() {
		return nil, context.DeadlineExceeded
	}
	if result.IsError() {
		return nil, &FetchError{Status: result.Status}
	}
	return result, nil
}

// FetchError describes a server error response.
type FetchError struct {
	Status int
}

func (e *FetchError) Error() string {
	return "origin: upstream returned " + itoa(e.Status)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	digits := []byte{}
	for v > 0 {
		digits = append([]byte{byte('0' + v%10)}, digits...)
		v /= 10
	}
	return string(digits)
}

// ParseMaxAgeFromHeader extracts the freshness window from a cache-control
// header using the shared parser.
func ParseMaxAgeFromHeader(header string) (time.Duration, error) {
	return store.ParseMaxAge(header)
}
