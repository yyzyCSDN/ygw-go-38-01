package purge

// Validate rejects keys that cannot be purged safely.
func Validate(keys []string) ([]string, []string) {
	ok := make([]string, 0, len(keys))
	bad := make([]string, 0)
	for _, key := range keys {
		if key == "" {
			bad = append(bad, key)
			continue
		}
		ok = append(ok, key)
	}
	return ok, bad
}

// IsValid reports whether a purge key is acceptable.
func IsValid(key string) bool {
	return key != ""
}
