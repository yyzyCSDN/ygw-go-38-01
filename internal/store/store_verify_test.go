package store

import (
	"testing"
	"time"
)

func TestTTLParsingUsesSeconds(t *testing.T) {
	d, err := ParseMaxAge("max-age=60")
	if err != nil {
		t.Fatal(err)
	}
	if d != 60*time.Second {
		t.Fatalf("max-age must be parsed as seconds, got %v", d)
	}
}
