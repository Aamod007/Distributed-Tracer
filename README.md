# Distributed Tracer

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go)](https://go.dev/)
[![gRPC](https://img.shields.io/badge/gRPC-1.60-24292e?logo=grpc)](https://grpc.io/)
[![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-1.43-000000?logo=opentelemetry)](https://opentelemetry.io/)
[![React](https://img.shields.io/badge/React-18-61DAFB?logo=react)](https://react.dev/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A production-grade 4-service distributed system fully instrumented with **OpenTelemetry**, demonstrating end-to-end distributed tracing, custom error sampling, chaos engineering, and real-time observability dashboards.

Built as an LFX mentorship project targeting **Jaeger** and **OpenTelemetry Collector** contributions.

---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Quick Start](#quick-start)
- [Services](#services)
- [Features](#features)
  - [F1 — Full OTel SDK Instrumentation](#f1--full-otel-sdk-instrumentation)
  - [F2 — OTLP Exporter Pipeline](#f2--otlp-exporter-pipeline)
  - [F3 — Custom Error Sampler](#f3--custom-error-sampler)
  - [F4 — Chaos Engineering](#f4--chaos-engineering)
  - [F5 — React Dashboard](#f5--react-dashboard)
  - [F6 — Load Generator](#f6--load-generator)
- [API Reference](#api-reference)
- [Development](#development)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Observability](#observability)
- [Testing](#testing)
- [Repository Structure](#repository-structure)
- [LFX Positioning](#lfx-positioning)
- [License](#license)

---

## Overview

Distributed tracing is one of the three pillars of observability, yet most engineers have never instrumented a real multi-service system from scratch. This project closes that gap by providing a realistic, production-like microservices architecture with:

- **4 Go microservices** communicating via gRPC (gateway, user, order, payment)
- **Full OTel SDK instrumentation**: spans, events, attributes, baggage, error recording
- **Custom span processor** that captures 100% of error traces regardless of sample rate
- **Jaeger backend** receiving traces via OTLP (not the deprecated Jaeger exporter)
- **React dashboard**: waterfall views, service dependency map, p50/p95/p99 latency charts
- **Chaos endpoint**: inject latency and errors on demand for compelling demos
- **One-command Docker Compose** setup for the full stack

---

## Architecture

### System Diagram

```
                    ┌─────────────────────────────────────────────┐
                    │              React Dashboard (:5173)          │
                    │  Service Map · Waterfall · Chaos Controls     │
                    └───────────────────┬─────────────────────────┘
                                        │ REST/JSON
                    ┌───────────────────▼─────────────────────────┐
                    │         Gateway Service (:8080)               │
                    │   HTTP REST → gRPC fan-out                    │
                    │   OTel SDK instrumented                       │
                    └──────┬────────────────────┬──────────────────┘
                           │ gRPC               │ gRPC
               ┌───────────▼──────┐    ┌────────▼──────────────┐
               │  User Service    │    │   Order Service        │
               │  (:9001)         │    │   (:9002)              │
               │  OTel SDK        │    │   OTel SDK             │
               └──────────────────┘    └────────┬───────────────┘
                                                │ gRPC
                                    ┌───────────▼───────────────┐
                                    │   Payment Service          │
                                    │   (:9003)                  │
                                    │   OTel SDK + chaos inject  │
                                    └───────────────────────────┘

All 4 services export traces via OTLP gRPC to:

                    ┌─────────────────────────────────────────────┐
                    │         OTel Collector (:4317 gRPC)          │
                    │   receiver: otlp                             │
                    │   processor: batch, resource, memory_limiter │
                    │   exporter: jaeger, prometheus               │
                    └──────────────┬──────────────────────────────┘
                                   │
                    ┌──────────────▼──────────────────────────────┐
                    │         Jaeger All-in-One (:16686 UI)        │
                    │   Storage: badger (local) / elasticsearch    │
                    └─────────────────────────────────────────────┘
```

### Trace Flow

```
POST /orders
  → Gateway.CreateOrder [span 1]
    → UserService.GetUser [span 2]
    → OrderService.CreateOrder [span 3]
      → PaymentService.Charge [span 4]
  ← Trace exported via OTLP → Collector → Jaeger
```

A single order request produces **8–12 spans** across all 4 services, with full context propagation via W3C Trace Context headers.

---

## Quick Start

### Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| Go | 1.22+ | Building services |
| Docker | 24.0+ | Container runtime |
| Docker Compose | 2.20+ | Multi-container orchestration |
| Make | 3.82+ | Build automation |
| Node.js | 20+ | Dashboard development (optional) |

### One-Command Setup

```bash
make docker-up
```

This brings up the full stack in under 2 minutes:

```
$ make docker-up
cd deploy && docker compose up -d --build
[+] Running 7/7
  ✔ Network deploy_default       Created
  ✔ Container deploy-jaeger-1    Started
  ✔ Container deploy-collector-1 Started
  ✔ Container deploy-user-1      Started
  ✔ Container deploy-payment-1   Started
  ✔ Container deploy-order-1     Started
  ✔ Container deploy-gateway-1   Started
  ✔ Container deploy-web-1       Started
```

### Verify the Stack

```bash
# Check all services are healthy
docker compose -f deploy/docker-compose.yaml ps

# Create a test order
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id":"u1","item":"widget","amount":9.99}'

# View traces in Jaeger
open http://localhost:16686

# Open the React dashboard
open http://localhost:5173
```

### Shutdown

```bash
make docker-down
```

---

## Services

### Gateway Service (`:8080`)

HTTP entry point. Accepts REST requests, fans out to user and order services via gRPC.

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/orders` | POST | Create an order (calls user + order + payment) |
| `/orders/:id` | GET | Get order status (calls order service) |
| `/chaos` | POST | Inject latency/error into a named service |
| `/api/metrics` | GET | Aggregated service metrics |
| `/api/traces` | GET | Proxy to Jaeger's HTTP API |
| `/api/chaos` | GET | View active chaos injections |

**Environment Variables:**

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP listen port |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `otel-collector:4317` | OTel Collector address |
| `USER_SERVICE_ADDR` | `user:9001` | User service gRPC address |
| `ORDER_SERVICE_ADDR` | `order:9002` | Order service gRPC address |

### User Service (`:9001`)

Manages user lookups and authentication tokens.

| RPC | Description |
|-----|-------------|
| `GetUser` | Look up user by ID |
| `ValidateToken` | Validate an auth token |

**Pre-seeded Users:**

| ID | Name | Email |
|----|------|-------|
| `u1` | Alice | alice@example.com |
| `u2` | Bob | bob@example.com |
| `u3` | Charlie | charlie@example.com |

### Order Service (`:9002`)

Manages order lifecycle. Calls payment service to process charges.

| RPC | Description |
|-----|-------------|
| `CreateOrder` | Create a new order (charges payment) |
| `GetOrder` | Get order by ID |
| `ListOrders` | List orders for a user |

### Payment Service (`:9003`)

Processes payment charges. Intentionally unreliable for demo purposes — randomly returns errors at a configurable base rate of 2%.

| RPC | Description |
|-----|-------------|
| `Charge` | Process a payment charge |
| `Refund` | Refund a transaction |

**Environment Variables:**

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `9003` | gRPC listen port |
| `BASE_ERROR_RATE` | `0.02` | Base error rate (2%) |

---

## Features

### F1 — Full OTel SDK Instrumentation

Every service is instrumented with the OpenTelemetry SDK:

| Instrumentation | Description | Example |
|----------------|-------------|---------|
| **Spans** | Every RPC call and significant operation creates a child span | `Gateway.CreateOrder`, `PaymentService.Charge` |
| **Attributes** | Service name, method, status code, user ID, order ID | `user_id=u1`, `order_id=ord_123` |
| **Events** | Key lifecycle events recorded as span events | `payment_initiated`, `order_created`, `chaos_injected` |
| **Error Recording** | `span.RecordError(err)` + `span.SetStatus(codes.Error, msg)` | Payment failures, user not found |
| **Baggage** | `user_id` propagated through entire trace via W3C baggage headers | Visible on every span in Jaeger |

**Acceptance Criteria:**
- A single `POST /orders` request produces a trace with spans from all 4 services
- Baggage `user_id` is visible as an attribute on every span in the trace
- Error spans are red in Jaeger UI with the error message as an event

### F2 — OTLP Exporter Pipeline

All services export traces using the OTel OTLP gRPC exporter — **not** the deprecated Jaeger Thrift exporter.

```
Service SDK → OTLP gRPC (:4317) → OTel Collector → Jaeger (:14250)
```

The OTel Collector runs as a gateway, demonstrating the real production pattern where services don't talk directly to the backend.

**Collector Pipeline:**

```yaml
receivers: [otlp]
processors: [memory_limiter, resource, batch]
exporters: [jaeger]
```

| Processor | Purpose |
|-----------|---------|
| `memory_limiter` | Prevents OOM by limiting memory to 512 MiB |
| `resource` | Adds `deployment.environment=development` to all spans |
| `batch` | Batches spans (1024 per batch, 1s timeout) |

**Acceptance Criteria:**
- Services export to `otel-collector:4317` (not directly to Jaeger)
- Collector config shows a full pipeline: receiver → processor → exporter
- Collector adds a `deployment.environment` resource attribute to all spans

### F3 — Custom Error Sampler

A custom `Sampler` that overrides the base sampling decision for error spans.

**Logic:**
- Base sampler: `TraceIDRatioBased(0.1)` — sample 10% of traces
- Error override: if span attributes contain `error=true`, always sample regardless of ratio
- Result: low-volume tracing in normal operation, **100% capture of errors**

```go
type ErrorAlwaysSampler struct {
    base sdktrace.Sampler
}

func (s ErrorAlwaysSampler) ShouldSample(p sdktrace.SamplingParameters) sdktrace.SamplingResult {
    for _, attr := range p.Attributes {
        if attr.Key == "error" && attr.Value.AsBool() {
            return sdktrace.SamplingResult{Decision: sdktrace.RecordAndSample}
        }
    }
    return s.base.ShouldSample(p)
}
```

**Benchmark Results:**

```
BenchmarkErrorAlwaysSampler-16    201086461    6.388 ns/op    0 B/op    0 allocs/op
```

**Acceptance Criteria:**
- At 10% base rate, ~10% of normal traces appear in Jaeger
- 100% of traces containing an error span appear in Jaeger
- Sampler behaviour documented with a benchmark showing minimal latency overhead

### F4 — Chaos Engineering

A REST endpoint on the gateway for injecting failures into any service:

**Inject Latency:**
```bash
curl -X POST http://localhost:8080/chaos \
  -H "Content-Type: application/json" \
  -d '{"service":"payment","type":"latency","value":2000,"duration":30}'
```

**Inject Errors:**
```bash
curl -X POST http://localhost:8080/chaos \
  -H "Content-Type: application/json" \
  -d '{"service":"payment","type":"error_rate","value":0.5,"duration":30}'
```

**View Active Chaos:**
```bash
curl http://localhost:8080/api/chaos
```

**Chaos Propagation:** Chaos config is propagated to target services via gRPC metadata (`chaos-type`, `chaos-value`). Injection takes effect on the next request and auto-expires after `duration` seconds.

| Parameter | Type | Description |
|-----------|------|-------------|
| `service` | string | Target service: `gateway`, `user`, `order`, `payment` |
| `type` | string | `latency` or `error_rate` |
| `value` | number | Latency in ms, or error rate (0.0–1.0) |
| `duration` | number | Duration in seconds before auto-expiry |

**Acceptance Criteria:**
- Chaos config propagated to target service via gRPC metadata
- Injection takes effect within the next request
- Chaos auto-expires after `duration` seconds
- Active chaos state visible in the React dashboard

### F5 — React Dashboard

A custom dashboard (not just the Jaeger UI) that shows business-level metrics.

**Page 1 — Service Overview:**
- Service dependency map (D3 force-directed graph): nodes = services, edges = call relationships
- Latency heatmap: p50 / p95 / p99 per service over last 5 minutes
- Error rate % per service as a sparkline

**Page 2 — Trace Explorer:**
- Searchable trace list: filter by service, operation, status, duration
- Click trace → waterfall view showing all spans with timeline bars
- Span detail panel: attributes, events, baggage

**Page 3 — Chaos Control Panel:**
- Buttons to inject each chaos scenario
- Active chaos indicator with countdown
- Live error rate graph updating as chaos is active

**Tech Stack:** React 18, TypeScript, Vite, D3 (force graph), recharts (latency charts), axios (HTTP client)

### F6 — Load Generator

A built-in load generator to produce realistic trace data for demos:

```bash
# Generate 10 req/s for 60 seconds
make load SERVICE=order RPS=10 DURATION=60 ERROR_RATE=0.05

# Or run the binary directly
./bin/load-generator -rps 10 -duration 60 -error-rate 0.05 -gateway http://localhost:8080
```

**Output:**
```
Load Generator Configuration:
  RPS:       10
  Duration:  60s
  Error Rate: 5%
  Gateway:   http://localhost:8080

[  5s] Total:     50 | Failed:    2 | Success: 96.0%
[ 10s] Total:    100 | Failed:    5 | Success: 95.0%
[ 15s] Total:    150 | Failed:    7 | Success: 95.3%
...
```

---

## API Reference

### `POST /orders`

Creates an order. Internally calls user + order + payment services.

**Request:**
```json
{
  "user_id": "u1",
  "item": "widget",
  "amount": 9.99
}
```

**Response:**
```json
{
  "order_id": "ord_12345",
  "trace_id": "4bf92f3577b34da6a3ce929d0e0e4736",
  "status": "created"
}
```

The `trace_id` field lets the dashboard link directly to the Jaeger trace.

**Status Values:**
| Status | Description |
|--------|-------------|
| `created` | Order created and payment succeeded |
| `payment_failed` | Order created but payment failed |

### `GET /orders/:id`

Get order status by ID.

**Response:**
```json
{
  "order_id": "ord_12345",
  "user_id": "u1",
  "item": "widget",
  "amount": 9.99,
  "status": "created"
}
```

### `POST /chaos`

Inject chaos into a service. See [F4 — Chaos Engineering](#f4--chaos-engineering) for details.

### `GET /api/metrics`

Returns aggregated service metrics.

**Response:**
```json
{
  "services": [
    {"name": "gateway", "port": 8080, "status": "healthy"},
    {"name": "user", "port": 9001, "status": "healthy"},
    {"name": "order", "port": 9002, "status": "healthy"},
    {"name": "payment", "port": 9003, "status": "healthy"}
  ],
  "dependencies": [
    {"source": "gateway", "target": "user", "type": "gRPC"},
    {"source": "gateway", "target": "order", "type": "gRPC"},
    {"source": "order", "target": "payment", "type": "gRPC"}
  ],
  "timestamp": 1716307200
}
```

### `GET /api/chaos`

Returns active chaos injections.

**Response:**
```json
{
  "active_chaos": {
    "payment": {
      "service": "payment",
      "type": "latency",
      "value": 2000,
      "duration": 30
    }
  }
}
```

---

## Development

### Local Development (without Docker)

```bash
# Install dependencies
go mod tidy

# Build all services
make build

# Run all services in background
make run

# Run tests
make test

# Run tests with coverage
go test ./pkg/... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run benchmarks
go test ./pkg/... -bench=. -benchmem

# Generate load
make load RPS=10 DURATION=60

# Clean build artifacts
make clean
```

### Regenerate Protobuf

```bash
make proto
```

Requires `protoc`, `protoc-gen-go`, and `protoc-gen-go-grpc`.

### Docker Development

```bash
# Build and start all services
make docker-up

# View logs
make docker-logs

# Rebuild after code changes
make docker-up

# Stop and remove containers
make docker-down
```

---

## Kubernetes Deployment

### Using Kind (Kubernetes in Docker)

```bash
# Create a kind cluster with port mappings
make kind-up

# Build Docker images
docker compose -f deploy/docker-compose.yaml build

# Load images into kind cluster
make kind-load

# Deploy all manifests
make k8s-deploy

# Verify deployment
kubectl get pods
kubectl get svc

# Port-forward to access services
kubectl port-forward svc/gateway 8080:8080 &
kubectl port-forward svc/jaeger 16686:16686 &

# Cleanup
make k8s-delete
make kind-down
```

### Manual Kubernetes Deployment

```bash
kubectl apply -f deploy/k8s/
```

| Manifest | Resources |
|----------|-----------|
| `gateway.yaml` | Deployment + Service (port 8080) |
| `user.yaml` | Deployment + Service (port 9001) |
| `order.yaml` | Deployment + Service (port 9002) |
| `payment.yaml` | Deployment + Service (port 9003) |
| `collector.yaml` | ConfigMap + Deployment + Service (ports 4317, 4318) |
| `jaeger.yaml` | Deployment + Service (ports 16686, 14250) |

---

## Observability

### Access Points

| Service | URL | Description |
|---------|-----|-------------|
| Gateway API | http://localhost:8080 | REST API for orders and chaos |
| Jaeger UI | http://localhost:16686 | Trace visualization and search |
| React Dashboard | http://localhost:5173 | Business metrics and chaos control |
| OTel Collector | localhost:4317 | OTLP gRPC receiver |
| OTel Collector HTTP | localhost:4318 | OTLP HTTP receiver |
| Prometheus Metrics | localhost:8889 | Collector metrics endpoint |

### Trace Anatomy

A typical order trace contains:

| # | Span | Service | Duration |
|---|------|---------|----------|
| 1 | `Gateway.CreateOrder` | gateway | 145ms |
| 2 | `UserService.GetUser` | user | 25ms |
| 3 | `OrderService.CreateOrder` | order | 105ms |
| 4 | `PaymentService.Charge` | payment | 80ms |

Each span includes:
- **Attributes**: `service.name`, `rpc.method`, `user_id`, `order_id`, `transaction_id`
- **Events**: `user_validated`, `order_created`, `payment_initiated`, `payment_completed`
- **Baggage**: `user_id=u1` propagated across all spans

### Error Trace Example

When a payment fails:

```
Gateway.CreateOrder [ERROR]
  UserService.GetUser [OK]
  OrderService.CreateOrder [ERROR]
    PaymentService.Charge [ERROR] ← error=true, exception.message="payment processing failed"
```

The custom error sampler ensures this trace is captured even at a 10% base sampling rate.

---

## Testing

### Unit Tests

```bash
# Run all unit tests
make test

# Run with verbose output
go test ./pkg/... -v

# Run with coverage
go test ./pkg/... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

**Test Coverage:**

| Package | Tests | Status |
|---------|-------|--------|
| `pkg/chaos` | 8 | All passing |
| `pkg/telemetry` | 3 | All passing |

### Benchmarks

```bash
# Run all benchmarks
go test ./pkg/... -bench=. -benchmem
```

**Results:**

| Benchmark | Ops/sec | ns/op | B/op | allocs/op |
|-----------|---------|-------|------|-----------|
| `ErrorAlwaysSampler` | 201M | 6.4 | 0 | 0 |
| `ChaosState.Set` | 35M | 31.8 | 0 | 0 |
| `ChaosState.Get` | 69M | 17.9 | 0 | 0 |

### Integration Tests

Requires the full stack to be running:

```bash
# Start the stack
make docker-up

# Run integration tests
go test ./tests/integration/... -v
```

**Integration Test Cases:**

| Test | Description |
|------|-------------|
| `TestCreateOrder` | Creates an order and validates response |
| `TestGetOrder` | Creates then retrieves an order |
| `TestChaosInjection` | Injects chaos and verifies order behavior |
| `TestMetricsEndpoint` | Validates metrics API response |

---

## Repository Structure

```
distributed-tracer/
│
├── services/
│   ├── gateway/
│   │   ├── main.go              # HTTP handlers, gRPC clients, chaos state
│   │   └── Dockerfile
│   ├── user/
│   │   ├── main.go              # gRPC server: GetUser, ValidateToken
│   │   └── Dockerfile
│   ├── order/
│   │   ├── main.go              # gRPC server: CreateOrder, GetOrder, ListOrders
│   │   └── Dockerfile
│   └── payment/
│       ├── main.go              # gRPC server: Charge, Refund + chaos support
│       └── Dockerfile
│
├── proto/
│   ├── user/user.proto          # UserService protobuf definition
│   ├── order/order.proto        # OrderService protobuf definition
│   └── payment/payment.proto    # PaymentService protobuf definition
│
├── pkg/
│   ├── telemetry/
│   │   ├── provider.go          # TracerProvider setup (OTLP exporter, resource, sampler)
│   │   ├── sampler.go           # Custom ErrorAlwaysSampler
│   │   ├── middleware.go        # gRPC stats handlers, baggage helpers
│   │   └── sampler_test.go      # Sampler unit tests + benchmarks
│   └── chaos/
│       ├── chaos.go             # Chaos state store with auto-expiry
│       └── chaos_test.go        # Chaos unit tests + benchmarks
│
├── collector/
│   └── config.yaml              # OTel Collector pipeline configuration
│
├── web/
│   ├── src/
│   │   ├── components/
│   │   │   ├── ServiceMap.tsx       # D3 force-directed dependency graph
│   │   │   ├── LatencyChart.tsx     # recharts p50/p95/p99 latency
│   │   │   ├── TraceList.tsx        # Searchable trace list
│   │   │   ├── WaterfallView.tsx    # Span timeline waterfall
│   │   │   ├── ChaosPanel.tsx       # Chaos injection controls
│   │   │   ├── ServiceOverview.tsx  # Dashboard overview page
│   │   │   └── TraceExplorer.tsx    # Trace explorer page
│   │   ├── hooks/
│   │   │   ├── useMetrics.ts        # Polls /api/metrics every 5s
│   │   │   └── useTraces.ts         # Polls /api/chaos every 3s
│   │   ├── api/
│   │   │   └── client.ts            # Axios API client
│   │   ├── App.tsx                  # Router and layout
│   │   ├── main.tsx                 # Entry point
│   │   └── index.css                # Global styles
│   ├── Dockerfile
│   ├── nginx.conf
│   ├── package.json
│   ├── vite.config.ts
│   └── tsconfig.json
│
├── load/
│   └── generator.go             # Load generator binary
│
├── deploy/
│   ├── docker-compose.yaml      # Full stack one-command setup
│   ├── kind-config.yaml         # Kind cluster configuration
│   └── k8s/
│       ├── gateway.yaml         # Gateway Deployment + Service
│       ├── user.yaml            # User Deployment + Service
│       ├── order.yaml           # Order Deployment + Service
│       ├── payment.yaml         # Payment Deployment + Service
│       ├── collector.yaml       # Collector ConfigMap + Deployment + Service
│       └── jaeger.yaml          # Jaeger Deployment + Service
│
├── tests/
│   └── integration/
│       └── trace_test.go        # Integration tests
│
├── Makefile                     # Build automation
├── go.mod                       # Go module definition
└── README.md                    # This file
```

---

## Key Dependencies

### Go

| Package | Version | Purpose |
|---------|---------|---------|
| `go.opentelemetry.io/otel` | 1.43.0 | OTel API (tracer, baggage, propagation) |
| `go.opentelemetry.io/otel/sdk` | 1.43.0 | OTel SDK (TracerProvider, samplers, resource) |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` | 1.43.0 | OTLP gRPC exporter |
| `go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc` | 0.68.0 | gRPC stats handler for tracing |
| `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` | 0.68.0 | HTTP handler for tracing |
| `google.golang.org/grpc` | 1.81.1 | gRPC framework |

### Frontend

| Package | Version | Purpose |
|---------|---------|---------|
| `react` | 18.2 | UI framework |
| `d3` | 7.8 | Force-directed service map |
| `recharts` | 2.12 | Latency charts (p50/p95/p99) |
| `axios` | 1.6 | HTTP client |
| `react-router-dom` | 6.22 | Client-side routing |

### Infrastructure

| Image | Purpose |
|-------|---------|
| `jaegertracing/all-in-one:latest` | Jaeger backend with UI |
| `otel/opentelemetry-collector-contrib:latest` | OTel Collector with all components |
| `golang:1.22-alpine` | Go build image |
| `nginx:alpine` | Dashboard web server |

---

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make build` | Build all service binaries |
| `make run` | Run all services locally |
| `make test` | Run all unit tests |
| `make clean` | Remove build artifacts |
| `make proto` | Regenerate protobuf code |
| `make load` | Generate load (RPS=10, DURATION=60, ERROR_RATE=0.05) |
| `make docker-up` | Start full stack with Docker Compose |
| `make docker-down` | Stop and remove Docker containers |
| `make docker-logs` | Follow Docker Compose logs |
| `make kind-up` | Create Kind Kubernetes cluster |
| `make kind-down` | Delete Kind cluster |
| `make kind-load` | Load Docker images into Kind |
| `make k8s-deploy` | Deploy to Kubernetes |
| `make k8s-delete` | Remove Kubernetes resources |
| `make tidy` | Run `go mod tidy` |

---

## Milestones

| Week | Milestone | Status |
|------|-----------|--------|
| 1 | 4 services communicating via gRPC with no instrumentation | Complete |
| 2 | OTel SDK wired in all services, traces appearing in Jaeger | Complete |
| 3 | OTLP → Collector → Jaeger pipeline working, baggage propagation | Complete |
| 4 | Custom error sampler + chaos endpoint | Complete |
| 5 | React dashboard — service map + latency charts | Complete |
| 6 | Trace explorer + waterfall view | Complete |
| 7 | Load generator, Kubernetes manifests, README | Complete |
| 8 | Open PR to Jaeger's `jaeger-demo` repo or OTel Collector contrib | Pending |

---

## LFX Positioning

This project demonstrates the full trace pipeline from SDK to backend, suitable for contributions to:

- **Jaeger LFX Mentorship**: Production-like demo system with realistic multi-service tracing, custom samplers, and chaos engineering
- **OpenTelemetry Collector LFX Mentorship**: Full trace pipeline understanding — from SDK instrumentation through OTLP export, Collector processing, and backend delivery

### Resume Metrics

| Metric | Value |
|--------|-------|
| Spans per request | 8–12 for a full order flow |
| Error capture rate | 100% (vs 10% base sample rate) |
| Sampler overhead | 6.4 ns/op, 0 allocations |
| Chaos injection latency | < 1s to take effect |
| Dashboard update interval | 5s for metrics, 3s for chaos status |

---

## License

MIT License — see [LICENSE](LICENSE) for details.
