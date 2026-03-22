# Shipment Tracking gRPC Microservice

A gRPC microservice for managing shipments and tracking status changes during transportation, built with Go and Clean Architecture.

## Quick Start

### Using Docker Compose (recommended)

```bash
docker-compose up --build
```

This starts:
- **gRPC server** on `localhost:50051`
- **HTTP/REST gateway** on `localhost:8080`
- **PostgreSQL** on `localhost:5432`

### Running locally

Prerequisites: Go 1.23+, PostgreSQL running locally.

```bash
# Set environment variables (or use defaults)
export DB_HOST=localhost DB_PORT=5432 DB_USER=tms DB_PASSWORD=tms DB_NAME=tms

# Run migrations and start server
make run
```

## Running Tests

```bash
make test
```

Tests cover:
- **Domain layer**: status FSM transitions (valid/invalid matrix), margin value object, shipment entity lifecycle
- **Application layer**: all use-cases with mock repositories (create, get, list, add event, cancel, duplicates, not found)

## API

### gRPC (port 50051)

Use `grpcurl` for testing (reflection is enabled):

```bash
# List available services
grpcurl -plaintext localhost:50051 list

# Create a shipment
grpcurl -plaintext -d '{
  "reference_number": "SH-001",
  "origin": "Moscow",
  "destination": "Saint Petersburg",
  "driver_name": "Ivan Ivanov",
  "driver_phone": "+7-999-123-4567",
  "driver_license": "DL-12345",
  "unit_number": "UNIT-001",
  "unit_type": "truck",
  "shipment_amount": 1000,
  "driver_revenue": 700
}' localhost:50051 shipment.v1.ShipmentService/CreateShipment

# Get a shipment
grpcurl -plaintext -d '{"id": "<shipment-id>"}' \
  localhost:50051 shipment.v1.ShipmentService/GetShipment

# Add status event (transition to picked_up)
grpcurl -plaintext -d '{
  "shipment_id": "<shipment-id>",
  "new_status": "SHIPMENT_STATUS_PICKED_UP",
  "note": "Driver arrived at warehouse"
}' localhost:50051 shipment.v1.ShipmentService/AddShipmentEvent

# Get event history
grpcurl -plaintext -d '{"shipment_id": "<shipment-id>"}' \
  localhost:50051 shipment.v1.ShipmentService/GetShipmentEvents

# List shipments (paginated)
grpcurl -plaintext -d '{"page_size": 10}' \
  localhost:50051 shipment.v1.ShipmentService/ListShipments

# Cancel a shipment
grpcurl -plaintext -d '{"id": "<shipment-id>", "reason": "Customer cancelled"}' \
  localhost:50051 shipment.v1.ShipmentService/CancelShipment
```

### HTTP/REST Gateway (port 8080)

```bash
# Create shipment
curl -X POST http://localhost:8080/api/v1/shipments \
  -H "Content-Type: application/json" \
  -d '{"reference_number":"SH-002","origin":"Moscow","destination":"Kazan","driver_name":"Petr Petrov","driver_phone":"+7-999-111-2222","driver_license":"DL-99999","unit_number":"UNIT-002","unit_type":"van","shipment_amount":500,"driver_revenue":350}'

# Get shipment
curl http://localhost:8080/api/v1/shipments/<shipment-id>

# List shipments
curl http://localhost:8080/api/v1/shipments?page_size=10

# Add event
curl -X POST http://localhost:8080/api/v1/shipments/<shipment-id>/events \
  -H "Content-Type: application/json" \
  -d '{"new_status":"SHIPMENT_STATUS_PICKED_UP","note":"Picked up"}'

# Get events
curl http://localhost:8080/api/v1/shipments/<shipment-id>/events

# Cancel
curl -X POST http://localhost:8080/api/v1/shipments/<shipment-id>/cancel \
  -H "Content-Type: application/json" \
  -d '{"reason":"No longer needed"}'
```

## Architecture

### Clean Architecture (Hexagonal)

```
cmd/server/              Entry point, DI wiring, graceful shutdown
internal/
  domain/                Pure business logic, no external dependencies
    shipment/            Shipment aggregate, Status FSM, Margin value object
    event/               StatusEvent entity
  application/           Use-case orchestration
    service/             ShipmentService with all use-cases
    port/                Interfaces (ShipmentRepo, EventRepo, EventPublisher)
  infrastructure/        External adapters
    postgres/            Repository implementations, DB pool, migrations
    grpc/handler/        gRPC handlers (proto <-> domain mapping)
    grpc/interceptor/    Logging and recovery interceptors
    publisher/           NoopPublisher (Kafka-ready interface)
  config/                Environment-based configuration
proto/shipment/v1/       Protobuf service definition
migrations/              SQL migrations (goose)
```

**Key principle**: The domain layer has zero dependencies on infrastructure. Repositories, publishers, and transport are interfaces defined in the `port/` package and implemented in `infrastructure/`.

### Shipment Status Lifecycle (FSM)

```
pending --> picked_up --> in_transit --> delivered
   |            |              |
   v            v              v
cancelled   cancelled      cancelled
```

- `delivered` and `cancelled` are **terminal states** (no further transitions)
- Invalid transitions return `FailedPrecondition` (gRPC) / `400` (HTTP)
- Every status change is recorded as an immutable `StatusEvent`

### RPC Methods

| Method | gRPC | HTTP |
|--------|------|------|
| CreateShipment | unary | `POST /api/v1/shipments` |
| GetShipment | unary | `GET /api/v1/shipments/{id}` |
| ListShipments | unary | `GET /api/v1/shipments` |
| AddShipmentEvent | unary | `POST /api/v1/shipments/{id}/events` |
| GetShipmentEvents | unary | `GET /api/v1/shipments/{id}/events` |
| CancelShipment | unary | `POST /api/v1/shipments/{id}/cancel` |

## Design Decisions

### Why CancelShipment is a separate RPC
Cancellation is a domain concept with semantic meaning beyond a generic status change. It takes a `reason` parameter and in production would trigger side effects (notifications, refund processing). Separating it allows extending cancellation logic without modifying the generic `AddShipmentEvent` flow.

### Why Margin is a value object
The margin calculation (`shipment_amount - driver_revenue`) is a business rule with validation (revenue cannot exceed amount, both must be non-negative). Encapsulating it ensures consistency and testability.

### Why cursor-based pagination
Offset pagination degrades to O(n) as offset grows. Cursor-based pagination using `WHERE (created_at, id) < (cursor_created_at, cursor_id)` is O(1) regardless of page depth.

### Why NUMERIC(12,2) for financial fields
Floating-point types (FLOAT, DOUBLE) cause precision issues with monetary values. `NUMERIC(12,2)` ensures exact decimal arithmetic in PostgreSQL.

### Why NoopPublisher (Kafka-ready)
The `EventPublisher` port defines an interface for publishing events to an external bus. Currently implemented as a no-op logger, it can be replaced with a Kafka producer without modifying domain or application logic. This demonstrates scalability thinking without adding unnecessary complexity.

### Why goose for migrations
Goose provides simple SQL-based migrations with up/down support, versioning, and no code generation. It integrates cleanly with the pgx driver.

## Assumptions

1. **Reference numbers are unique** — attempting to create a shipment with a duplicate reference returns `AlreadyExists`.
2. **Status transitions are strict** — only the transitions defined in the FSM are allowed. Skipping states (e.g., pending -> delivered) is rejected.
3. **Cancellation is irreversible** — once cancelled, a shipment cannot be re-activated.
4. **Delivered shipments cannot be cancelled** — delivery is a final terminal state.
5. **Events are immutable** — once created, status events are never modified or deleted.
6. **Pagination uses cursor-based approach** — the `page_token` is the ID of the last item from the previous page.
7. **Financial precision** — amounts are stored as `NUMERIC(12,2)` in the database for precision, while Go uses `float64` for simplicity in the domain layer.

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `GRPC_PORT` | `50051` | gRPC server port |
| `HTTP_PORT` | `8080` | HTTP gateway port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `tms` | PostgreSQL user |
| `DB_PASSWORD` | `tms` | PostgreSQL password |
| `DB_NAME` | `tms` | PostgreSQL database name |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `MIGRATIONS_DIR` | `migrations` | Path to SQL migration files |

## Tech Stack

- **Go 1.23** — language
- **gRPC + Protocol Buffers** — transport layer
- **gRPC-Gateway** — HTTP/REST proxy
- **PostgreSQL 16** — database
- **pgx v5** — PostgreSQL driver (no CGO)
- **goose v3** — database migrations
- **slog** — structured logging (stdlib)
- **Docker + docker-compose** — containerization
- **buf** — protobuf tooling and linting
