# Testing Guide

## Unit Tests (no database needed)

```bash
make test
```

This runs all domain and application tests with the race detector enabled.

Expected output: all tests PASS (status FSM, margin, shipment entity, service use-cases, cache).

---

## Integration Testing (full service)

### Option A: Docker Compose (recommended)

```bash
docker-compose up --build
```

Wait for `gRPC server starting` and `HTTP gateway starting` in the logs.

### Option B: Local (requires PostgreSQL)

```bash
# Start PostgreSQL
docker run -d --name tms-pg \
  -e POSTGRES_DB=tms \
  -e POSTGRES_USER=tms \
  -e POSTGRES_PASSWORD=tms \
  -p 5432:5432 \
  postgres:16-alpine

# Wait a few seconds, then run the service
cp .env.example .env
make run
```

---

## Step-by-Step API Test Scenario

Once the service is running, follow these steps to test the full shipment lifecycle.

### 1. Open Swagger UI

Open http://localhost:8080/docs in your browser. You can execute all requests from there.

Alternatively, use `curl` commands below.

### 2. Create a Shipment

```bash
curl -s -X POST http://localhost:8080/api/v1/shipments \
  -H "Content-Type: application/json" \
  -d '{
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
  }' | jq .
```

**Expected**: status 200, `current_status` = `SHIPMENT_STATUS_PENDING`, `margin` = 300.

Save the `id` from the response — you'll need it for the next steps.

### 3. Get the Shipment

```bash
curl -s http://localhost:8080/api/v1/shipments/<ID> | jq .
```

**Expected**: the shipment you just created.

### 4. Transition: pending -> picked_up

```bash
curl -s -X POST http://localhost:8080/api/v1/shipments/<ID>/events \
  -H "Content-Type: application/json" \
  -d '{
    "new_status": "SHIPMENT_STATUS_PICKED_UP",
    "note": "Driver arrived at warehouse"
  }' | jq .
```

**Expected**: status 200, event with `SHIPMENT_STATUS_PICKED_UP`.

### 5. Transition: picked_up -> in_transit

```bash
curl -s -X POST http://localhost:8080/api/v1/shipments/<ID>/events \
  -H "Content-Type: application/json" \
  -d '{
    "new_status": "SHIPMENT_STATUS_IN_TRANSIT",
    "note": "On the road"
  }' | jq .
```

### 6. View Event History

```bash
curl -s http://localhost:8080/api/v1/shipments/<ID>/events | jq .
```

**Expected**: 3 events (pending, picked_up, in_transit) ordered by time.

### 7. Transition: in_transit -> delivered

```bash
curl -s -X POST http://localhost:8080/api/v1/shipments/<ID>/events \
  -H "Content-Type: application/json" \
  -d '{
    "new_status": "SHIPMENT_STATUS_DELIVERED",
    "note": "Package delivered to recipient"
  }' | jq .
```

### 8. Test Invalid Transition (should fail)

```bash
curl -s -X POST http://localhost:8080/api/v1/shipments/<ID>/events \
  -H "Content-Type: application/json" \
  -d '{
    "new_status": "SHIPMENT_STATUS_PENDING",
    "note": "Try to revert"
  }' | jq .
```

**Expected**: error 400, message contains "invalid status transition".

### 9. Test Duplicate Reference (should fail)

```bash
curl -s -X POST http://localhost:8080/api/v1/shipments \
  -H "Content-Type: application/json" \
  -d '{
    "reference_number": "SH-001",
    "origin": "A",
    "destination": "B",
    "driver_name": "Test",
    "driver_phone": "+1",
    "driver_license": "DL",
    "unit_number": "U1",
    "unit_type": "truck",
    "shipment_amount": 100,
    "driver_revenue": 50
  }' | jq .
```

**Expected**: error 409, "already exists".

### 10. Test Cancellation

Create a new shipment first, then cancel it:

```bash
# Create
curl -s -X POST http://localhost:8080/api/v1/shipments \
  -H "Content-Type: application/json" \
  -d '{
    "reference_number": "SH-CANCEL-TEST",
    "origin": "A",
    "destination": "B",
    "driver_name": "Test",
    "driver_phone": "+1",
    "driver_license": "DL",
    "unit_number": "U1",
    "unit_type": "truck",
    "shipment_amount": 100,
    "driver_revenue": 50
  }' | jq .

# Cancel (use the ID from above)
curl -s -X POST http://localhost:8080/api/v1/shipments/<ID>/cancel \
  -H "Content-Type: application/json" \
  -d '{"reason": "Customer changed their mind"}' | jq .
```

**Expected**: `current_status` = `SHIPMENT_STATUS_CANCELLED`.

### 11. List Shipments (pagination)

```bash
curl -s "http://localhost:8080/api/v1/shipments?page_size=10" | jq .
```

**Expected**: array of shipments with `next_page_token` if more pages exist.

---

## gRPC Testing (with grpcurl)

```bash
# List services
grpcurl -plaintext localhost:50051 list

# Health check
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check

# Create shipment via gRPC
grpcurl -plaintext -d '{
  "reference_number": "SH-GRPC-001",
  "origin": "Moscow",
  "destination": "Kazan",
  "driver_name": "Petr",
  "driver_phone": "+7-111",
  "driver_license": "DL-999",
  "unit_number": "U-99",
  "unit_type": "van",
  "shipment_amount": 500,
  "driver_revenue": 300
}' localhost:50051 shipment.v1.ShipmentService/CreateShipment
```

---

## Cleanup

```bash
# Stop and remove containers
docker-compose down -v

# Or if using standalone PostgreSQL
docker stop tms-pg && docker rm tms-pg
```
