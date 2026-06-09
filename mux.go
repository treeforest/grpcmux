package grpcmux

import "net/http"

// Option configures a Mux.
type Option func(*Mux)

// Mux routes requests to either a gRPC handler or an HTTP handler.
type Mux struct {
	grpcHandler http.Handler
	httpHandler http.Handler
	matcher     Matcher
}

// New creates a mux that serves gRPC requests with grpcHandler and all other
// requests with httpHandler.
func New(grpcHandler, httpHandler http.Handler, opts ...Option) *Mux {
	m := &Mux{
		grpcHandler: grpcHandler,
		httpHandler: httpHandler,
		matcher:     IsGRPCRequest,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}

	if m.matcher == nil {
		m.matcher = IsGRPCRequest
	}

	return m
}

// WithMatcher replaces the default gRPC request matcher.
func WithMatcher(m Matcher) Option {
	return func(mux *Mux) {
		mux.matcher = m
	}
}

// ServeHTTP routes r to the configured gRPC or HTTP handler.
func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if m != nil && m.matcher(r) {
		if m.grpcHandler != nil {
			m.grpcHandler.ServeHTTP(w, r)
			return
		}

		http.NotFound(w, r)
		return
	}

	if m != nil && m.httpHandler != nil {
		m.httpHandler.ServeHTTP(w, r)
		return
	}

	http.NotFound(w, r)
}
