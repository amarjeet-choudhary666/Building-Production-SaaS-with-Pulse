# Pulse

**Production SaaS infrastructure, built step by step in Go**

Pulse is a real-world SaaS backend and uptime-monitoring platform. It combines Go microservices, PostgreSQL, NATS, Redis, Temporal, ClickHouse, and Kubernetes into a 34-episode learning project.

[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)

## What you will build

- Multi-tenant identity, sessions, SSO, teams, roles, and permissions
- Scheduled HTTP monitors with reliable scheduling and workers
- Plans, subscriptions, invoices, failed-payment handling, and Stripe integration
- Usage metering, quotas, entitlements, and feature flags
- Notifications, outbound webhooks, public APIs, and API keys
- Tamper-evident audit logs, encryption, data export, and retention
- Analytics, SaaS metrics, observability, load testing, and Kubernetes deployment

## Technology stack

| Area | Technologies |
|---|---|
| Services | Go, ConnectRPC, Protocol Buffers |
| Data | PostgreSQL, Redis, ClickHouse |
| Messaging | NATS JetStream |
| Workflows | Temporal |
| Payments | Stripe API, signed webhooks |
| Observability | OpenTelemetry, Grafana, Tempo, Loki, Prometheus |
| Deployment | Docker Compose, Kubernetes, Helm, k6 |

## Course

**Go Microservices: Build a Real SaaS Backend**

Each episode ends in a commit and has its own branch. The `main` branch contains the complete project.

```bash
git clone https://github.com/amarjeet-choudhary666/Building-Production-SaaS-with-Pulse.git
cd Building-Production-SaaS-with-Pulse
git checkout ep01
```

## Run locally

Requirements:

- Go 1.27+
- Docker
- `make`

```bash
make up
make migrate
make run-gateway
```

The gateway listens at `http://localhost:8080`. Open the `.http` files in [api/](api/) with a compatible REST client.

Run each additional service in a separate terminal:

```bash
make run-identity
make run-monitor
```

To run tests:

```bash
make test
```

## Project structure

```text
api/        HTTP and RPC examples
cmd/        Service entry points
deploy/     Docker Compose, Kubernetes, and observability configuration
internal/   Domain services and shared infrastructure
proto/      Protocol Buffer definitions
sql/        SQL queries and migrations
```

