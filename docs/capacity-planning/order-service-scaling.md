# Capacity Planning: Order Service and DB scaling strategy

## Goals
Maintain acceptable latency (p95 < 200ms) and error rate (< 1%) during peak load while controlling cost.

## What to Measure (Prometheus)
- **Traffic:** RPS by route (e.g., `/api/orders/`).
- **Errors:** 5xx ratio over 5 minutes.
- **Latency:** p50/p95/p99 request duration.
- **Saturation:** CPU, memory, goroutines, GC pauses.
- **Dependencies:** DB latency, DB errors/timeouts, NATS publish failures.

## Order Service: Horizontal vs Vertical scaling

### Horizontal scaling (recommended first)
Scale replicas based on:
- CPU usage (e.g., > 70% for 5m)
- request queueing / latency (p95 > 200ms for 5m)
- custom metric: inflight requests or worker queue length

Why it works:
- `service-order` is stateless at the HTTP layer (state is in DB/NATS).
- Rolling updates + readiness checks reduce risk.

Operational notes:
- Ensure the service is safe under concurrency (idempotency where needed).
- Use pod disruption budgets and surge updates to avoid capacity drops during rollout.

### Vertical scaling (use selectively)
Increase CPU/memory limits when:
- single instance is CPU-bound even at low replica counts
- GC/memory pressure causes spikes (OOM, long pauses)

Tradeoffs:
- Harder to scale quickly than replicas.
- Bigger nodes can be less cost-efficient.

## Database (MongoDB): scaling strategy

### Vertical first (small/medium scale)
- Increase CPU/RAM for DB nodes.
- Ensure working set fits in RAM.
- Use indexes to keep query cost stable.

### Horizontal (replica set / sharding)
- **Replica set** for HA + read scaling (read replicas).
- **Sharding** when dataset/write throughput outgrows a single primary.

Key risks:
- Transactions require replica set; ensure the cluster mode supports your transaction usage.
- Hot partitions / unbalanced shard keys can negate sharding benefits.

## Caching (Redis) impact
Use Redis to reduce DB load for hot read paths (catalog/flowers):
- Increased cache hit rate reduces DB query volume.
- Cache invalidation strategy (version key) ensures correctness without changing business logic.

## Recommended scaling policy summary
1. Scale `service-order` horizontally based on p95 latency and CPU.
2. Keep DB within capacity by optimizing indexes and increasing RAM.
3. Add replicas/read scaling before considering sharding.
4. Use Redis caching to offload read-heavy endpoints.

