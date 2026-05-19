# FlowerApplication (HTTP + gRPC)

## Quick start

1. Configure environment in `.env` (already loaded by `cmd/app`):
   - `MONGO_URI` (or `DATABASE_URL`)
   - `JWT_SECRET`
   - `PORT` (HTTP) and `GRPC_PORT` (gRPC)
   - optional: `REDIS_URL` (enables cache-aside for flowers)
   - optional: `NATS_URL` (enables event publishing via NATS JetStream)

2. Run:

```bash
go run ./cmd/app
```

3. Check HTTP:

```bash
curl -sS http://localhost:4040/
```

## Databases, Caches, Migrations, Transactions

### Database (MongoDB)

Configured via:
- `MONGO_URI` (or `DATABASE_URL`)
- `MONGO_DB_NAME` (optional; can be derived from URI)

Local standalone Mongo note:
- if you run MongoDB **without replica set**, transactions are not supported; the app falls back to non-transactional execution.
- retryable writes are disabled in the app client config to avoid standalone errors.

### Cache (Redis, cache-aside)

If `REDIS_URL` is set, the flower repository is wrapped with a cache-aside Redis decorator for hot reads.

### Migrations

On startup, the app runs **Mongo migrations** (Render-friendly) from `internal/adapters/outbound/mongo/migrations`:
- safe indexes are ensured
- applied versions are tracked in `schema_migrations`

### Transactions

Mongo sessions-based transactions are supported via `internal/adapters/outbound/mongo/tx_manager.go` and used in the order create flow.
If the connected MongoDB topology does not support transactions (standalone), the TxManager **falls back to non-transactional execution** to keep behavior unchanged.

## gRPC

The server runs gRPC on `:$GRPC_PORT` (default `5051`) and has server reflection enabled, so `grpcurl` works without local `.proto` files.

### List services / methods

```bash
grpcurl -plaintext localhost:5051 list
grpcurl -plaintext localhost:5051 list flowerapp.v1.FlowerService
```

### Endpoint count (current)

Registered services: **14**  
Total RPC methods: **56**

Services:
- `flowerapp.v1.HealthService` (1)
- `flowerapp.v1.AuthService` (3)
- `flowerapp.v1.CategoryService` (4)
- `flowerapp.v1.CityService` (2)
- `flowerapp.v1.FlowerService` (9)
- `flowerapp.v1.OrderService` (13)
- `flowerapp.v1.OrderItemService` (2)
- `flowerapp.v1.FavoriteService` (3)
- `flowerapp.v1.PromotionService` (3)
- `flowerapp.v1.NotificationService` (3)
- `flowerapp.v1.RouteService` (2)
- `flowerapp.v1.UserService` (3)
- `flowerapp.v1.AdminService` (3)
- `flowerapp.v1.FloristService` (5)

### grpcurl examples

Health:
```bash
grpcurl -plaintext localhost:5051 flowerapp.v1.HealthService/Check '{}'
```

Auth:
```bash
grpcurl -plaintext -d '{"name":"Test","email":"test@example.com","password":"pass","city":"Almaty"}' \
  localhost:5051 flowerapp.v1.AuthService/Register

grpcurl -plaintext -d '{"email":"test@example.com","password":"pass"}' \
  localhost:5051 flowerapp.v1.AuthService/Login
```

Flowers:
```bash
grpcurl -plaintext -d '{"q":"rose","city":"Almaty"}' \
  localhost:5051 flowerapp.v1.FlowerService/List

grpcurl -plaintext -d '{"name":"Rose","price":10.5,"description":"Red","image_url":"http://x","available":true,"city":"Almaty"}' \
  localhost:5051 flowerapp.v1.FlowerService/Create
```

Orders:
```bash
grpcurl -plaintext -d '{"user_id":"<mongoHexUserId>","items":[{"flower_id":"<flowerId>","quantity":2,"price":10.5}]}' \
  localhost:5051 flowerapp.v1.OrderService/Create
```

## Message Queue (NATS JetStream)

This project publishes business events to NATS JetStream (producer) and can optionally run a worker (consumer).

### Producer (enabled when `NATS_URL` is set)

- Stream: `FLOWERAPP_EVENTS` (subjects `flowerapp.*`)
- Subject: `flowerapp.order.created` (published best-effort after successful order creation)

### Consumer / Worker (disabled by default)

Enable in `.env`:
- `ENABLE_NATS_CONSUMERS=true`

Optional side-effect (disabled by default to preserve current behavior):
- `ENABLE_ORDER_CREATED_NOTIFICATIONS=true` (creates a notification to the florist when an order is created)

Idempotency:
- Dedupe KV bucket: `FLOWERAPP_DEDUP` (default TTL `24h`)
- Key pattern: `order_created:<orderId>`

## Microservices layout and quick start

This workspace now contains multiple service entrypoints under `cmd/`:

- `cmd/service-auth` — auth and user APIs (HTTP+gRPC)
- `cmd/service-catalog` — flowers, categories, cities, promotions, favorites (HTTP+gRPC)
- `cmd/service-order` — orders, order items, routes, notifications (HTTP+gRPC)
- `cmd/gateway` — API Gateway (HTTP reverse-proxy for REST)

Quick local start with Docker Compose:

```bash
docker compose up --build
```

SMTP / Email support

Optional SMTP support can be enabled by setting environment variables (used by workers when enabled):

- `SMTP_HOST` – SMTP server host
- `SMTP_PORT` – SMTP server port (default 587)
- `SMTP_USER` – SMTP username
- `SMTP_PASS` – SMTP password
- `SMTP_FROM` – From address (defaults to SMTP_USER)
- `SMTP_SKIP_TLS` – set to `true` to skip TLS (optional)
- `ENABLE_ORDER_CREATED_EMAILS` – set to `true` to enable sending emails on `order.created` events
- `ORDER_CREATED_EMAIL_RECIPIENT` – recipient email for order.created notifications

By default email sending is disabled to preserve existing behavior.


NATS_URL=nats://localhost:4222 go run ./cmd/nats-inspect

Один раз экспортнуть:
export NATS_URL=nats://localhost:4222
go run ./cmd/nats-inspect

Прямо внутри контейнера service-order (если захочешь):
docker compose exec service-order sh -lc 'INSPECT_NATS=true /app/service-order' (но это перезапустит процесс, обычно не нужно)
