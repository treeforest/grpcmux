package gateway

import (
	"context"
	"errors"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func TestNewServeMuxRegistersInOrder(t *testing.T) {
	var calls []string
	registers := []RegisterFromEndpointFunc{
		func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
			if endpoint != "localhost:8080" {
				t.Fatalf("endpoint = %q, want %q", endpoint, "localhost:8080")
			}
			if len(opts) != 1 {
				t.Fatalf("dial opts len = %d, want %d", len(opts), 1)
			}
			calls = append(calls, "first")
			return nil
		},
		func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
			calls = append(calls, "second")
			return nil
		},
	}

	mux, err := NewServeMux(context.Background(), "localhost:8080", registers, WithInsecure())
	if err != nil {
		t.Fatalf("NewServeMux: %v", err)
	}
	if mux == nil {
		t.Fatal("mux is nil")
	}
	if len(calls) != 2 || calls[0] != "first" || calls[1] != "second" {
		t.Fatalf("calls = %#v, want first, second", calls)
	}
}

func TestNewServeMuxSkipsNilRegisters(t *testing.T) {
	mux, err := NewServeMux(context.Background(), "localhost:8080", []RegisterFromEndpointFunc{nil})
	if err != nil {
		t.Fatalf("NewServeMux: %v", err)
	}
	if mux == nil {
		t.Fatal("mux is nil")
	}
}

func TestNewServeMuxReturnsRegisterError(t *testing.T) {
	wantErr := errors.New("register failed")
	registers := []RegisterFromEndpointFunc{
		func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
			return wantErr
		},
	}

	_, err := NewServeMux(context.Background(), "localhost:8080", registers)
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestNewServeMuxAppliesServeMuxOptions(t *testing.T) {
	called := false
	option := runtime.ServeMuxOption(func(mux *runtime.ServeMux) {
		called = true
	})

	mux, err := NewServeMux(context.Background(), "localhost:8080", nil, WithServeMuxOptions(option))
	if err != nil {
		t.Fatalf("NewServeMux: %v", err)
	}
	if mux == nil {
		t.Fatal("mux is nil")
	}

	if !called {
		t.Fatal("ServeMux option was not applied")
	}
}
