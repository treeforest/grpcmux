package grpcmux

import (
	"net/http"
	"strings"
)

// Matcher reports whether a request should be served by the gRPC handler.
type Matcher func(*http.Request) bool

// IsGRPCRequest reports whether r looks like a gRPC request over HTTP/2.
func IsGRPCRequest(r *http.Request) bool {
	if r == nil || r.ProtoMajor != 2 {
		return false
	}

	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if i := strings.IndexByte(contentType, ';'); i >= 0 {
		contentType = contentType[:i]
	}

	return strings.HasPrefix(strings.TrimSpace(contentType), "application/grpc")
}
