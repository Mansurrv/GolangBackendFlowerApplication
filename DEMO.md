# Demo / Requirements Checklist

This file is intended for a **short live demo** + **objective proofs** (commands + outputs) for the project rubric.

## 0) Start Everything

```bash
docker compose up --build -d
docker compose ps
```

## 1) Microservices + API Gateway (≥ 3 services + 1 gateway)

Proof:
- `docker-compose.yml` defines: `service-auth`, `service-catalog`, `service-order`, `gateway`.
- `docker compose ps` shows all containers running.

## 2) Health / Readiness (health + port/dependency checks)

Gateway:
```bash
curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/readyz
```

Notes:
- Each service exposes `GET /healthz` and `GET /readyz`.
- Compose healthchecks call `/readyz` for each service (`docker-compose.yml`).

## 3) Clean Architecture (structure proof)

Proof (project structure):
- `internal/domain` — entities / domain types
- `internal/usecase` — business logic
- `internal/adapters/inbound` — HTTP/gRPC/NATS handlers
- `internal/adapters/outbound` — Mongo/Redis/NATS/SMTP integrations

Quick view:
```bash
ls internal
```

## 4) gRPC Endpoints (≥ 12)

**Total RPC methods: 56** (across 14 gRPC services) defined in `proto/flowerapp/v1/*.proto`.

Quick verification:
```bash
rg -n "^\\s*rpc\\s+" proto/flowerapp/v1 -S
```

### Exact RPC List (56)

1. `AdminService/DeleteUser` (proto/flowerapp/v1/users.proto)
2. `AdminService/ListUsers` (proto/flowerapp/v1/users.proto)
3. `AdminService/UpdateUser` (proto/flowerapp/v1/users.proto)
4. `AuthService/Login` (proto/flowerapp/v1/auth.proto)
5. `AuthService/Register` (proto/flowerapp/v1/auth.proto)
6. `AuthService/ResetPassword` (proto/flowerapp/v1/auth.proto)
7. `CategoryService/Create` (proto/flowerapp/v1/categories.proto)
8. `CategoryService/Delete` (proto/flowerapp/v1/categories.proto)
9. `CategoryService/Get` (proto/flowerapp/v1/categories.proto)
10. `CategoryService/List` (proto/flowerapp/v1/categories.proto)
11. `CityService/Create` (proto/flowerapp/v1/cities.proto)
12. `CityService/List` (proto/flowerapp/v1/cities.proto)
13. `FavoriteService/ByUser` (proto/flowerapp/v1/favorites.proto)
14. `FavoriteService/Create` (proto/flowerapp/v1/favorites.proto)
15. `FavoriteService/Delete` (proto/flowerapp/v1/favorites.proto)
16. `FloristService/Flowers` (proto/flowerapp/v1/users.proto)
17. `FloristService/Orders` (proto/flowerapp/v1/users.proto)
18. `FloristService/Profile` (proto/flowerapp/v1/users.proto)
19. `FloristService/Statistics` (proto/flowerapp/v1/users.proto)
20. `FloristService/UpdateProfile` (proto/flowerapp/v1/users.proto)
21. `FlowerService/AdvancedSearch` (proto/flowerapp/v1/flowers.proto)
22. `FlowerService/ByCategory` (proto/flowerapp/v1/flowers.proto)
23. `FlowerService/ByCity` (proto/flowerapp/v1/flowers.proto)
24. `FlowerService/Create` (proto/flowerapp/v1/flowers.proto)
25. `FlowerService/Delete` (proto/flowerapp/v1/flowers.proto)
26. `FlowerService/List` (proto/flowerapp/v1/flowers.proto)
27. `FlowerService/Popular` (proto/flowerapp/v1/flowers.proto)
28. `FlowerService/Search` (proto/flowerapp/v1/flowers.proto)
29. `FlowerService/Update` (proto/flowerapp/v1/flowers.proto)
30. `HealthService/Check` (proto/flowerapp/v1/health.proto)
31. `NotificationService/Create` (proto/flowerapp/v1/notifications.proto)
32. `NotificationService/Delete` (proto/flowerapp/v1/notifications.proto)
33. `NotificationService/My` (proto/flowerapp/v1/notifications.proto)
34. `OrderItemService/ByOrder` (proto/flowerapp/v1/order_items.proto)
35. `OrderItemService/Create` (proto/flowerapp/v1/order_items.proto)
36. `OrderService/AssignDeliver` (proto/flowerapp/v1/orders.proto)
37. `OrderService/AssignFlorist` (proto/flowerapp/v1/orders.proto)
38. `OrderService/Available` (proto/flowerapp/v1/orders.proto)
39. `OrderService/ByDeliver` (proto/flowerapp/v1/orders.proto)
40. `OrderService/ByFlorist` (proto/flowerapp/v1/orders.proto)
41. `OrderService/ByFlower` (proto/flowerapp/v1/orders.proto)
42. `OrderService/ByUser` (proto/flowerapp/v1/orders.proto)
43. `OrderService/Create` (proto/flowerapp/v1/orders.proto)
44. `OrderService/Delete` (proto/flowerapp/v1/orders.proto)
45. `OrderService/FixFlorist` (proto/flowerapp/v1/orders.proto)
46. `OrderService/List` (proto/flowerapp/v1/orders.proto)
47. `OrderService/MissingFlorist` (proto/flowerapp/v1/orders.proto)
48. `OrderService/UpdateStatus` (proto/flowerapp/v1/orders.proto)
49. `PromotionService/Create` (proto/flowerapp/v1/promotions.proto)
50. `PromotionService/Delete` (proto/flowerapp/v1/promotions.proto)
51. `PromotionService/List` (proto/flowerapp/v1/promotions.proto)
52. `RouteService/ByOrder` (proto/flowerapp/v1/routes.proto)
53. `RouteService/Create` (proto/flowerapp/v1/routes.proto)
54. `UserService/Get` (proto/flowerapp/v1/users.proto)
55. `UserService/List` (proto/flowerapp/v1/users.proto)
56. `UserService/UpdateProfile` (proto/flowerapp/v1/users.proto)

## 5) Message Queue (NATS JetStream)

Proof:
- Stream: `FLOWERAPP_EVENTS` created/ensured by code.
- Events are published on order creation to subject `flowerapp.order.created`.
- Consumer worker processes `order.created` messages.

Inspect JetStream state:
```bash
NATS_URL=nats://localhost:4222 go run ./cmd/nats-inspect
```

## 6) Database + Migrations + Transactions

Proof:
- MongoDB via `MONGO_URI` / `MONGO_DB_NAME` (compose uses local mongo).
- Migrations runner executes on startup (see `db/migrations` + `internal/adapters/outbound/mongo/migrations`).
- Transaction manager present: `internal/adapters/outbound/mongo/tx_manager.go` (with safe fallback for standalone Mongo).

## 7) Emails (SMTP)

Local proof (MailHog):
1) Create order (publishes NATS event):
```bash
curl -s -X POST http://localhost:8080/api/orders/ \\
  -H 'Content-Type: application/json' \\
  -d '{\"userId\":\"u1\",\"items\":[{\"flowerId\":\"f1\",\"quantity\":1,\"price\":10}],\"city\":\"TestCity\"}' >/dev/null
```

2) Open MailHog UI:
- http://localhost:8025

SMTP config is environment-based; you can swap MailHog with Gmail/Outlook SMTP by setting `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM`, `SMTP_SKIP_TLS`.
For Gmail/Outlook (port 587) set `SMTP_STARTTLS=true` and use an app password.

## 8) Tests

Current proof:
```bash
go test ./...
```

Included:
- Unit tests for caching (`internal/adapters/outbound/cache`).
- Integration-style test for NATS -> worker -> SMTP stub (`internal/adapters/inbound/queue/nats`).

## 8.1) Cache (Redis)

Proof:
- Redis is used in `service-catalog` as an optional cache for flower queries (`internal/adapters/outbound/cache/flower_cached_repo.go`).
- Compose includes a `redis` container and sets `REDIS_URL` for `service-catalog` (`docker-compose.yml`).

## 9) Bonus Frontend

The gateway serves static UI:
- http://localhost:8080/

## Email

curl -s -X POST http://localhost:8080/api/orders/ -H 'Content-Type: application/json' -d '{"userId":"u1","items":[{"flowerId":"f1","quantity":1,"price":10}],"city":"TestCity"}' >/dev/null

8025

## Test

go test ./...
