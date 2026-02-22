.PHONY: run test migrate proto

SPANNER_PROJECT=product-catalog
SPANNER_INSTANCE=product-catalog-instance
SPANNER_DATABASE=product-catalog-db

run:
	SPANNER_EMULATOR_HOST=localhost:9010 \
	SPANNER_PROJECT_ID=$(SPANNER_PROJECT) \
	SPANNER_INSTANCE_ID=$(SPANNER_INSTANCE) \
	SPANNER_DATABASE_ID=$(SPANNER_DATABASE) \
	go run ./cmd/server/main.go

migrate:
	gcloud spanner databases ddl update $(SPANNER_DATABASE) \
		--instance=$(SPANNER_INSTANCE) \
		--ddl-file=migrations/001_initial_schema.sql

test:
	SPANNER_EMULATOR_HOST=localhost:9010 \
	go test ./tests/e2e/... -v -timeout 60s

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/product/v1/product_service.proto