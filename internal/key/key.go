// Package key canonicalizes request URLs into stable cache keys. Query
// parameter order and host case must not produce different cache entries.
package key

import (
	"net/url"
	"sort"
	"strings"

	"github.com/cespare/xxhash/v2"

	"edgecache/internal/model"
)

// Canonicalize turns a raw request URL into a stable cache key.
func Canonicalize(raw string) model.CacheKey {
	parsed, err := url.Parse(raw)
	if err != nil {
		return model.CacheKey{Raw: raw, Canonical: raw, Fingerprint: xxhash.Sum64String(raw)}
	}
	parsed.Host = strings.ToLower(parsed.Host)
	values := parsed.Query()
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var q strings.Builder
	for _, k := range keys {
		for _, v := range values[k] {
			q.WriteString(k)
			q.WriteString("=")
			q.WriteString(v)
			q.WriteString("&")
		}
	}
	canonical := parsed.Scheme + "://" + parsed.Host + parsed.Path
	if q.Len() > 0 {
		canonical += "?" + strings.TrimSuffix(q.String(), "&")
	}
	return model.CacheKey{Raw: raw, Canonical: canonical, Fingerprint: Fingerprint(canonical)}
}

// Normalize sorts the query parameters of a raw URL. It is kept separate so
// the lookup path can share the exact same normalization as the write path.
func Normalize(raw string) string {
	return Canonicalize(raw).Canonical
}
