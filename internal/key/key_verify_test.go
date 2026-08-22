package key

import "testing"

func TestCacheKeyCanonicalizationConsistent(t *testing.T) {
	a := Canonicalize("http://EXAMPLE.com/a?b=2&a=1")
	b := Canonicalize("http://example.com/a?a=1&b=2")
	if a.Canonical != b.Canonical {
		t.Fatalf("canonical keys differ for the same URL: %q vs %q", a.Canonical, b.Canonical)
	}
}
