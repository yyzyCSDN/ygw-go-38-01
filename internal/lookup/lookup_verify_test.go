package lookup

import (
	"testing"
	"time"

	"edgecache/internal/model"
	"edgecache/internal/purge"
	"edgecache/internal/store"
)

func TestPurgeVersionVisibleToLookup(t *testing.T) {
	st := store.New(1 << 20)
	p := purge.New()
	lk := New(st, p)
	st.Put("k", &model.CacheEntry{Key: "k", Body: []byte("x"), MaxAge: 60 * time.Second})
	p.Purge([]string{"k"}, nil)
	_, state := lk.Check("k", time.Now())
	if state != model.EntryEmpty {
		t.Fatalf("purged entry must not be served, got state %v", state)
	}
}
