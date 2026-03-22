# Shipment Tracking gRPC Microservice

A gRPC microservice for managing shipments and tracking status changes during transportation, built with Go and Clean Architecture.

[Русская версия / Russian version](#русская-версия)

---

## Quick Start

### Docker Compose (recommended)

```bash
docker-compose up --build
```

This starts:
- **gRPC server** on `localhost:50051`
- **HTTP/REST gateway** on `localhost:8080`
- **Swagger UI** at `http://localhost:8080/docs`
- **PostgreSQL** on `localhost:5432`

### Running locally

Prerequisites: Go 1.26+, PostgreSQL.

```bash
cp .env.example .env  # adjust if needed
make run
```

## Running Tests

```bash
make test
```

Tests cover:
- **Domain layer**: status FSM transitions (valid/invalid matrix), margin value object, shipment entity lifecycle
- **Application layer**: all use-cases with mock repositories (create, get, list, add event, cancel, duplicates, not found)
- **Cache**: TTL expiry, invalidation, concurrent access (race detector enabled)

## API Documentation

### Swagger UI

Open `http://localhost:8080/docs` in your browser after starting the service.

Raw OpenAPI spec: `http://localhost:8080/swagger.json`

### gRPC (port 50051)

Reflection is enabled — use `grpcurl` for testing:

```bash
# List services
grpcurl -plaintext localhost:50051 list

# Create shipment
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

# Get shipment
grpcurl -plaintext -d '{"id": "<ID>"}' localhost:50051 shipment.v1.ShipmentService/GetShipment

# Add status event
grpcurl -plaintext -d '{
  "shipment_id": "<ID>",
  "new_status": "SHIPMENT_STATUS_PICKED_UP",
  "note": "Driver arrived"
}' localhost:50051 shipment.v1.ShipmentService/AddShipmentEvent

# Get event history
grpcurl -plaintext -d '{"shipment_id": "<ID>"}' localhost:50051 shipment.v1.ShipmentService/GetShipmentEvents

# List shipments (paginated)
grpcurl -plaintext -d '{"page_size": 10}' localhost:50051 shipment.v1.ShipmentService/ListShipments

# Cancel shipment
grpcurl -plaintext -d '{"id": "<ID>", "reason": "Customer cancelled"}' localhost:50051 shipment.v1.ShipmentService/CancelShipment
```

### HTTP/REST Gateway (port 8080)

```bash
# Create
curl -X POST http://localhost:8080/api/v1/shipments \
  -H "Content-Type: application/json" \
  -d '{"reference_number":"SH-002","origin":"Moscow","destination":"Kazan","driver_name":"Petr Petrov","driver_phone":"+7-999-111-2222","driver_license":"DL-99999","unit_number":"UNIT-002","unit_type":"van","shipment_amount":500,"driver_revenue":350}'

# Get
curl http://localhost:8080/api/v1/shipments/<ID>

# List
curl http://localhost:8080/api/v1/shipments?page_size=10

# Add event
curl -X POST http://localhost:8080/api/v1/shipments/<ID>/events \
  -H "Content-Type: application/json" \
  -d '{"new_status":"SHIPMENT_STATUS_PICKED_UP","note":"Picked up"}'

# Get events
curl http://localhost:8080/api/v1/shipments/<ID>/events

# Cancel
curl -X POST http://localhost:8080/api/v1/shipments/<ID>/cancel \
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
    service/             ShipmentService with all use-cases + in-memory cache
    port/                Interfaces (ShipmentRepo, EventRepo, EventPublisher)
  infrastructure/        External adapters
    postgres/            Repository implementations, DB pool, migrations
    grpc/handler/        gRPC handlers (proto <-> domain mapping)
    grpc/interceptor/    Logging and recovery interceptors
    publisher/           NoopPublisher (Kafka-ready interface)
  config/                Environment-based configuration
proto/shipment/v1/       Protobuf service definition
api/swagger/             Generated OpenAPI/Swagger specification
migrations/              SQL migrations (goose)
```

**Key principle**: The domain layer has zero dependencies on infrastructure. Repositories, publishers, and transport are interfaces defined in `port/` and implemented in `infrastructure/`.

### What is buf?

[Buf](https://buf.build) is a modern tool for working with Protocol Buffers. In this project it handles:
- **Linting** (`buf lint`) — enforces protobuf style guidelines (naming, package structure)
- **Code generation** (`buf generate`) — generates Go stubs, gRPC server/client, gateway, and OpenAPI spec from `.proto` files
- **Breaking change detection** (`buf breaking`) — prevents accidental API-breaking changes
- **Dependency management** (`buf.yaml` deps) — manages proto dependencies like `googleapis`

Files: `buf.yaml` (lint/deps config), `buf.gen.yaml` (code generation plugins), `buf.lock` (pinned dependency versions).

### Shipment Status Lifecycle (FSM)

```
pending --> picked_up --> in_transit --> delivered
   |            |              |
   v            v              v
cancelled   cancelled      cancelled
```

- `delivered` and `cancelled` are **terminal states** (no transitions out)
- Invalid transitions return `FailedPrecondition` (gRPC) / `400` (HTTP)
- Every status change is recorded as an immutable `StatusEvent`

### Caching

An in-memory thread-safe cache with configurable TTL (default 30s, via `CACHE_TTL_SECONDS`) is used for `GetShipment` reads:
- **Set** on create and get (cache-aside pattern)
- **Invalidate** on status change and cancellation
- **RWMutex** for concurrent safety (verified with `-race` flag)
- Background goroutine for periodic cleanup of expired entries

### Kafka-Ready Architecture

The `EventPublisher` port defines an interface for publishing shipment events:
```go
type EventPublisher interface {
    PublishStatusChanged(ctx context.Context, event *event.StatusEvent) error
}
```
Currently implemented as `NoopPublisher` (logs events). For production, replace with a Kafka producer — no domain or application code changes needed.

## Design Decisions

| Decision | Rationale |
|----------|-----------|
| **Separate CancelShipment RPC** | Cancellation has semantic meaning (takes a `reason`, may trigger side effects like notifications/refunds). Keeping it separate from `AddShipmentEvent` allows extending cancellation logic independently. |
| **Margin as value object** | The margin calculation (`amount - revenue`) is a business rule with validation (revenue <= amount >= 0). Encapsulating it ensures invariants. |
| **Cursor-based pagination** | Offset pagination degrades to O(n). Cursor-based using `(created_at, id)` is O(1) regardless of depth. |
| **NUMERIC(12,2) for money** | Avoids floating-point precision issues in PostgreSQL. |
| **pgx without ORM** | Two tables — raw SQL is simpler, more predictable, no abstraction leakage. |
| **goose for migrations** | Simple SQL-based, up/down support, integrates with pgx driver. |

## Assumptions

1. **Reference numbers are unique** — duplicates return `AlreadyExists`.
2. **Status transitions are strict** — skipping states (e.g., pending -> delivered) is rejected.
3. **Cancellation is irreversible** — once cancelled, a shipment cannot be re-activated.
4. **Delivered shipments cannot be cancelled** — delivery is a final terminal state.
5. **Events are immutable** — once created, never modified or deleted.
6. **Financial precision** — `NUMERIC(12,2)` in DB, `float64` in Go for simplicity.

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
| `SWAGGER_DIR` | `api/swagger/shipment/v1` | Path to Swagger JSON |
| `CACHE_TTL_SECONDS` | `30` | Cache TTL in seconds |

## Tech Stack

- **Go 1.26**
- **gRPC + Protocol Buffers** — transport
- **gRPC-Gateway** — HTTP/REST proxy
- **Swagger/OpenAPI** — API documentation
- **PostgreSQL 16** — database
- **pgx v5** — driver (no CGO)
- **goose v3** — migrations
- **slog** — structured logging (stdlib)
- **buf** — protobuf tooling
- **Docker + docker-compose**

---

## Русская версия

# Микросервис отслеживания отправок (gRPC)

gRPC микросервис для управления отправками и отслеживания изменений статусов при транспортировке. Построен на Go с использованием Clean Architecture.

## Быстрый старт

### Docker Compose (рекомендуется)

```bash
docker-compose up --build
```

Запускается:
- **gRPC сервер** на `localhost:50051`
- **HTTP/REST шлюз** на `localhost:8080`
- **Swagger UI** на `http://localhost:8080/docs`
- **PostgreSQL** на `localhost:5432`

### Локальный запуск

Требования: Go 1.26+, PostgreSQL.

```bash
cp .env.example .env  # при необходимости измените
make run
```

## Запуск тестов

```bash
make test
```

Покрытие:
- **Доменный слой**: FSM переходов статусов (валидные/невалидные), value object маржи, жизненный цикл сущности
- **Слой приложения**: все use-cases с mock-репозиториями (создание, получение, список, добавление события, отмена, дубликаты, not found)
- **Кэш**: TTL, инвалидация, конкурентный доступ (race detector)

## Документация API

### Swagger UI

Откройте `http://localhost:8080/docs` в браузере после запуска сервиса.

### gRPC (порт 50051)

Reflection включен — используйте `grpcurl`:

```bash
# Список сервисов
grpcurl -plaintext localhost:50051 list

# Создать отправку
grpcurl -plaintext -d '{
  "reference_number": "SH-001",
  "origin": "Москва",
  "destination": "Санкт-Петербург",
  "driver_name": "Иван Иванов",
  "driver_phone": "+7-999-123-4567",
  "driver_license": "DL-12345",
  "unit_number": "UNIT-001",
  "unit_type": "truck",
  "shipment_amount": 1000,
  "driver_revenue": 700
}' localhost:50051 shipment.v1.ShipmentService/CreateShipment

# Добавить событие статуса
grpcurl -plaintext -d '{
  "shipment_id": "<ID>",
  "new_status": "SHIPMENT_STATUS_PICKED_UP",
  "note": "Водитель прибыл"
}' localhost:50051 shipment.v1.ShipmentService/AddShipmentEvent

# Отменить отправку
grpcurl -plaintext -d '{"id": "<ID>", "reason": "Клиент отменил"}' localhost:50051 shipment.v1.ShipmentService/CancelShipment
```

### HTTP/REST шлюз (порт 8080)

```bash
# Создать
curl -X POST http://localhost:8080/api/v1/shipments \
  -H "Content-Type: application/json" \
  -d '{"reference_number":"SH-002","origin":"Москва","destination":"Казань","driver_name":"Пётр Петров","driver_phone":"+7-999-111-2222","driver_license":"DL-99999","unit_number":"UNIT-002","unit_type":"van","shipment_amount":500,"driver_revenue":350}'

# Получить
curl http://localhost:8080/api/v1/shipments/<ID>

# Список
curl http://localhost:8080/api/v1/shipments?page_size=10
```

## Архитектура

### Clean Architecture (Гексагональная)

```
cmd/server/              Точка входа, DI, graceful shutdown
internal/
  domain/                Чистая бизнес-логика, без внешних зависимостей
    shipment/            Агрегат Shipment, FSM статусов, Value Object маржи
    event/               Сущность StatusEvent
  application/           Оркестрация use-cases
    service/             ShipmentService + in-memory кэш
    port/                Интерфейсы (ShipmentRepo, EventRepo, EventPublisher)
  infrastructure/        Внешние адаптеры
    postgres/            Реализация репозиториев, пул соединений, миграции
    grpc/handler/        gRPC обработчики (маппинг proto <-> domain)
    grpc/interceptor/    Interceptors логирования и recovery
    publisher/           NoopPublisher (интерфейс готов к Kafka)
  config/                Конфигурация через переменные окружения
proto/shipment/v1/       Определение protobuf сервиса
api/swagger/             Сгенерированная OpenAPI спецификация
migrations/              SQL миграции (goose)
```

### Жизненный цикл статусов (FSM)

```
pending --> picked_up --> in_transit --> delivered
   |            |              |
   v            v              v
cancelled   cancelled      cancelled
```

- `delivered` и `cancelled` — **терминальные** состояния
- Невалидный переход возвращает `FailedPrecondition` (gRPC) / `400` (HTTP)
- Каждое изменение статуса записывается как иммутабельный `StatusEvent`

### Что такое buf?

[Buf](https://buf.build) — инструмент для работы с Protocol Buffers:
- **Линтинг** (`buf lint`) — проверка стиля proto-файлов
- **Кодогенерация** (`buf generate`) — Go stubs, gRPC, gateway, OpenAPI
- **Детекция ломающих изменений** (`buf breaking`)
- **Управление зависимостями** (googleapis и др.)

### Кэширование

In-memory кэш с TTL (30с) для `GetShipment`:
- Потокобезопасный (RWMutex), проверен race detector
- Инвалидация при изменении статуса и отмене
- Фоновая очистка просроченных записей

### Архитектура готова к Kafka

Интерфейс `EventPublisher` позволяет заменить `NoopPublisher` на Kafka-продюсер без изменения доменного или application-кода.

## Проектные решения

| Решение | Обоснование |
|---------|-------------|
| Отдельный RPC `CancelShipment` | Отмена имеет семантическое значение (причина, возможные side effects). |
| Margin как value object | Бизнес-правило с валидацией (revenue <= amount >= 0). |
| Cursor-based пагинация | Offset — O(n), cursor — O(1) при любой глубине. |
| NUMERIC(12,2) для денег | Избежание проблем точности float в PostgreSQL. |
| pgx без ORM | 2 таблицы — raw SQL проще и предсказуемее. |
| goose для миграций | Простые SQL миграции с поддержкой up/down. |

## Допущения

1. Референс-номера уникальны — дубликаты возвращают `AlreadyExists`.
2. Переходы статусов строгие — пропуск состояний запрещён.
3. Отмена необратима — отменённую отправку нельзя реактивировать.
4. Доставленные отправки нельзя отменить — доставка финальна.
5. События иммутабельны — создаются один раз, не изменяются.
6. Финансовая точность — `NUMERIC(12,2)` в БД, `float64` в Go.
