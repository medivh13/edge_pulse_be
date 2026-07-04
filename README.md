# EdgePulse Backend

## Overview

EdgePulse Backend is a real-time system simulation API that demonstrates how backend systems behave under traffic spikes, buffer pressure, worker bottlenecks, latency growth, deadline misses, and overload conditions.

It is a Go-based interactive backend engineering lab designed to simulate:

- incoming event streams
- worker processing capacity
- bounded buffers
- queue behavior
- ring buffer behavior
- traffic spikes
- overload
- latency
- deadline misses
- dropped events

The backend is intended to be connected to a frontend dashboard later, where simulation summaries, timelines, and comparisons can be visualized.

## Why This Project Exists

This project is not a CRUD app. EdgePulse Backend is built to demonstrate backend and systems engineering topics that are often difficult to show in a conventional portfolio project.

It focuses on:

- concurrency-oriented thinking
- system pressure
- backpressure behavior
- latency under load
- resilience trade-offs
- real-time system constraints
- observability-friendly API design

The goal is to make system behavior visible through API responses: what happens when events arrive faster than workers can process them, how different buffer strategies change latency and data loss, and why overload is a design trade-off rather than a single failure mode.

## Core Concepts

### Event Stream

An event stream is a virtual source that generates incoming events during a simulation. Events are generated at a configured rate and enter the system through a bounded buffer.

### Worker Capacity

Worker capacity represents how many events workers can process during each virtual tick. Capacity depends on worker count and scenario-specific processing speed.

### Buffer Pressure

Buffer pressure happens when incoming events arrive faster than workers can process them. As pressure increases, the buffer fills, latency rises, and events may be dropped.

### Deadline Miss

A deadline miss occurs when an event is processed too late compared to its allowed time window. Deadline misses are a signal that the system is no longer keeping up with expected responsiveness.

### Dropped Events

Dropped events are events that cannot be processed because the system is overloaded or because the selected buffer strategy discards them. Queue buffers reject new events when full, while ring buffers overwrite older events.

### Queue vs Ring Buffer

A queue preserves older events and processes them in FIFO order. This keeps ordering intact, but old events may wait long enough to increase latency and miss deadlines.

A ring buffer prefers fresh events by overwriting older events when full. This can reduce latency in real-time systems, but it sacrifices completeness.

## Features

- Health check API
- Readiness API
- Scenario listing API
- Start simulation API
- Get simulation result API
- Timeline API
- Compare API
- Clean architecture
- DTO separation
- General response layer
- In-memory repository
- Virtual simulation engine
- Queue buffer strategy
- Ring buffer strategy

## Architecture

EdgePulse Backend uses a clean architecture style with separated responsibilities:

- `cmd/api` starts the application.
- `internal/app` wires dependencies together.
- `internal/config` loads runtime configuration.
- `internal/domain` contains entities, repository interfaces, and domain service contracts.
- `internal/usecase` coordinates application flow.
- `internal/simulation` contains the virtual simulation engine and buffer implementations.
- `internal/infrastructure` contains repository implementations.
- `internal/transport/http` contains HTTP handlers, router, middleware, server setup, and response helpers.

Handlers are intentionally thin. Use cases coordinate validation, engine execution, persistence, and DTO mapping. The simulation engine contains the simulation logic. Repository access is abstracted through interfaces, and current storage is in-memory.

```text
HTTP Request
    ↓
Chi Router
    ↓
Handler
    ↓
Usecase
    ↓
Simulation Engine
    ↓
Repository Interface
    ↓
In-Memory Repository
```

## Project Structure

```text
edge_pulse_be/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── app/
│   │   └── app.go
│   ├── config/
│   │   └── config.go
│   ├── domain/
│   │   ├── entity/
│   │   │   ├── event.go
│   │   │   ├── simulation.go
│   │   │   └── simulation_timeline.go
│   │   ├── repository/
│   │   │   └── simulation_repository.go
│   │   └── service/
│   │       └── simulation_engine.go
│   ├── dto/
│   │   ├── health_dto.go
│   │   ├── simulation_compare_dto.go
│   │   ├── simulation_dto.go
│   │   └── simulation_timeline_dto.go
│   ├── infrastructure/
│   │   └── repository/
│   │       └── memory/
│   │           └── simulation_repository.go
│   ├── simulation/
│   │   ├── buffer/
│   │   │   ├── buffer.go
│   │   │   ├── queue_buffer.go
│   │   │   └── ring_buffer.go
│   │   ├── engine/
│   │   │   ├── engine.go
│   │   │   ├── explanation.go
│   │   │   └── scenario.go
│   │   └── metrics/
│   │       └── latency.go
│   ├── transport/
│   │   └── http/
│   │       ├── handler/
│   │       │   ├── health_handler.go
│   │       │   └── simulation_handler.go
│   │       ├── middleware/
│   │       │   └── request_logger.go
│   │       ├── response/
│   │       │   └── response.go
│   │       ├── router/
│   │       │   └── router.go
│   │       └── server/
│   │           └── server.go
│   └── usecase/
│       └── simulation_usecase.go
├── go.mod
├── go.sum
└── README.md
```

## API Endpoints

| Method | Endpoint | Purpose | Request Body | Response |
|---|---|---|---|---|
| `GET` | `/api/v1/health` | Checks whether the API process is running. | None | Service health status and version. |
| `GET` | `/api/v1/ready` | Checks whether the API is ready to serve requests. | None | Service readiness status. |
| `GET` | `/api/v1/scenarios` | Lists supported simulation scenarios. | None | Scenario codes, names, and descriptions. |
| `POST` | `/api/v1/simulations` | Runs one simulation using the selected scenario and buffer strategy. | Simulation input JSON. | Simulation summary, explanation, and simulation ID. |
| `GET` | `/api/v1/simulations/{id}` | Retrieves a stored simulation result. | None | Simulation summary and explanation. |
| `GET` | `/api/v1/simulations/{id}/timeline` | Retrieves per-tick timeline data for charts. | None | Timeline points with traffic, processing, latency, buffer, and status data. |
| `POST` | `/api/v1/simulations/compare` | Runs queue and ring buffer simulations side by side using the same input. | Comparison input JSON. | Queue result, ring buffer result, interpretations, and comparison summary. |

### Start Simulation Request

```json
{
  "scenario": "traffic_spike",
  "duration_seconds": 20,
  "buffer_strategy": "queue",
  "workers": 4,
  "event_rate_per_second": 1000
}
```

### Compare Simulation Request

```json
{
  "scenario": "queue_vs_ring_buffer",
  "duration_seconds": 20,
  "workers": 4,
  "event_rate_per_second": 1000
}
```

## How to Run Locally

Install dependencies and start the API:

```bash
go mod tidy
go run ./cmd/api
```

The API runs on port `8080` by default.

Use `APP_PORT` to override the port:

```bash
APP_PORT=8081 go run ./cmd/api
```

For deployment platforms such as Vercel, the runtime-provided `PORT` environment variable is used automatically. Port selection priority is:

```text
PORT -> APP_PORT -> 8080
```

The backend supports graceful shutdown. It listens for `SIGINT` and `SIGTERM`, stops accepting new requests, and gives in-flight requests a short timeout to complete before shutting down.

## Example Requests

### Health Check

```bash
curl http://localhost:8080/api/v1/health
```

### List Scenarios

```bash
curl http://localhost:8080/api/v1/scenarios
```

### Start Simulation

```bash
curl -X POST http://localhost:8080/api/v1/simulations \
  -H "Content-Type: application/json" \
  -d '{"scenario":"traffic_spike","duration_seconds":20,"buffer_strategy":"queue","workers":4,"event_rate_per_second":1000}'
```

### Get Simulation Result

```bash
curl http://localhost:8080/api/v1/simulations/{simulation_id}
```

### Get Simulation Timeline

```bash
curl http://localhost:8080/api/v1/simulations/{simulation_id}/timeline
```

### Compare Queue vs Ring Buffer

```bash
curl -X POST http://localhost:8080/api/v1/simulations/compare \
  -H "Content-Type: application/json" \
  -d '{"scenario":"queue_vs_ring_buffer","duration_seconds":20,"workers":4,"event_rate_per_second":1000}'
```

## Simulation Scenarios

| Scenario | Description |
|---|---|
| `normal_traffic` | Simulates stable incoming traffic where worker capacity is usually enough. |
| `traffic_spike` | Simulates normal traffic, then a temporary spike, then recovery. |
| `slow_worker` | Simulates workers processing events more slowly, causing latency to rise even without a major traffic spike. |
| `overload` | Simulates sustained traffic above worker capacity, increasing dropped events and deadline misses. |
| `queue_vs_ring_buffer` | Simulates pressure designed to highlight the trade-offs between queue and ring buffer behavior. |

## Buffer Strategies

| Strategy | Behavior | Trade-off |
|---|---|---|
| `queue` | Preserves older events and processes them in FIFO order. | Can increase latency and deadline misses under overload. |
| `ring_buffer` | Overwrites older events when full to keep newer events. | Can reduce latency but sacrifices completeness. |

## Response Format

Success responses use a consistent envelope:

```json
{
  "success": true,
  "message": "message here",
  "data": {}
}
```

Error responses use the same shape with structured error details:

```json
{
  "success": false,
  "message": "error message here",
  "error": {
    "code": "ERROR_CODE",
    "details": "error details here"
  }
}
```

## Current Limitations

- Storage is currently in-memory.
- Simulation results disappear after server restart.
- No database yet.
- No authentication yet.
- No frontend in this repository.
- No WebSocket or live streaming yet.
- Simulation is virtual and discrete, not real-time wall-clock execution.

These limits are intentional for the current stage. The project focuses first on a clear backend architecture and a deterministic simulation model that can support future visualization and persistence.

## Planned Frontend Integration

EdgePulse Backend is designed to support a frontend dashboard in a future repository named `edge_pulse_fe`.

The frontend can use:

- simulation summaries for result cards
- timeline data for charts
- compare results for side-by-side visual explanation

A future frontend can point to the backend with an environment variable such as:

```bash
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
```

No frontend code is included in this repository.

## Roadmap

- [x] Clean architecture backend skeleton
- [x] Health and readiness APIs
- [x] Simulation Engine V1
- [x] Timeline API
- [x] Queue vs Ring Buffer Compare API
- [ ] Frontend dashboard
- [ ] CORS configuration for frontend deployment
- [ ] PostgreSQL persistence
- [ ] Docker setup
- [ ] WebSocket/live simulation stream
- [ ] Benchmark report
- [ ] Technical case study documentation

## Tech Stack

- Go
- chi router
- standard library HTTP server
- in-memory repository
- clean architecture
