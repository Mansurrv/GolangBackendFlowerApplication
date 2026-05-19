# Docker Swarm / Stack Deploy

This repo already includes a developer-oriented `docker-compose.yml` at the root.

This directory contains a Swarm-friendly stack file with:
- Nginx reverse proxy (front door)
- API gateway
- `service-auth`, `service-catalog`, `service-order`
- MongoDB, NATS JetStream, Redis (cache)
- MailHog (SMTP sink for demos)
- Observability: Prometheus, Grafana, node-exporter, cAdvisor

## Build images (local)

Swarm does **not** build images during `docker stack deploy`. Build & tag first:

```bash
docker build -t flowerapp/service-auth:local -f cmd/service-auth/Dockerfile .
docker build -t flowerapp/service-catalog:local -f cmd/service-catalog/Dockerfile .
docker build -t flowerapp/service-order:local -f cmd/service-order/Dockerfile .
docker build -t flowerapp/gateway:local -f cmd/gateway/Dockerfile .
```

## Deploy to Swarm

```bash
docker swarm init
docker stack deploy -c infra/swarm/docker-compose.yml flowerapp
docker stack services flowerapp
```

## Endpoints

- Nginx front door: `http://<node-ip>/`
- Gateway (direct): `http://<node-ip>:8080/`
- Grafana: `http://<node-ip>:3000/` (admin / admin by default)
- Prometheus: `http://<node-ip>:9090/`
- MailHog: `http://<node-ip>:8025/`

