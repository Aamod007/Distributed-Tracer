# Distributed Tracer

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go)](https://go.dev/)
[![gRPC](https://img.shields.io/badge/gRPC-1.60-24292e?logo=grpc)](https://grpc.io/)
[![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-1.43-000000?logo=opentelemetry)](https://opentelemetry.io/)
[![React](https://img.shields.io/badge/React-18-61DAFB?logo=react)](https://react.dev/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A production-grade 4-service distributed system fully instrumented with OpenTelemetry, demonstrating end-to-end distributed tracing, custom error sampling, chaos engineering, and real-time observability dashboards.

## Architecture

```
React Dashboard (:5173) ──→ Gateway (:8080) ──→ User (:9001)
                                     │
                                     └──→ Order (:9002) ──→ Payment (:9003)
                                              │
                                    OTel Collector (:4317) ──→ Jaeger (:16686)
```

## Quick Start

### Prerequisites

| Tool | Version |
|------|---------|
| Go | 1.22+ |
| Docker | 24.0+ |
| Docker Compose | 2.20+ |
| Make | 3.82+ |

### Run the Full Stack

```bash
make docker-up
```

This starts all 7 containers: 4 Go services, OTel Collector, Jaeger, and the React dashboard.

### Verify

```bash
# Create a test order
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id":"u1","item":"widget","amount":9.99}'

# Jaeger UI
open http://localhost:16686

# React Dashboard
open http://localhost:5173
```

### Shutdown

```bash
make docker-down
```

## Services

| Service | Port | Protocol | Description |
|---------|------|----------|-------------|
| Gateway | 8080 | HTTP/REST | Entry point, fans out to user + order via gRPC |
| User | 9001 | gRPC | User lookups and token validation |
| Order | 9002 | gRPC | Order lifecycle, calls payment for charges |
| Payment | 9003 | gRPC | Payment processing (2% base error rate for demo) |

## Features

### OpenTelemetry Instrumentation

Every service is instrumented with spans, events, attributes, error recording, and W3C baggage propagation (`user_id` visible across all spans in a trace).

### OTLP Exporter Pipeline

```
Service SDK → OTLP gRPC → OTel Collector → Jaeger
```

The Collector runs as a gateway with `memory_limiter`, `resource`, and `batch` processors — demonstrating the production pattern where services never talk directly to the backend.

### Custom Error Sampler

A `TraceIDRatioBased(0.1)` base sampler with an error override: any span with `error=true` is always sampled, guaranteeing 100% error trace capture at 10% normal volume.

**Benchmark:** `6.4 ns/op, 0 B/op, 0 allocs/op`

### Chaos Engineering

Inject latency or errors into any service via the gateway:

```bash
# 2s latency on payment for 30s
curl -X POST http://localhost:8080/chaos \
  -H "Content-Type: application/json" \
  -d '{"service":"payment","type":"latency","value":2000,"duration":30}'

# 50% error rate on payment
curl -X POST http://localhost:8080/chaos \
  -H "Content-Type: application/json" \
  -d '{"service":"payment","type":"error_rate","value":0.5,"duration":30}'
```

Chaos propagates via gRPC metadata and auto-expires after the configured duration.

### React Dashboard

- **Service Overview** — D3 force-directed dependency map, p50/p95/p99 latency charts (recharts), service health table
- **Trace Explorer** — Filterable trace list, waterfall view with span timeline
- **Chaos Control** — Inject scenarios, view active chaos, live error rate graph

### Load Generator

```bash
make load RPS=10 DURATION=60 ERROR_RATE=0.05
```

Produces realistic mixed success/failure traffic for demo purposes.

## API Reference

### `POST /orders`

```json
{"user_id": "u1", "item": "widget", "amount": 9.99}
```

Returns `order_id`, `trace_id` (links to Jaeger), and `status`.

### `GET /orders/:id`

Returns order details including status (`created` or `payment_failed`).

### `POST /chaos`

Inject `latency` (ms) or `error_rate` (0.0–1.0) into a target service.

### `GET /api/metrics`

Returns service health, dependency graph, and timestamp.

### `GET /api/chaos`

Returns currently active chaos injections.

## Development

```bash
make build       # Build all binaries
make test        # Run unit tests
make load        # Generate traffic
make clean       # Remove build artifacts
make proto       # Regenerate protobuf code
```

## Kubernetes Deployment

```bash
make kind-up          # Create kind cluster
make kind-load        # Load Docker images
make k8s-deploy       # Apply all manifests
kubectl get pods      # Verify
```

Manifests in `deploy/k8s/` cover all services, the OTel Collector (ConfigMap + Deployment + Service), and Jaeger.

## Observability

| Endpoint | URL |
|----------|-----|
| Gateway API | http://localhost:8080 |
| Jaeger UI | http://localhost:16686 |
| React Dashboard | http://localhost:5173 |
| OTel Collector gRPC | localhost:4317 |
| OTel Collector HTTP | localhost:4318 |
| Prometheus Metrics | localhost:8889 |

## Repository Structure

```
distributed-tracer/
├── services/          # 4 Go microservices + Dockerfiles
├── proto/             # Protobuf definitions (.proto + .pb.go)
├── pkg/
│   ├── telemetry/     # TracerProvider, ErrorAlwaysSampler, gRPC middleware
│   └── chaos/         # Chaos state store with auto-expiry
├── collector/         # OTel Collector pipeline config
├── web/               # React dashboard (Vite + TypeScript)
├── load/              # Load generator binary
├── deploy/
│   ├── docker-compose.yaml
│   ├── kind-config.yaml
│   └── k8s/           # Kubernetes manifests
├── tests/             # Integration tests
├── Makefile
├── go.mod
└── README.md
```

## License

MIT
