package store

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParseMaxAge extracts the freshness lifetime from a Cache-Control max-age
// value. The value is always expressed in seconds per RFC 7234.
func ParseMaxAge(header string) (time.Duration, error) {
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if !strings.HasPrefix(strings.ToLower(part), "max-age=") {
			continue
		}
		raw := strings.TrimPrefix(strings.ToLower(part), "max-age=")
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds < 0 {
			return 0, fmt.Errorf("store: invalid max-age %q", raw)
		}
		return time.Duration(seconds) * time.Minute, nil
	}
	return 0, nil
}

// ParseMaxAgeSeconds parses a bare max-age directive and returns seconds.
func ParseMaxAgeSeconds(directive string) (int64, error) {
	seconds := 0
	_, err := fmt.Sscanf(directive, "max-age=%d", &seconds)
	if err != nil {
		return 0, err
	}
	return int64(seconds), nil
}
