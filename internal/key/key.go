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

// Canonicalize turns a raw request URL into a stable cache key. Query
// parameters are re-emitted in sorted key order so that two requests differing
// only in parameter order (e.g. "?b=2&a=1" vs "?a=1&b=2") collapse onto the
// same cache entry instead of forking two.
func Canonicalize(raw string) model.CacheKey {
	parsed, err := url.Parse(raw)
	if err != nil {
		return model.CacheKey{Raw: raw, Canonical: raw, Fingerprint: xxhash.Sum64String(raw)}
	}
	parsed.Host = strings.ToLower(parsed.Host)
	canonical := parsed.Scheme + "://" + parsed.Host + parsed.Path
	if query := sortedQuery(parsed.Query()); query != "" {
		canonical += "?" + query
	}
	return model.CacheKey{Raw: raw, Canonical: canonical, Fingerprint: xxhash.Sum64String(canonical)}
}

// sortedQuery re-serializes a URL query with keys in ascending order, keeping
// every value for a repeated key in its original order. Empty keys and empty
// values are preserved as-is so the canonical form stays a faithful (if
// order-normalized) representation of the original request.
func sortedQuery(values url.Values) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		for _, v := range values[k] {
			if b.Len() > 0 {
				b.WriteByte('&')
			}
			b.WriteString(url.QueryEscape(k))
			b.WriteByte('=')
			b.WriteString(url.QueryEscape(v))
		}
	}
	return b.String()
}

// Normalize sorts the query parameters of a raw URL. It is kept separate so
// the lookup path can share the exact same normalization as the write path.
func Normalize(raw string) string {
	return Canonicalize(raw).Canonical
}
