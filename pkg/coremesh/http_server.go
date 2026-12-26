package coremesh

import (
	"context"
	"net"
	"net/http"

	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type HTTPServer struct {
	server   *http.Server
	listener net.Listener
}

func NewHTTPServer(address string, grpcAddress string) (*HTTPServer, error) {
	mux := runtime.NewServeMux()

	dialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	err := coremeshv1.RegisterSchemaServiceHandlerFromEndpoint(
		context.Background(),
		mux,
		grpcAddress,
		dialOptions,
	)
	if err != nil {
		return nil, err
	}

	err = coremeshv1.RegisterRecordServiceHandlerFromEndpoint(
		context.Background(),
		mux,
		grpcAddress,
		dialOptions,
	)
	if err != nil {
		return nil, err
	}

	srv := &http.Server{
		Addr:    address,
		Handler: mux,
	}

	return &HTTPServer{
		server: srv,
	}, nil
}

func (s *HTTPServer) Start() error {
	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return err
	}

	s.listener = listener
	return s.server.Serve(listener)
}

func (s *HTTPServer) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
