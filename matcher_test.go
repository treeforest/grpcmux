package grpcmux

import (
	"net/http"
	"testing"
)

func TestIsGRPCRequest(t *testing.T) {
	tests := []struct {
		name        string
		protoMajor  int
		contentType string
		want        bool
	}{
		{name: "grpc", protoMajor: 2, contentType: "application/grpc", want: true},
		{name: "grpc proto", protoMajor: 2, contentType: "application/grpc+proto", want: true},
		{name: "grpc with params", protoMajor: 2, contentType: "application/grpc; charset=utf-8", want: true},
		{name: "grpc case insensitive", protoMajor: 2, contentType: "Application/GRPC", want: true},
		{name: "http1 grpc", protoMajor: 1, contentType: "application/grpc", want: false},
		{name: "json", protoMajor: 2, contentType: "application/json", want: false},
		{name: "empty", protoMajor: 2, contentType: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &http.Request{
				ProtoMajor: tt.protoMajor,
				Header:     make(http.Header),
			}
			req.Header.Set("Content-Type", tt.contentType)

			if got := IsGRPCRequest(req); got != tt.want {
				t.Fatalf("IsGRPCRequest() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsGRPCRequestNil(t *testing.T) {
	if IsGRPCRequest(nil) {
		t.Fatal("IsGRPCRequest(nil) = true, want false")
	}
}
