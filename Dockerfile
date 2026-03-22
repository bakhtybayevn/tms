# Stage 1: Build
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server

# Stage 2: Run
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=builder /server /server
COPY migrations/ /migrations/

ENV MIGRATIONS_DIR=/migrations

EXPOSE 50051 8080

ENTRYPOINT ["/server"]
