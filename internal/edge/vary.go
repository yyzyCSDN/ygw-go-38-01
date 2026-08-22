package edge

import (
	"sort"
	"strings"
)

// VaryKey builds the variant key for a request based on the response's Vary
// header. Distinct variants are stored under distinct cache keys.
func VaryKey(base string, vary string, headers map[string]string) string {
	if strings.TrimSpace(vary) == "" {
		return base
	}
	fields := strings.Split(vary, ",")
	sort.Strings(fields)
	var b strings.Builder
	b.WriteString(base)
	for _, field := range fields {
		field = strings.TrimSpace(strings.ToLower(field))
		if field == "" || field == "*" {
			continue
		}
		b.WriteString("|")
		b.WriteString(field)
		b.WriteString("=")
		b.WriteString(headers[field])
	}
	return b.String()
}
