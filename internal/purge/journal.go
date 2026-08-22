package purge

// Recent returns the most recent n purged keys in purge order.
func (v *Versioner) Recent(n int) []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if n <= 0 || n > len(v.recent) {
		n = len(v.recent)
	}
	out := make([]string, n)
	copy(out, v.recent[len(v.recent)-n:])
	return out
}

// PurgeCount returns the number of purge operations performed.
func (v *Versioner) PurgeCount() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.recent)
}
