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
	cfg := config.Load()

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

	// Database migrations
	migrationsDir := getEnvOrDefault("MIGRATIONS_DIR", "migrations")
	if err := postgres.RunMigrations(cfg.DSN(), migrationsDir, logger); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}

	// PostgreSQL connection pool
	pool, err := postgres.NewPool(ctx, cfg.DSN())
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()
	logger.Info("connected to PostgreSQL")

	// Repositories
	shipmentRepo := postgres.NewShipmentRepository(pool)
	eventRepo := postgres.NewEventRepository(pool)

	// Event publisher (noop — replace with Kafka for production)
	pub := publisher.NewNoopPublisher(logger)

	// Application service
	svc := service.NewShipmentService(shipmentRepo, eventRepo, pub, logger, cfg.CacheTTL)

	// gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryRecovery(logger),
			interceptor.UnaryLogging(logger),
		),
	)

	pb.RegisterShipmentServiceServer(grpcServer, grpchandler.NewShipmentHandler(svc))

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("shipment.v1.ShipmentService", healthpb.HealthCheckResponse_SERVING)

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

	// HTTP gateway + Swagger
	gwMux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := pb.RegisterShipmentServiceHandlerFromEndpoint(ctx, gwMux, "localhost"+grpcAddr, opts); err != nil {
		return fmt.Errorf("registering gateway: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", gwMux)
	mux.HandleFunc("/swagger.json", serveSwagger)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/docs" {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, swaggerUIHTML)
			return
		}
		http.NotFound(w, r)
	})

	httpAddr := ":" + cfg.HTTPPort
	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	go func() {
		logger.Info("HTTP gateway starting", "addr", httpAddr, "swagger", "http://localhost"+httpAddr+"/docs")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP gateway error", "error", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down gracefully...")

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

func serveSwagger(w http.ResponseWriter, r *http.Request) {
	swaggerDir := getEnvOrDefault("SWAGGER_DIR", "api/swagger/shipment/v1")
	http.ServeFile(w, r, swaggerDir+"/shipment.swagger.json")
}

const swaggerUIHTML = `<!DOCTYPE html>
<html>
<head>
  <title>Shipment API - Swagger UI</title>
  <meta charset="utf-8"/>
  <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({
      url: "/swagger.json",
      dom_id: '#swagger-ui',
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
      layout: "BaseLayout"
    });
  </script>
</body>
</html>`
