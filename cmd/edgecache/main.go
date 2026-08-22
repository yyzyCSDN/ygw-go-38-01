// Command edgecache runs a demo edge cache: requests are served from cache or
// fetched from a fake origin, then purged, revalidated and evicted while the
// metrics are printed.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"edgecache/internal/control"
	"edgecache/internal/edge"
	"edgecache/internal/evict"
	"edgecache/internal/key"
	"edgecache/internal/lock"
	"edgecache/internal/lookup"
	"edgecache/internal/metric"
	"edgecache/internal/origin"
	"edgecache/internal/purge"
	"edgecache/internal/revalidate"
	"edgecache/internal/store"
)

func main() {
	budget := flag.Int64("budget", 1<<20, "cache byte budget")
	flag.Parse()
	ctx := context.Background()

	st := store.New(*budget)
	p := purge.New()
	lk := lookup.New(st, p)
	lm := lock.NewManager()
	fake := origin.NewFake()
	fake.Bodies["http://cdn.example.com/a?x=1&y=2"] = []byte("fresh-content-a")
	fake.Bodies["http://cdn.example.com/b"] = []byte("fresh-content-b")
	client := origin.NewClient(fake, 5*time.Second)
	refresh := revalidate.New(client, lm, st)
	m := metric.New()
	series := metric.NewTimeseries()
	gauges := metric.NewGauges()
	handler := edge.New(lk, st, client, lm, refresh, m)
	handler.SetLogger(edge.NopLogger())
	ctrl := control.New(p, st, m)
	ev := evict.New(st, lm)
	ev.SetPolicy(evict.DefaultPolicy())
	ctrl.Reload(control.DefaultSettings())

	urlA := "http://cdn.example.com/a?y=2&x=1"
	urlB := "http://cdn.example.com/b"
	bodyA, err := handler.Handle(ctx, urlA)
	if err != nil {
		fmt.Fprintln(os.Stderr, "handle a:", err)
		os.Exit(1)
	}
	bodyB, err := handler.Handle(ctx, urlB)
	if err != nil {
		fmt.Fprintln(os.Stderr, "handle b:", err)
		os.Exit(1)
	}
	fmt.Printf("a=%s b=%s fresh_a=%v\n", bodyA, bodyB, handler.Fresh(urlA))
	series.Add("m1", 0, 2, 2)
	gauges.Set("entries", int64(st.Count()))
	gauges.Set("used", st.Used())

	ctrl.Purge([]string{key.Canonicalize(urlA).Canonical})
	fmt.Printf("after purge fresh_a=%v\n", handler.Fresh(urlA))

	ev.Run()
	m.RecordHit()
	fmt.Println(m.Report())
	fmt.Printf("total_requests=%d origin_total=%d\n", m.Total(), m.OriginCount())
	oldest, oldestAt := st.Oldest()
	fmt.Printf("entries=%d used=%d purge_version=%d minutes=%d settings_budget=%d oldest=%s@%d evicted=%d runs=%d gauges=%d\n",
		st.Count(), st.Used(), ctrl.PurgeVersion(), series.Minutes(), ctrl.Settings().BudgetBytes,
		oldest, oldestAt, ev.Removed(), ev.Runs(), gauges.Get("entries"))
	fmt.Println(ctrl.Report())
	fmt.Printf("recent_purges=%d ttl_a=%d\n", len(ctrl.RecentPurges(5)), int64(lookup.EstimatedTTL(st.Entry(key.Canonicalize(urlA).Canonical), time.Now())))
}
