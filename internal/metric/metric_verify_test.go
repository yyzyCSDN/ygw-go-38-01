package metric

import "testing"

func TestHitRateExcludesOriginSuccess(t *testing.T) {
	r := New()
	r.RecordMiss()
	r.RecordOriginSuccess()
	if r.HitRate() != 0 {
		t.Fatalf("origin success must not count as a hit, rate=%.2f", r.HitRate())
	}
}
