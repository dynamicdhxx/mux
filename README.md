# Adaptive Workflow Execution Engine

Event-driven orchestration with Go, Temporal, Kafka, and Postgres. Provides gRPC + REST API to register and execute YAML-defined workflows, routes tasks to workers via Kafka, and tracks state in Postgres (with in-memory fallback).

## Features
- Workflow registration and execution (gRPC + REST)
- Temporal workflows publish tasks to Kafka and await task.completed signals
- Kafka producer/consumer with optional DLQ
- Completion bridge from Kafka to Temporal signals
- Go worker example that consumes tasks and emits completions
- Postgres repository (or in-memory) with migrations
- Prometheus metrics at `/metrics`
- Env overrides for Kafka/Temporal/Postgres

## Prerequisites
- Go 1.21+
- Docker + docker-compose
- Protobuf toolchain: `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`

## Setup
```bash
# Optional: regenerate protobufs
make proto        # or ./tools/proto_gen.sh

# Recommended: format and tidy
gofmt -w .
go mod tidy
```

## Run dependencies
```bash
docker-compose up -d  # starts Kafka/Zookeeper, Temporal, Postgres
```

## Environment (examples)
```bash
export USE_POSTGRES=true
export KAFKA_BROKERS=localhost:9092
export TEMPORAL_ADDRESS=localhost:7233
export TEMPORAL_NAMESPACE=default
export TEMPORAL_TASK_QUEUE=workflow-tasks
export POSTGRES_HOST=localhost
export POSTGRES_PORT=5432
export POSTGRES_USER=postgres
export POSTGRES_PASSWORD=root
export POSTGRES_DB=workflows
```

If `USE_POSTGRES` is unset, the service uses an in-memory repo.

## Run services
```bash
# API + Temporal worker + Kafka bridge
go run ./...

# Go worker (Kafka task processor)
go run ./executor/go-worker
```

## REST smoke test
```bash
# Register workflow
curl -XPOST localhost:8080/workflows \
  -H 'Content-Type: application/json' \
  -d '{"name":"demo","definition_yaml":"name: demo\nsteps:\n  - resize\n  - detect"}'

# Execute workflow
curl -XPOST localhost:8080/workflows/execute \
  -H 'Content-Type: application/json' \
  -d '{"workflow_name":"demo"}'
# => note run_id

# Check status
curl localhost:8080/executions/<run_id>

# Metrics
curl localhost:8080/metrics
```

## Notes
- Only the Go worker is fully wired; other language workers are stubs.
- `workflow.pb.go` is hand-written; regenerate with `make proto` for production.
- Ensure Docker services are up (Kafka/Temporal/Postgres) before running the app.***

