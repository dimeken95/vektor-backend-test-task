# Shipment Tracking gRPC Service

Тестовое задание: микросервис учёта отправлений и истории смены статусов по gRPC.

## Запуск

Требования: Go 1.23+, при изменении `.proto` — `protoc` и плагины `protoc-gen-go`, `protoc-gen-go-grpc` (см. ниже).

```bash
go run ./cmd/server
```

По умолчанию слушает `:50051`, SQLite-файл — `data/shipments.db` (каталог `data` создаётся автоматически).

Переменные окружения (конфигурация в `internal/config`):

| Переменная | Назначение | По умолчанию |
|------------|------------|--------------|
| `SHIPMENT_GRPC_ADDR` | Адрес прослушивания gRPC | `:50051` |
| `SHIPMENT_DB_DSN` | DSN SQLite (`modernc.org/sqlite`) | `file:data/shipments.db` |
| `SHIPMENT_LOG_LEVEL` | `debug` / `info` / `warn` / `error` | `info` |
| `SHIPMENT_LOG_FORMAT` | `text` или `json` | `text` |
| `SHIPMENT_ENV` | Если `production`, лог по умолчанию JSON | — |

Логи структурированы через стандартный `log/slog` (текст или JSON). Для локального запуска с дефолтным DSN каталог `data` создаётся автоматически.

## Docker

```bash
docker compose up --build
```

Сервис на порту `50051`, данные в volume `shipment-data` (`/app/data` в контейнере).

## Тесты

```bash
go test ./...
```

- **Домен**: `internal/domain` — жизненный цикл и таблица переходов.
- **Application**: `internal/application` — сценарии с in-memory репозиторием.
- **Интеграция SQLite**: `internal/infrastructure/sqlite` — реальный файл БД во временном каталоге.
- **Интеграция gRPC**: `internal/infrastructure/grpcadapter` — bufconn + реальный SQLite, полный сценарий RPC.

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
- **`internal/config`** — загрузка настроек из окружения, фабрика логгера, юнит-тесты на значения по умолчанию.
- **`cmd/server`** — сборка зависимостей, `slog`, gRPC с интерцептором логирования вызовов.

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
