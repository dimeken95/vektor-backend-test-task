# Shipment gRPC

Микросервис для тестового задания: отправления, статусы, история событий по gRPC.

## Запуск локально

Нужен Go 1.23+. Если меняли `.proto`, понадобятся `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc` (ниже есть команда).

```bash
go run ./cmd/server
```

По умолчанию слушает `:50051`, база — `data/shipments.db` (папку `data` создаст сам, если путь дефолтный).

### Переменные окружения

`SHIPMENT_GRPC_ADDR` — адрес, по умолчанию `:50051`.

`SHIPMENT_DB_DSN` — строка подключения SQLite для `modernc.org/sqlite`, по умолчанию `file:data/shipments.db`.

`SHIPMENT_LOG_LEVEL` — `debug`, `info`, `warn`, `error`.

`SHIPMENT_LOG_FORMAT` — `text` или `json`. Если выставить `SHIPMENT_ENV=production` и формат не трогать, логи пойдут в JSON.

Логи через `log/slog`.

## Docker

```bash
docker compose up --build
```

Порт 50051, данные в volume `shipment-data`.

## Тесты

```bash
go test ./...
```

Домен и сервис с заглушкой хранилища — обычные unit-тесты. Отдельно гоняются SQLite на файле во временной директории и полный цикл через gRPC поверх `bufconn` (см. `grpcadapter` и `sqlite`).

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

Или `make proto`, если `make` есть.

## Как устроено

`internal/domain` — модель и правила переходов, без БД и без gRPC.

`internal/application` — сервис и интерфейс репозитория.

`internal/infrastructure/sqlite` — хранение.

`internal/infrastructure/grpcadapter` — protobuf ↔ домен, коды ошибок.

`internal/config` — env и логгер.

`api/shipment/v1` — сгенерированный код.

В `.proto` время — это `int64` миллисекунд UTC, без `google.protobuf.Timestamp`, чтобы не возиться с include-путями у `protoc`.

## Правила по статусам

Старт — `PENDING`. Цепочка: `PICKED_UP` → `IN_TRANSIT` → `DELIVERED`. Из `PENDING`, `PICKED_UP`, `IN_TRANSIT` можно уйти в `CANCELLED`. После `DELIVERED` / `CANCELLED` дальше нельзя. Повтор того же статуса не принимаем. Суммы — целые минорные единицы. `reference_number` уникален.

## grpcurl

```bash
grpcurl -plaintext -d '{"reference_number":"REF-001","origin":"Moscow","destination":"SPb","driver_id":"d1","unit_id":"u1","amount_minor":10000,"driver_revenue_minor":800}' \
  localhost:50051 shipment.v1.ShipmentService/CreateShipment
```

Дальше подставь `id` из ответа в остальные методы.
