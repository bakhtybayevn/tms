package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/bakhtybayevn/tms/gen/go/shipment/v1"
	"github.com/bakhtybayevn/tms/internal/application/service"
	"github.com/bakhtybayevn/tms/internal/config"
	grpchandler "github.com/bakhtybayevn/tms/internal/infrastructure/grpc/handler"
	"github.com/bakhtybayevn/tms/internal/infrastructure/grpc/interceptor"
	"github.com/bakhtybayevn/tms/internal/infrastructure/postgres"
	"github.com/bakhtybayevn/tms/internal/infrastructure/publisher"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Load config
	cfg := config.Load()

	// Setup structured logger
	logLevel := new(slog.LevelVar)
	switch cfg.LogLevel {
	case "debug":
		logLevel.Set(slog.LevelDebug)
	case "warn":
		logLevel.Set(slog.LevelWarn)
	case "error":
		logLevel.Set(slog.LevelError)
	default:
		logLevel.Set(slog.LevelInfo)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run database migrations
	logger.Info("running database migrations...")
	migrationsDir := getEnvOrDefault("MIGRATIONS_DIR", "migrations")
	if err := postgres.RunMigrations(cfg.DSN(), migrationsDir, logger); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}

	// Connect to PostgreSQL
	pool, err := postgres.NewPool(ctx, cfg.DSN())
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()
	logger.Info("connected to PostgreSQL")

	// Create repositories
	shipmentRepo := postgres.NewShipmentRepository(pool)
	eventRepo := postgres.NewEventRepository(pool)

	// Create event publisher (noop — replace with Kafka for production)
	pub := publisher.NewNoopPublisher(logger)

	// Create service
	svc := service.NewShipmentService(shipmentRepo, eventRepo, pub, logger)

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryRecovery(logger),
			interceptor.UnaryLogging(logger),
		),
	)

	// Register services
	handler := grpchandler.NewShipmentHandler(svc)
	pb.RegisterShipmentServiceServer(grpcServer, handler)

	// Health check
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("shipment.v1.ShipmentService", healthpb.HealthCheckResponse_SERVING)

	// Reflection for grpcurl
	reflection.Register(grpcServer)

	// Start gRPC server
	grpcAddr := ":" + cfg.GRPCPort
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", grpcAddr, err)
	}

	go func() {
		logger.Info("gRPC server starting", "addr", grpcAddr)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server error", "error", err)
		}
	}()

	// Start HTTP gateway
	gwMux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := pb.RegisterShipmentServiceHandlerFromEndpoint(ctx, gwMux, "localhost"+grpcAddr, opts); err != nil {
		return fmt.Errorf("registering gateway: %w", err)
	}

	httpAddr := ":" + cfg.HTTPPort
	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: gwMux,
	}

	go func() {
		logger.Info("HTTP gateway starting", "addr", httpAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP gateway error", "error", err)
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	logger.Info("shutting down gracefully...")

	// Graceful shutdown
	grpcServer.GracefulStop()
	if err := httpServer.Shutdown(context.Background()); err != nil {
		logger.Error("HTTP shutdown error", "error", err)
	}

	logger.Info("server stopped")
	return nil
}

func getEnvOrDefault(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
