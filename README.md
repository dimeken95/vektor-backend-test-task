# Shipment Tracking gRPC Service

Тестовое задание: микросервис учёта отправлений и истории смены статусов по gRPC.

## Запуск

Требования: Go 1.23+, при изменении `.proto` — `protoc` и плагины `protoc-gen-go`, `protoc-gen-go-grpc` (см. ниже).

```bash
go run ./cmd/server
```

По умолчанию слушает `:50051`, SQLite-файл — `data/shipments.db` (каталог `data` создаётся автоматически).

Переменные окружения:

- `SHIPMENT_GRPC_ADDR` — адрес прослушивания (например `:9090`).
- `SHIPMENT_DB_DSN` — DSN для драйвера `modernc.org/sqlite` (например `file:data/shipments.db`).

## Тесты

```bash
go test ./...
```

Доменные правила переходов статусов покрыты в `internal/domain`.

## Генерация кода из Proto

После правок в `proto/shipment/v1/shipment.proto`:

```bash
# плагины в PATH (обычно $(go env GOPATH)/bin)
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

mkdir -p api/shipment/v1   # Linux/macOS; в PowerShell: New-Item -ItemType Directory -Force -Path api/shipment/v1
protoc -I proto \
  --go_out=api --go_opt=module=vektor-test-task/api \
  --go-grpc_out=api --go-grpc_opt=module=vektor-test-task/api \
  proto/shipment/v1/shipment.proto
```

На Windows при установленном `make` можно вызвать `make proto` (см. `Makefile`).

## Архитектура

- **`internal/domain`** — сущности `Shipment` / `StatusEvent`, граф допустимых переходов, ошибки. Не зависит от gRPC и БД.
- **`internal/application`** — сценарии и порт `Repository`; оркестрация без деталей хранения.
- **`internal/infrastructure/sqlite`** — реализация репозитория (SQLite, транзакции при создании и при добавлении события).
- **`internal/infrastructure/grpcadapter`** — маппинг protobuf ↔ домен, коды gRPC.
- **`api/shipment/v1`** — сгенерированные типы и сервис из `.proto`.
- **`cmd/server`** — сборка зависимостей и запуск gRPC-сервера.

## Допущения и правила

1. **Статусы** (как в proto): `PENDING` (начальный) → `PICKED_UP` → `IN_TRANSIT` → `DELIVERED`; из `PENDING`, `PICKED_UP`, `IN_TRANSIT` допустим переход в `CANCELLED`. Терминальные: `DELIVERED`, `CANCELLED`.
2. **Повтор того же статуса** отклоняется (`ErrDuplicateStatus`). Переход в `PENDING` после создания запрещён.
3. **Деньги** хранятся как целые **минорные единицы** (`amount_minor`, `driver_revenue_minor`).
4. **Время в API** — Unix-миллисекунды в UTC; в `AddStatusEvent` нулевое значение означает «сейчас» (по часам сервиса).
5. **`reference_number`** уникален в БД.
6. В `.proto` намеренно не используются `google.protobuf.Timestamp`, чтобы генерация не требовала дополнительных include-путей для `protoc`.

## Пример вызова (grpcurl)

```bash
grpcurl -plaintext -d '{"reference_number":"REF-001","origin":"Moscow","destination":"SPb","driver_id":"d1","unit_id":"u1","amount_minor":10000,"driver_revenue_minor":800}' \
  localhost:50051 shipment.v1.ShipmentService/CreateShipment
```

Дальше подставьте `id` из ответа в `GetShipment`, `AddStatusEvent`, `ListShipmentEvents`.
