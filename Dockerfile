FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server

FROM alpine:3.21

RUN apk add --no-cache ca-certificates

COPY --from=builder /server /server
COPY migrations/ /migrations/
COPY api/swagger/ /api/swagger/

ENV MIGRATIONS_DIR=/migrations
ENV SWAGGER_DIR=/api/swagger/shipment/v1

EXPOSE 50051 8080

ENTRYPOINT ["/server"]
