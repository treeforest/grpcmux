package gateway

import (
	"context"
	"fmt"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// RegisterFromEndpointFunc registers grpc-gateway handlers against a ServeMux.
type RegisterFromEndpointFunc func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error

// Option configures a grpc-gateway ServeMux.
type Option func(*options)

type options struct {
	dialOptions     []grpc.DialOption
	serveMuxOptions []runtime.ServeMuxOption
}

// WithDialOptions appends gRPC dial options used by endpoint registrations.
func WithDialOptions(opts ...grpc.DialOption) Option {
	return func(options *options) {
		options.dialOptions = append(options.dialOptions, opts...)
	}
}

// WithServeMuxOptions appends grpc-gateway ServeMux options.
func WithServeMuxOptions(opts ...runtime.ServeMuxOption) Option {
	return func(options *options) {
		options.serveMuxOptions = append(options.serveMuxOptions, opts...)
	}
}

// WithInsecure configures endpoint registrations to use insecure credentials.
func WithInsecure() Option {
	return WithDialOptions(grpc.WithTransportCredentials(insecure.NewCredentials()))
}

// NewServeMux builds a grpc-gateway ServeMux and applies endpoint registers.
func NewServeMux(ctx context.Context, endpoint string, registers []RegisterFromEndpointFunc, opts ...Option) (*runtime.ServeMux, error) {
	var options options
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}

	mux := runtime.NewServeMux(options.serveMuxOptions...)
	for i, register := range registers {
		if register == nil {
			continue
		}
		if err := register(ctx, mux, endpoint, options.dialOptions); err != nil {
			return nil, fmt.Errorf("register grpc-gateway handler %d: %w", i, err)
		}
	}

	return mux, nil
}
