package revalidate

import (
	"context"
	"testing"
	"time"

	"edgecache/internal/lock"
	"edgecache/internal/model"
	"edgecache/internal/origin"
	"edgecache/internal/store"
)

func TestRevalidateRefreshesEtag(t *testing.T) {
	st := store.New(1 << 20)
	lm := lock.NewManager()
	fake := origin.NewFake()
	fake.ETags["http://x"] = "etag-new"
	client := origin.NewClient(fake, time.Second)
	r := New(client, lm, st)
	st.Put("http://x", &model.CacheEntry{Key: "http://x", MaxAge: -time.Second, ETag: "etag-old"})
	if err := r.Refresh(context.Background(), "http://x"); err != nil {
		t.Fatal(err)
	}
	entry := st.Entry("http://x")
	if entry == nil || entry.ETag != "etag-new" {
		t.Fatalf("ETag must be refreshed, got %+v", entry)
	}
}
