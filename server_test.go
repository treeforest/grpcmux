package grpcmux

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"golang.org/x/net/http2"
)

func TestServerServeAndShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	server := NewServer("", nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()

	resp, err := http.Get("http://" + listener.Addr().String() + "/healthz")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if string(body) != "ok" {
		t.Fatalf("body = %q, want %q", string(body), "ok")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	select {
	case err := <-errCh:
		if err != http.ErrServerClosed {
			t.Fatalf("serve error = %v, want %v", err, http.ErrServerClosed)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not stop")
	}
}

func TestServerServesH2CGRPCRequest(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	server := NewServer("", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("grpc"))
	}), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("http"))
	}))

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()
	defer func() {
		_ = server.Close()
		if err := <-errCh; err != nil && err != http.ErrServerClosed {
			t.Errorf("serve error = %v, want nil or %v", err, http.ErrServerClosed)
		}
	}()

	client := &http.Client{
		Transport: &http2.Transport{
			AllowHTTP: true,
			DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
				return net.Dial(network, addr)
			},
		},
	}

	req, err := http.NewRequest(http.MethodPost, "http://"+listener.Addr().String()+"/service.Method", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/grpc")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do h2c request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if string(body) != "grpc" {
		t.Fatalf("body = %q, want %q", string(body), "grpc")
	}
	if resp.ProtoMajor != 2 {
		t.Fatalf("ProtoMajor = %d, want %d", resp.ProtoMajor, 2)
	}
}

func TestH2CHandlerNilHandler(t *testing.T) {
	handler := H2CHandler(nil, nil)
	req, err := http.NewRequest(http.MethodGet, "/missing", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	recorder := newResponseRecorder()
	handler.ServeHTTP(recorder, req)

	if recorder.statusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.statusCode, http.StatusNotFound)
	}
}

func TestNewServerUsesProvidedHTTPServer(t *testing.T) {
	httpServer := &http.Server{ReadHeaderTimeout: time.Second}
	server := NewServer(":8080", nil, nil, WithHTTPServer(httpServer))

	if server.HTTPServer() != httpServer {
		t.Fatal("NewServer did not use provided HTTP server")
	}
	if server.HTTPServer().Addr != ":8080" {
		t.Fatalf("Addr = %q, want %q", server.HTTPServer().Addr, ":8080")
	}
	if server.HTTPServer().Handler == nil {
		t.Fatal("Handler is nil")
	}
}

type responseRecorder struct {
	header     http.Header
	statusCode int
}

func newResponseRecorder() *responseRecorder {
	return &responseRecorder{header: make(http.Header), statusCode: http.StatusOK}
}

func (r *responseRecorder) Header() http.Header {
	return r.header
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	return len(b), nil
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
}
