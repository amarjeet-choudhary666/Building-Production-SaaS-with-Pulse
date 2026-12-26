# Pulse

**Production SaaS infrastructure, built step by step in Go**

Pulse is a real-world SaaS backend and uptime-monitoring platform. It combines Go microservices, PostgreSQL, NATS, Redis, Temporal, ClickHouse, and Kubernetes into a 34-episode learning project.

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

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

### Episode overview

<details>
<summary><strong>Episodes 01-10: Foundation and monitoring</strong></summary>

| Episode | Topic |
|---:|---|
| 01 | Real SaaS backend foundations, Postgres, identity, and health checks |
| 02 | Protobuf contracts, ConnectRPC, and the API gateway |
| 03 | Tenant isolation with PostgreSQL Row-Level Security |
| 04 | Signed internal tenant context |
| 05 | Sign-up, Argon2id passwords, sessions, and login throttling |
| 06 | Teams, invitations, roles, permissions, and last-owner protection |
| 07 | Two-factor authentication and organization SSO |
| 08 | Transactional outbox and reliable JetStream events |
| 09 | Monitors, HTTP probes, timings, and egress protection |
| 10 | Scheduled checks, workers, queues, and dead letters |

</details>

<details>
<summary><strong>Episodes 11-20: Scale and billing</strong></summary>

| Episode | Topic |
|---:|---|
| 11 | Fair tenant scheduling, backpressure, and outbox sweeps |
| 12 | Plans, subscriptions, trials, proration, and whole-cent money |
| 13 | Durable subscription workflows with Temporal |
| 14 | Gapless invoices, payment providers, and Stripe |
| 15 | Failed-payment dunning and account recovery |
| 16 | Entitlements, plan limits, and feature overrides |
| 17 | Feature flags and stable rollouts |
| 18 | Usage metering and ClickHouse rollups |
| 19 | Redis quotas, alerts, reconciliation, and overage |
| 20 | Notifications, templates, preferences, and live inboxes |

</details>

<details>
<summary><strong>Episodes 21-34: APIs, security, and production</strong></summary>

| Episode | Topic |
|---:|---|
| 21 | Signed outbound webhooks and delivery retries |
| 22 | Public API, API keys, pagination, and API documentation |
| 23 | Rate limiting and idempotency |
| 24 | Tenant onboarding and offboarding workflows |
| 25 | Tamper-evident tenant audit trails |
| 26 | Envelope encryption and data erasure |
| 27 | Customer data exports and retention policies |
| 28 | Analytics reporting and PostgreSQL partitioning |
| 29 | MRR, churn, trial conversion, and SaaS metrics |
| 30 | Staff administration, account holds, and credits |
| 31 | End-to-end traces, logs, metrics, and alerts |
| 32 | Load testing, connection pools, deadlines, and backpressure |
| 33 | Kubernetes deployment with Helm and autoscaling |
| 34 | Production hardening, backups, restore drills, and CI |

</details>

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

## License

Licensed under the [MIT License](LICENSE).
