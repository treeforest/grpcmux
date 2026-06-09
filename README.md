# grpcmux

`grpcmux` serves gRPC and HTTP from one Go HTTP server.

It is intentionally small: the main package only decides whether a request is
gRPC or regular HTTP. Logging, recovery, validation, CORS, authentication, and
other middleware are configured by the caller on the gRPC server, Gin engine, or
HTTP handler wrappers.

## Install

```bash
go get github.com/treeforest/grpcmux
```

## Basic Usage

```go
package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/treeforest/grpcmux"
	"google.golang.org/grpc"
)

func main() {
	grpcServer := grpc.NewServer()
	// pb.RegisterExampleServiceServer(grpcServer, service)

	httpMux := http.NewServeMux()
	httpMux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	server := grpcmux.NewServer(":8080", grpcServer, httpMux)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}

	_ = server.Shutdown(context.Background())
}
```

`NewServer` enables h2c so cleartext HTTP/2 gRPC requests and regular HTTP
requests can share the same address.

## Gin

Gin can be used directly because `*gin.Engine` implements `http.Handler`.

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/treeforest/grpcmux"
	"google.golang.org/grpc"
)

func main() {
	grpcServer := grpc.NewServer()

	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) {
		c.String(200, "ok")
	})

	server := grpcmux.NewServer(":8080", grpcServer, router)
	log.Fatal(server.ListenAndServe())
}
```

Use normal Gin middleware for HTTP behavior, including CORS:

```go
router.Use(cors.Default())
```

## grpc-gateway

The `gateway` subpackage is optional. It builds a `runtime.ServeMux`, then the
resulting mux can be passed to `grpcmux.NewServer` as the HTTP handler.

```go
package main

import (
	"context"
	"log"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/treeforest/grpcmux"
	"github.com/treeforest/grpcmux/gateway"
	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()
	grpcServer := grpc.NewServer()

	gwMux, err := gateway.NewServeMux(ctx, "localhost:8080", []gateway.RegisterFromEndpointFunc{
		func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
			// return pb.RegisterExampleServiceHandlerFromEndpoint(ctx, mux, endpoint, opts)
			return nil
		},
	}, gateway.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}

	server := grpcmux.NewServer(":8080", grpcServer, gwMux)
	log.Fatal(server.ListenAndServe())
}
```

`gateway.WithInsecure()` must be selected explicitly. For TLS or custom dialing,
use `gateway.WithDialOptions(...)`.

## TLS and h2c

- `ListenAndServe` accepts cleartext HTTP/1.1 and h2c HTTP/2.
- `ListenAndServeTLS` delegates to `http.Server.ListenAndServeTLS`.
- For custom HTTP/2 settings, pass `grpcmux.WithHTTP2Server(&http2.Server{...})`.
- For a preconfigured `http.Server`, pass `grpcmux.WithHTTPServer(server)`.

## Request Matching

By default, a request is routed to the gRPC handler when:

- `r.ProtoMajor == 2`
- `Content-Type` starts with `application/grpc`, ignoring case and parameters

Override the behavior when needed:

```go
server := grpcmux.NewServer(
	":8080",
	grpcServer,
	httpHandler,
	grpcmux.WithServerMatcher(func(r *http.Request) bool {
		return grpcmux.IsGRPCRequest(r)
	}),
)
```

## Middleware

`grpcmux` does not install middleware automatically.

- gRPC middleware belongs in `grpc.NewServer(...)`.
- HTTP middleware belongs around the HTTP handler or inside Gin.
- CORS belongs in HTTP middleware, for example `gin-contrib/cors`.

## License

Apache License 2.0
