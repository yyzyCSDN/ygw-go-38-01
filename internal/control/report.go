package control

import "fmt"

// Report renders the control state as text.
func (c *Control) Report() string {
	return fmt.Sprintf(
		"purge_version=%d purge_ops=%d pending_total=%d entries=%d",
		c.PurgeVersion(), c.purge.PurgeCount(), c.PendingTotal(), c.store.Count(),
	)
}

// RecentPurges returns the most recent purged keys.
func (c *Control) RecentPurges(n int) []string {
	return c.purge.Recent(n)
}
