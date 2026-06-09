package grpcmux

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMuxRoutesRequests(t *testing.T) {
	grpcHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("grpc"))
	})
	httpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("http"))
	})
	mux := New(grpcHandler, httpHandler)

	grpcReq := httptest.NewRequest(http.MethodPost, "/service.Method", nil)
	grpcReq.ProtoMajor = 2
	grpcReq.Header.Set("Content-Type", "application/grpc")
	grpcRecorder := httptest.NewRecorder()

	mux.ServeHTTP(grpcRecorder, grpcReq)

	if got := grpcRecorder.Body.String(); got != "grpc" {
		t.Fatalf("gRPC response = %q, want %q", got, "grpc")
	}

	httpReq := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	httpReq.ProtoMajor = 2
	httpReq.Header.Set("Content-Type", "application/json")
	httpRecorder := httptest.NewRecorder()

	mux.ServeHTTP(httpRecorder, httpReq)

	if got := httpRecorder.Body.String(); got != "http" {
		t.Fatalf("HTTP response = %q, want %q", got, "http")
	}
}

func TestMuxNilHandlersReturnNotFound(t *testing.T) {
	mux := New(nil, nil)

	grpcReq := httptest.NewRequest(http.MethodPost, "/service.Method", nil)
	grpcReq.ProtoMajor = 2
	grpcReq.Header.Set("Content-Type", "application/grpc")
	grpcRecorder := httptest.NewRecorder()
	mux.ServeHTTP(grpcRecorder, grpcReq)

	if grpcRecorder.Code != http.StatusNotFound {
		t.Fatalf("gRPC status = %d, want %d", grpcRecorder.Code, http.StatusNotFound)
	}

	httpReq := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	httpRecorder := httptest.NewRecorder()
	mux.ServeHTTP(httpRecorder, httpReq)

	if httpRecorder.Code != http.StatusNotFound {
		t.Fatalf("HTTP status = %d, want %d", httpRecorder.Code, http.StatusNotFound)
	}
}

func TestMuxCustomMatcher(t *testing.T) {
	grpcHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("grpc"))
	})
	httpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("http"))
	})
	mux := New(grpcHandler, httpHandler, WithMatcher(func(r *http.Request) bool {
		return r.URL.Path == "/grpc"
	}))

	req := httptest.NewRequest(http.MethodGet, "/grpc", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, req)

	if got := recorder.Body.String(); got != "grpc" {
		t.Fatalf("custom matcher response = %q, want %q", got, "grpc")
	}
}
