package lock

import (
	"context"
	"testing"
)

func TestOriginLockReleasedOnTimeout(t *testing.T) {
	m := NewManager()
	err := m.RunWithLock(context.Background(), "k", func() error {
		return context.DeadlineExceeded
	})
	if err == nil {
		t.Fatal("expected the timeout error to propagate")
	}
	if !m.TryAcquire("k") {
		t.Fatal("lock was not released after the fetch timed out")
	}
}
