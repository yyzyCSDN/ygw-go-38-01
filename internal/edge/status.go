package edge

// StatusText returns a short label for an HTTP status code.
func StatusText(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "success"
	case code >= 300 && code < 400:
		return "redirect"
	case code >= 400 && code < 500:
		return "client-error"
	case code >= 500:
		return "server-error"
	default:
		return "unknown"
	}
}

// IsClientError reports whether a response is a client error that must not be
// cached as shared content.
func IsClientError(code int) bool {
	return code >= 400 && code < 500
}

// CacheableStatus reports whether a status code may be stored in the cache.
func CacheableStatus(code int) bool {
	return code >= 200 && code < 400
}
