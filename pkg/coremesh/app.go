package coremesh

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abhi022002/Coremesh/pkg/config"
	asdb "github.com/abhi022002/Coremesh/pkg/db/aerospike"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"
	"github.com/abhi022002/Coremesh/pkg/service"
	"github.com/abhi022002/Coremesh/pkg/validation"

	as "github.com/aerospike/aerospike-client-go/v8"
)

type App struct {
	grpcServer *GRPCServer
	httpServer *HTTPServer
	client     *as.Client
	grpcPort   string
	httpPort   string
}

func NewApp(cfg *config.Config) (*App, error) {
	grpcPort := fmt.Sprintf("%d", cfg.Server.GRPC.Port)
	httpPort := fmt.Sprintf("%d", cfg.Server.HTTP.Port)

	client, err := asdb.New(cfg.Aerospike)
	if err != nil {
		return nil, fmt.Errorf("initialize aerospike: %w", err)
	}

	db := dbservice.NewDBService(client)
	validator := validation.NewValidator()

	vaultService := service.NewVaultService(
		db,
		validator,
		cfg.Aerospike.Namespace,
	)

	recordService := service.NewRecordService()

	grpcServer, err := NewGRPCServer(
		":"+grpcPort,
		client,
		vaultService,
		recordService,
	)
	if err != nil {
		client.Close()
		return nil, err
	}

	httpServer, err := NewHTTPServer(":"+httpPort, "localhost:"+grpcPort)
	if err != nil {
		grpcServer.Stop()
		client.Close()
		return nil, err
	}

	return &App{
		grpcServer: grpcServer,
		httpServer: httpServer,
		client:     client,
		grpcPort:   grpcPort,
		httpPort:   httpPort,
	}, nil
}

func (a *App) Run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 2)

	go func() {
		log.Printf("Coremesh gRPC server listening on :%s", a.grpcPort)
		if err := a.grpcServer.Start(); err != nil {
			serverErr <- fmt.Errorf("gRPC server error: %w", err)
		}
	}()

	go func() {
		if err := a.httpServer.Start(); err != nil &&
			err != http.ErrServerClosed {
			serverErr <- fmt.Errorf("HTTP server error: %w", err)
		}
	}()

	var runErr error

	select {
	case <-ctx.Done():
		log.Println("Shutting down servers...")
	case err := <-serverErr:
		log.Printf("Server failed: %v", err)
		runErr = err
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := a.httpServer.Stop(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	a.grpcServer.Stop()
	a.client.Close()

	log.Println("Coremesh shutdown complete")
	return runErr
}
