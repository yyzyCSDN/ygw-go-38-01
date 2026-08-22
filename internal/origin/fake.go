package origin

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"edgecache/internal/model"
)

// Fake is a deterministic in-memory origin used by the demo and tests.
type Fake struct {
	mu       atomic.Int64
	Bodies   map[string][]byte
	Statuses map[string]int
	MaxAges  map[string]time.Duration
	ETags    map[string]string
	Varys    map[string]string
	Fetches  atomic.Int64
	Delay    time.Duration
}

// NewFake creates a fake origin.
func NewFake() *Fake {
	return &Fake{
		Bodies:   make(map[string][]byte),
		Statuses: make(map[string]int),
		MaxAges:  make(map[string]time.Duration),
		ETags:    make(map[string]string),
		Varys:    make(map[string]string),
	}
}

// RoundTrip serves the canonical key.
func (f *Fake) RoundTrip(ctx context.Context, key *model.CacheKey) (*model.FetchResult, error) {
	f.Fetches.Add(1)
	if f.Delay > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(f.Delay):
		}
	}
	status := f.Statuses[key.Canonical]
	if status == 0 {
		status = 200
	}
	body := f.Bodies[key.Canonical]
	if body == nil {
		body = []byte(fmt.Sprintf("content-of-%s", key.Canonical))
	}
	maxAge := f.MaxAges[key.Canonical]
	if maxAge == 0 {
		maxAge = 60 * time.Second
	}
	etag := f.ETags[key.Canonical]
	if etag == "" {
		etag = fmt.Sprintf("etag-%d", f.mu.Add(1))
	}
	return &model.FetchResult{
		Status:       status,
		Body:         body,
		MaxAge:       maxAge,
		ETag:         etag,
		Vary:         f.Varys[key.Canonical],
		CacheControl: "max-age=60",
	}, nil
}
