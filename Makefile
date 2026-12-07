.DEFAULT_GOAL := help

include .env
export

COMPOSE_FILE := infrastructure/compose/docker-compose.yml
COMPOSE := docker compose -f $(COMPOSE_FILE)
PATH := $(HOME)/go/bin:$(PATH)
export PATH

.PHONY: migrate generate openapi tidy build test test-e2e test-integration bench-ledger test-all up dev run images start observe logs ps reset down lint swiftui-app xcodegen ios-build ios-clean-build ios-run ios-run-inject help

migrate: ## apply new migrations to the local Postgres (needs make up first)
	go run ./cmd/migrate

generate: ## protobuf
	buf generate

openapi: ## OpenAPI spec from the gateway types, then TypeScript types for @ledger/client
	go run ./cmd/openapi > api/openapi.json
	bun run --cwd packages/client generate

tidy: ## go mod tidy
	go mod tidy

build: ## build every service into bin/
	go build -o bin/ ./cmd/...

test: ## Go unit tests and Node service tests
	go test ./...
	bun test apps packages

test-e2e: ## start a clean stack, run the integration suite, then stop it
	bash scripts/run-e2e.sh

test-integration: ## every endpoint, concurrency and ledger invariants against a running stack (needs make start first)
	go test -tags integration -count=1 ./...

bench-ledger: ## ledger write throughput and invariants against a running stack (needs make start first)
	go run ./tools/ledgerbench -users 2000 -duration 10s

test-all: test test-e2e

lint: ## buf, golangci-lint and oxlint
	buf lint
	golangci-lint run --build-tags integration ./...
	bun run lint

up: ## postgres + replica, pgbouncer, redis cluster, kafka, minio for `make dev`
	$(COMPOSE) --profile core up -d --wait postgres postgres-replica pgbouncer redis-1 redis-2 redis-3 redis-4 redis-5 redis-6 kafka minio
	$(COMPOSE) --profile core run --rm --no-deps redis-cluster-init
	$(COMPOSE) --profile core run --rm --build --no-deps migrate

dev: ## run all services (needs make up first)
	bash scripts/dev.sh

run: ## run one service on the host, e.g. `make run SVC=auth` (needs `make up` first)
	@test -n "$(SVC)" || { echo "usage: make run SVC=<service>"; exit 1; }
	bash scripts/dev.sh $(SVC)

images: ## build one image per service (ledger/<svc>:dev)
	$(COMPOSE) --profile apps build

start: ## core + app processes + kafka + minio
	$(COMPOSE) --profile core --profile apps up -d --build --wait

observe: ## otel collector, prometheus, tempo, grafana (http://localhost:3001)
	OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317 $(COMPOSE) --profile core --profile apps --profile observability up -d --build --wait

logs: ## follow service logs
	$(COMPOSE) --profile core --profile apps --profile observability logs -f

ps: ## list containers
	$(COMPOSE) --profile core --profile apps --profile observability ps

down: ## stop everything
	$(COMPOSE) --profile core --profile apps --profile observability down

reset: ## destroy volumes
	$(COMPOSE) --profile core --profile apps --profile observability down -v

swiftui-app: ## scaffold a SwiftUI app with XcodeGen, e.g. `make swiftui-app NAME=Wallet`
	bash scripts/new-swiftui-app.sh $(NAME)

xcodegen: ## regenerate an app's Xcode project and Zed completion, e.g. `make xcodegen APP=apps/wallet`
	@test -n "$(APP)" || { echo "usage: make xcodegen APP=apps/<name>"; exit 1; }
	bash scripts/xcodegen.sh $(APP)

ios-build: ## build the iOS app for the simulator outside Xcode
	zsh apps/ios/scripts/build.sh

ios-clean-build: ## wipe DerivedData and package caches, then build the iOS app
	zsh apps/ios/scripts/build.sh --clean

ios-run: ## build, launch on the simulator, and rebuild on every save
	zsh apps/ios/scripts/run.sh

ios-run-inject: ## launch with state-preserving hot reload via InjectionIII
	zsh apps/ios/scripts/run.sh --inject

help:
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*##/ {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
