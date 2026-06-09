package grpcmux

import (
	"context"
	"net"
	"net/http"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

// ServerOption configures a Server.
type ServerOption func(*serverOptions)

type serverOptions struct {
	httpServer *http.Server
	h2Server   *http2.Server
	muxOptions []Option
}

// WithHTTPServer uses srv as the underlying HTTP server.
func WithHTTPServer(srv *http.Server) ServerOption {
	return func(opts *serverOptions) {
		opts.httpServer = srv
	}
}

// WithHTTP2Server uses srv for cleartext HTTP/2 handling.
func WithHTTP2Server(srv *http2.Server) ServerOption {
	return func(opts *serverOptions) {
		opts.h2Server = srv
	}
}

// WithServerMatcher replaces the default gRPC request matcher for the Server.
func WithServerMatcher(m Matcher) ServerOption {
	return func(opts *serverOptions) {
		opts.muxOptions = append(opts.muxOptions, WithMatcher(m))
	}
}

// Server owns an HTTP server that can serve gRPC and HTTP on one address.
type Server struct {
	httpServer *http.Server
}

// NewServer creates a Server bound to addr.
func NewServer(addr string, grpcHandler, httpHandler http.Handler, opts ...ServerOption) *Server {
	options := serverOptions{h2Server: &http2.Server{}}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}

	handler := New(grpcHandler, httpHandler, options.muxOptions...)
	serverHandler := H2CHandler(handler, options.h2Server)

	httpServer := options.httpServer
	if httpServer == nil {
		httpServer = &http.Server{}
	}
	httpServer.Addr = addr
	httpServer.Handler = serverHandler

	return &Server{httpServer: httpServer}
}

// H2CHandler wraps handler so it can accept cleartext HTTP/2 requests.
func H2CHandler(handler http.Handler, h2Server *http2.Server) http.Handler {
	if handler == nil {
		handler = http.NotFoundHandler()
	}
	if h2Server == nil {
		h2Server = &http2.Server{}
	}

	return h2c.NewHandler(handler, h2Server)
}

// ListenAndServe listens on the configured address and serves requests.
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

// ListenAndServeTLS listens on the configured address and serves HTTPS.
func (s *Server) ListenAndServeTLS(certFile, keyFile string) error {
	return s.httpServer.ListenAndServeTLS(certFile, keyFile)
}

// Serve accepts incoming connections from listener and serves requests.
func (s *Server) Serve(listener net.Listener) error {
	return s.httpServer.Serve(listener)
}

// Shutdown gracefully shuts down the underlying HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Close immediately closes the underlying HTTP server.
func (s *Server) Close() error {
	return s.httpServer.Close()
}

// HTTPServer returns the underlying HTTP server.
func (s *Server) HTTPServer() *http.Server {
	return s.httpServer
}
