package coremesh

import (
	"net"
	"time"

	"github.com/abhi022002/Coremesh/pkg/service"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"

	as "github.com/aerospike/aerospike-client-go/v8"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type GRPCServer struct {
	server          *grpc.Server
	listener        net.Listener
	healthServer    *health.Server
	client          *as.Client
	stopHealthCheck chan struct{}
}

func NewGRPCServer(
	address string,
	client *as.Client,
	vaultService *service.VaultService,
	recordService *service.RecordService,
) (*GRPCServer, error) {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}

	s := grpc.NewServer()

	healthServer := health.NewServer()
	healthServer.SetServingStatus(
		"",
		grpc_health_v1.HealthCheckResponse_NOT_SERVING,
	)

	coremeshv1.RegisterSchemaServiceServer(s, vaultService)
	coremeshv1.RegisterRecordServiceServer(s, recordService)
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	reflection.Register(s)

	return &GRPCServer{
		server:          s,
		listener:        lis,
		healthServer:    healthServer,
		client:          client,
		stopHealthCheck: make(chan struct{}),
	}, nil
}

func (g *GRPCServer) Start() error {
	go g.monitorHealth()
	return g.server.Serve(g.listener)
}

func (g *GRPCServer) monitorHealth() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			status := grpc_health_v1.HealthCheckResponse_NOT_SERVING

			if g.client.IsConnected() {
				status = grpc_health_v1.HealthCheckResponse_SERVING
			}

			g.healthServer.SetServingStatus("", status)

		case <-g.stopHealthCheck:
			return
		}
	}
}

func (g *GRPCServer) Stop() {
	close(g.stopHealthCheck)

	stopped := make(chan struct{})

	go func() {
		g.server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		g.server.Stop()
		<-stopped
	}
}
