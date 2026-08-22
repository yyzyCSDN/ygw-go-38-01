package evict

import (
	"context"
	"testing"
	"time"

	"edgecache/internal/lock"
	"edgecache/internal/store"
)

func TestEvictionReleasesOriginLock(t *testing.T) {
	st := store.New(1 << 20)
	lm := lock.NewManager()
	if !lm.TryAcquire("k") {
		t.Fatal("expected to hold the key lock")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		_ = lm.Acquire(ctx, "k")
	}()
	time.Sleep(20 * time.Millisecond)
	e := New(st, lm)
	e.EvictKey("k")
	if !lm.TryAcquire("k") {
		t.Fatal("lock state was not cleared after eviction")
	}
}
