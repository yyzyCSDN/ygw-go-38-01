package edge

import (
	"fmt"
	"strings"
)

// Request is a parsed client request.
type Request struct {
	Method  string
	URL     string
	Headers map[string]string
}

// ParseRequest parses a raw request line plus headers.
func ParseRequest(method, rawURL string, headers map[string]string) (*Request, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = "GET"
	}
	if method != "GET" && method != "HEAD" {
		return nil, fmt.Errorf("edge: method %s is not cacheable", method)
	}
	if strings.TrimSpace(rawURL) == "" {
		return nil, fmt.Errorf("edge: empty request url")
	}
	req := &Request{Method: method, URL: rawURL, Headers: make(map[string]string, len(headers))}
	for k, v := range headers {
		req.Headers[strings.ToLower(k)] = v
	}
	return req, nil
}

// Cacheable reports whether the request may be served from or written to the
// cache.
func (r *Request) Cacheable() bool {
	cc := strings.ToLower(r.Headers["cache-control"])
	if strings.Contains(cc, "no-store") {
		return false
	}
	if r.Headers["authorization"] != "" {
		return false
	}
	return true
}

// AcceptEncoding returns the client's acceptable encodings.
func (r *Request) AcceptEncoding() string {
	return r.Headers["accept-encoding"]
}
