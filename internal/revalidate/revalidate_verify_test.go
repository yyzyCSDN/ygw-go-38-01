package revalidate

import (
	"context"
	"sync"
	"testing"
	"time"

	"edgecache/internal/lock"
	"edgecache/internal/model"
	"edgecache/internal/origin"
	"edgecache/internal/store"
)

func TestConcurrentRevalidateCoalesced(t *testing.T) {
	st := store.New(1 << 20)
	lm := lock.NewManager()
	fake := origin.NewFake()
	fake.Bodies["http://x"] = []byte("v2")
	fake.Delay = 50 * time.Millisecond
	client := origin.NewClient(fake, time.Second)
	r := New(client, lm, st)
	st.Put("http://x", &model.CacheEntry{Key: "http://x", MaxAge: -time.Second})

	const workers = 10
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = r.Refresh(context.Background(), "http://x")
		}()
	}
	wg.Wait()
	if got := fake.Fetches.Load(); got != 1 {
		t.Fatalf("expected one coalesced origin fetch, got %d", got)
	}
}
