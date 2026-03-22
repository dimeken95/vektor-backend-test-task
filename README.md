# Shipment gRPC

Small gRPC service for a take-home task: shipments, status workflow, event history.

## Run locally

Go 1.23+. If you change `.proto`, install `protoc`, `protoc-gen-go`, and `protoc-gen-go-grpc` (command below).

```bash
go run ./cmd/server
```

Default listen address `:50051`, SQLite at `data/shipments.db`. The `data` directory is created automatically when using the default DSN.

### Environment

`SHIPMENT_GRPC_ADDR` — listen address (default `:50051`).

`SHIPMENT_DB_DSN` — SQLite DSN for `modernc.org/sqlite` (default `file:data/shipments.db`).

`SHIPMENT_LOG_LEVEL` — `debug`, `info`, `warn`, or `error`.

`SHIPMENT_LOG_FORMAT` — `text` or `json`. If you set `SHIPMENT_ENV=production` and leave format unset, logs use JSON.

Logging uses `log/slog`.

## Docker

```bash
docker compose up --build
```

Port `50051`, data in volume `shipment-data`.

## Tests

```bash
go test ./...
```

Domain and service tests use an in-memory stub. SQLite integration uses a temp file; gRPC integration runs over `bufconn` with a real DB (see `grpcadapter` and `sqlite` packages).

## Proto → Go

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
mkdir -p api/shipment/v1
protoc -I proto \
  --go_out=api --go_opt=module=vektor-test-task/api \
  --go-grpc_out=api --go-grpc_opt=module=vektor-test-task/api \
  proto/shipment/v1/shipment.proto
```

Or `make proto` if you have `make`.

## Layout

`internal/domain` — model and transition rules; no DB or gRPC.

`internal/application` — service and repository interface.

`internal/infrastructure/sqlite` — persistence.

`internal/infrastructure/grpcadapter` — protobuf ↔ domain, error codes.

`internal/config` — env and logger.

`api/shipment/v1` — generated code.

Timestamps in `.proto` are `int64` UTC milliseconds, not `google.protobuf.Timestamp`, to avoid extra `protoc` include paths.

## Status rules

Start at `PENDING`. Chain: `PICKED_UP` → `IN_TRANSIT` → `DELIVERED`. From `PENDING`, `PICKED_UP`, or `IN_TRANSIT` you can go to `CANCELLED`. Nothing after `DELIVERED` or `CANCELLED`. Re-applying the same status is rejected. Money fields are minor units. `reference_number` is unique.

## grpcurl

```bash
grpcurl -plaintext -d '{"reference_number":"REF-001","origin":"Moscow","destination":"SPb","driver_id":"d1","unit_id":"u1","amount_minor":10000,"driver_revenue_minor":800}' \
  localhost:50051 shipment.v1.ShipmentService/CreateShipment
```

Use the returned `id` for the other RPCs.
