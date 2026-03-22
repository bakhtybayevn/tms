package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	pb "github.com/bakhtybayevn/tms/gen/go/shipment/v1"
	"github.com/bakhtybayevn/tms/internal/application/service"
	"github.com/bakhtybayevn/tms/internal/config"
	grpchandler "github.com/bakhtybayevn/tms/internal/infrastructure/grpc/handler"
	"github.com/bakhtybayevn/tms/internal/infrastructure/grpc/interceptor"
	"github.com/bakhtybayevn/tms/internal/infrastructure/postgres"
	"github.com/bakhtybayevn/tms/internal/infrastructure/publisher"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

// initConfig loads application configuration from environment.
func initConfig() *config.Config {
	return config.Load()
}

// initLogger creates a structured JSON logger with the given level.
func initLogger(level string) *slog.Logger {
	logLevel := new(slog.LevelVar)
	switch level {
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
	return logger
}

// initDatabase connects to PostgreSQL with retries, runs migrations, and returns a pool.
func initDatabase(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*pgxpool.Pool, error) {
	const maxRetries = 10
	const retryDelay = 2 * time.Second

	var pool *pgxpool.Pool
	var err error

	for i := range maxRetries {
		pool, err = postgres.NewPool(ctx, cfg.DSN())
		if err == nil {
			break
		}
		logger.Warn("database not ready, retrying...", "attempt", i+1, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryDelay):
		}
	}
	if err != nil {
		return nil, fmt.Errorf("connecting to database after %d attempts: %w", maxRetries, err)
	}

	logger.Info("connected to PostgreSQL")

	migrationsDir := getEnvOrDefault("MIGRATIONS_DIR", "migrations")
	if err := postgres.RunMigrations(cfg.DSN(), migrationsDir, logger); err != nil {
		pool.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return pool, nil
}

// initService creates the application service with all dependencies.
func initService(pool *pgxpool.Pool, cfg *config.Config, logger *slog.Logger) *service.ShipmentService {
	shipmentRepo := postgres.NewShipmentRepository(pool)
	eventRepo := postgres.NewEventRepository(pool)
	pub := publisher.NewNoopPublisher(logger)
	return service.NewShipmentService(shipmentRepo, eventRepo, pub, logger, cfg.CacheTTL)
}

// initGRPCServer creates and configures the gRPC server.
func initGRPCServer(svc *service.ShipmentService, logger *slog.Logger) *grpc.Server {
	metrics := interceptor.NewServerMetrics()

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			metrics.UnaryServerInterceptor(),
			interceptor.UnaryRecovery(logger),
			interceptor.UnaryLogging(logger),
			interceptor.UnaryValidation(),
		),
	)

	metrics.InitializeMetrics(srv)

	pb.RegisterShipmentServiceServer(srv, grpchandler.NewShipmentHandler(svc))

	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(srv, healthSrv)
	healthSrv.SetServingStatus("shipment.v1.ShipmentService", healthpb.HealthCheckResponse_SERVING)

	reflection.Register(srv)

	return srv
}

// initHTTPServer creates the HTTP gateway with Swagger UI.
func initHTTPServer(ctx context.Context, cfg *config.Config) (*http.Server, error) {
	grpcAddr := "localhost:" + cfg.GRPCPort

	gwMux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := pb.RegisterShipmentServiceHandlerFromEndpoint(ctx, gwMux, grpcAddr, opts); err != nil {
		return nil, fmt.Errorf("registering gateway: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", gwMux)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/swagger.json", serveSwagger)
	mux.HandleFunc("/", handleSwaggerUI)

	return &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: mux,
	}, nil
}

func handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/docs" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, swaggerUIHTML)
		return
	}
	http.NotFound(w, r)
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
