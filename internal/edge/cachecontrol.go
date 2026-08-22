package edge

import (
	"strings"

	"edgecache/internal/store"
)

// CacheDirectives are the parsed Cache-Control directives of a response.
type CacheDirectives struct {
	NoStore bool
	NoCache bool
	Private bool
	MaxAge  int64
}

// ParseCacheDirectives parses a response Cache-Control header.
func ParseCacheDirectives(header string) CacheDirectives {
	var d CacheDirectives
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(strings.ToLower(part))
		switch {
		case part == "no-store":
			d.NoStore = true
		case part == "no-cache":
			d.NoCache = true
		case part == "private":
			d.Private = true
		case strings.HasPrefix(part, "max-age="):
			d.MaxAge, _ = store.ParseMaxAgeSeconds(part)
		}
	}
	return d
}

// Cacheable reports whether a response with these directives may be cached.
func (d CacheDirectives) Cacheable() bool {
	return !d.NoStore && !d.Private
}

// Freshness returns the freshness window in seconds.
func (d CacheDirectives) Freshness() int64 {
	if d.NoCache || d.MaxAge < 0 {
		return 0
	}
	return d.MaxAge
}
