package key

import "github.com/cespare/xxhash/v2"

// Fingerprint computes the cache fingerprint of a canonical string.
func Fingerprint(canonical string) uint64 {
	return xxhash.Sum64String(canonical)
}
