package purge

import "testing"

func TestPurgeBatchVersionConsistent(t *testing.T) {
	v := New()
	before := v.Version()
	done := v.Purge([]string{"k1", "k2"}, func(k string) bool {
		return k == "k2"
	})
	if done != nil {
		t.Fatalf("partial purge must fail atomically, got %v", done)
	}
	if v.IsPurged("k1") {
		t.Fatal("k1 must not be purged after the batch failed")
	}
	if v.Version() != before {
		t.Fatal("version must not advance on a failed batch")
	}
}
