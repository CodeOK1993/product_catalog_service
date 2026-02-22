# Product Catalog Service

A production-style Product Catalog Service built with Go, Google Cloud Spanner, gRPC, and Domain-Driven Design.

## Tech Stack
- Go 1.21+
- Google Cloud Spanner (emulator for local dev)
- gRPC + Protocol Buffers
- Clean Architecture + DDD
- Transactional Outbox Pattern

## Prerequisites
- Docker + Docker Compose
- Go 1.21+
- gcloud CLI
- protoc + protoc-gen-go + protoc-gen-go-grpc

## Setup

### 1. Start Spanner Emulator
```bash
docker-compose up -d
```

### 2. Configure gcloud
```bash
export SPANNER_EMULATOR_HOST=localhost:9010

gcloud config configurations create emulator
gcloud config set auth/disable_credentials true
gcloud config set project product-catalog
gcloud config set api_endpoint_overrides/spanner http://localhost:9020/
```

### 3. Create Instance and Database
```bash
gcloud spanner instances create product-catalog-instance \
  --config=emulator-config \
  --description="Product Catalog Local" \
  --nodes=1

gcloud spanner databases create product-catalog-db \
  --instance=product-catalog-instance

# Verify
gcloud spanner instances list
```

### 4. Run Migrations
```bash
make migrate

# Verify tables
gcloud spanner databases ddl describe product-catalog-db \
  --instance=product-catalog-instance
```

### 5. Generate Proto (only if you change .proto file)
```bash
make proto
```

### 6. Run Tests
```bash
make test
```

### 7. Start Server
```bash
make run
```
Server starts on `:50051`

## Architecture

### Layers
- **Domain** — pure business logic, zero external dependencies
- **Usecases** — orchestrate domain + repositories, apply commit plans
- **Repository** — Spanner implementation, returns mutations never applies them
- **Transport** — thin gRPC handlers, validation only

### Key Patterns
- **Golden Mutation Pattern** — every write: load → domain method → build plan → apply
- **CommitPlan** — collects mutations, applies atomically in one Spanner transaction
- **Transactional Outbox** — events stored in same transaction as data changes
- **CQRS** — commands go through domain aggregate, queries read directly from repo
- **Change Tracking** — only dirty fields are updated in Spanner

## Design Decisions
- `*big.Rat` for all money calculations — no floating point precision loss
- Spanner `NUMERIC` maps to `*big.Rat` directly
- Domain layer has zero external imports — pure Go only
- Queries reuse repository layer — no duplicate Spanner logic
- `Reconstitute()` used to rebuild aggregate from DB — no business rules triggered# product-catalog-service
