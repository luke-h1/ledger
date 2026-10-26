COMPOSE_FILE := deploy/compose/docker-compose.yml
COMPOSE := docker compose -f $(COMPOSE_FILE)
PATH := $(HOME)/go/bin:$(PATH)
export PATH

.PHONY: generate tidy build test test-e2e test-all up demo reset down lint

generate: ## protobuf
	buf generate

tidy:
	go mod tidy

build:
	go build ./...

test: ## Go unit tests and Node service tests
	go test ./...
	bun test packages apps

test-e2e: ## compose core + API e2e
	bash scripts/run-e2e.sh

test-all: test test-e2e

lint:
	buf lint
	go test ./...
	bun test packages apps

up: ## core profile
	$(COMPOSE) --profile core up -d --build --wait

demo: ## core + app processes + kafka + minio
	$(COMPOSE) --profile core --profile apps up -d --build --wait

down:
	$(COMPOSE) --profile core --profile apps --profile observability --profile tools down

reset: ## destroy volumes
	$(COMPOSE) --profile core --profile apps --profile observability --profile tools down -v

.PHONY: help
help:
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
