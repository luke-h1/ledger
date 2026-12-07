# ledger

A fictional crypto service to learn GRPC and swift

Start every service in Docker with `make start`. The gateway is then at http://localhost:8080.

## Running

All commands are make targets. Run `make help` to see the full list.

| Command                 | What it starts                                                                                |
| ----------------------- | --------------------------------------------------------------------------------------------- |
| `make start`            | Infrastructure and all ten services in Docker.                                                |
| `make observe`          | `make start` plus the OTel collector, Tempo, Prometheus and Grafana.                          |
| `make up`               | Infrastructure only: Postgres and its replica, PgBouncer, the Redis cluster, Kafka and MinIO. |
| `make dev`              | All services on your machine. Run `make up` first.                                            |
| `make run SVC=auth`     | One service on your machine. Run `make up` first.                                             |
| `make images`           | Builds one image per service (`ledger/<service>:dev`). `make start` also builds them.         |
| `make migrate`          | Applies new migrations to the local Postgres. `make up` and `make start` also apply them.     |
| `make test-integration` | Runs the integration suite against a running stack (`make start` first).                      |
| `make bench-ledger`     | Measures ledger write throughput against a running stack, then checks the ledger invariants.  |
| `make test-e2e`         | Starts a clean stack, runs the integration suite, then stops the stack.                       |
| `make down`             | Stops everything. `make reset` also deletes the volumes.                                      |

All configuration is in the root `.env`. The host processes (`make dev`, `make run`) and the Docker services (`make start`) both read it. In Docker, `infrastructure/compose/docker-compose.yml` replaces only the addresses that change inside the Docker network, such as `localhost:5432` to `postgres:5432`.

## Services

| Service      | Purpose                                                                              | HTTP                  | gRPC           |
| ------------ | ------------------------------------------------------------------------------------ | --------------------- | -------------- |
| gateway      | Public REST and GraphQL API. Verifies JWTs and calls the other services.             | http://localhost:8080 | -              |
| auth         | Sign-up, login, refresh tokens, TOTP step-up. Issues JWTs and serves the JWKS.       | http://localhost:8081 | localhost:9091 |
| accounts     | User profiles and wallet addresses.                                                  | http://localhost:8082 | localhost:9092 |
| ledger       | Double-entry ledger: assets, balances, transfers, holds. Relays its outbox to Kafka. | http://localhost:8083 | localhost:9093 |
| prices       | Static asset price quotes. The gateway caches them in Redis.                         | http://localhost:8084 | localhost:9094 |
| chainsim     | Simulated chains for FAKEBTC (UTXO), FAKEETH and FAKEUSD (account), with a faucet.   | http://localhost:8085 | localhost:9095 |
| chainwatcher | Finds deposits on chainsim and credits the ledger after enough confirmations.        | http://localhost:8086 | localhost:9096 |
| withdrawals  | Withdrawal requests. Holds funds in the ledger and sends them to chainsim.           | http://localhost:8087 | localhost:9097 |
| notifier     | User event feed and push devices. Consumes ledger events from Kafka.                 | http://localhost:8088 | localhost:9098 |
| documents    | User documents, stored in MinIO.                                                     | http://localhost:8089 | localhost:9099 |

Each service also serves these endpoints on its HTTP port:

- `/healthz` (liveness): the process is up.
- `/readyz` (readiness): the dependencies of the service (Postgres, Redis) respond. It returns 503 while the service shuts down.
- `/metrics`: Prometheus metrics.

Each gRPC server also registers the standard `grpc.health.v1.Health` service. Health checks do not need the service token.

## RPC

The services talk to each other over gRPC. The proto files are in `api/proto/ledger/v1` (package `ledger.v1`), and the generated Go code is in `gen/go`. After you change a proto file, run `make generate`.

| Service      | gRPC service          | Methods                                                                                                                                                                                                                      |
| ------------ | --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| auth         | `AuthService`         | SignUp, Login, Refresh, Logout, SetupTOTP, ConfirmTOTP, VerifyStepUp                                                                                                                                                         |
| accounts     | `AccountsService`     | EnsureProfile, GetProfile, BatchGetProfiles, ListWallets, GetDepositAddress                                                                                                                                                  |
| ledger       | `LedgerService`       | ListAssets, RegisterAsset, EnsureUserAccounts, Mint, Transfer, GetBalance, BatchGetBalances, ListEntries, ListTransfers, ApplyDeposit, ReverseDeposit, CreateHold, ReleaseHold, SettleHold, CheckInvariants, RebuildBalances |
| prices       | `PriceService`        | ListPrices, GetPrice                                                                                                                                                                                                         |
| chainsim     | `ChainSimService`     | Mine, Send, Faucet, GetTip, ForceReorg                                                                                                                                                                                       |
| chainwatcher | `ChainWatcherService` | GetDeposit, ListDeposits                                                                                                                                                                                                     |
| withdrawals  | `WithdrawalService`   | CreateWithdrawal, GetWithdrawal, ListWithdrawals                                                                                                                                                                             |
| notifier     | `NotifierService`     | ListEvents, RegisterDevice                                                                                                                                                                                                   |
| documents    | `DocumentsService`    | CreateDocument, GetDocument, ListDocuments                                                                                                                                                                                   |

Every call must send `authorization: Bearer <SERVICE_TOKEN>` metadata. The local token is `dev-service-token`. The servers do not register gRPC reflection, so give `grpcurl` the proto file:

```sh
grpcurl -plaintext -import-path api/proto -proto ledger/v1/prices.proto \
  -H 'authorization: Bearer dev-service-token' \
  localhost:9094 ledger.v1.PriceService/ListPrices
```

### Ledger reads and the replica

The ledger reads balances and entries from the replica at `DATABASE_REPLICA_URL`. A replica can lag behind the primary. To read your own write, send the sequence number of that write as `min_sequence` on `GetBalance`, `BatchGetBalances` or `ListEntries`. If the replica does not have the transfer with that sequence yet, the ledger reads from the primary. `GetBalanceResponse.from_replica` tells you which database answered.

Through the gateway, a transfer response has an `X-Ledger-Sequence` header. Send that value back in the `X-Ledger-Min-Sequence` header on `GET /v1/balances` and `GET /v1/entries`.

## Infrastructure

| Component        | Purpose                                                                                                            | URL                                   |
| ---------------- | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------- |
| PgBouncer        | Transaction pool in front of the primary (`ledger`) and the replica (`ledger_replica`). All services connect here. | localhost:6432                        |
| Postgres primary | Postgres 18. All writes. Runs the migrations in `infrastructure/postgres/migrations`.                              | localhost:5432                        |
| Postgres replica | Streaming read replica for ledger reads.                                                                           | localhost:5433                        |
| Redis cluster    | 3 primaries and 3 replicas.                                                                                        | localhost:7000-7005                   |
| Kafka            | Ledger event stream.                                                                                               | localhost:19092                       |
| MinIO            | Document storage.                                                                                                  | http://localhost:9000 (console :9001) |
| Grafana          | Dashboards and traces (`make observe`).                                                                            | http://localhost:3001                 |
| Prometheus       | Metrics (`make observe`).                                                                                          | http://localhost:9090                 |
| OTel collector   | OTLP traces from the services (`make observe`).                                                                    | localhost:4317                        |

## API contract

The gateway types are the source of truth. `make openapi` writes `api/openapi.json` and regenerates the TypeScript types in `packages/client/src/schema.d.ts`. The gateway serves the spec at http://localhost:8080/openapi.json and a Scalar reference at http://localhost:8080/docs.

- **Web:** zod schemas in `apps/web/services` must satisfy the generated types, so a spec change fails `tsc`.
- **iOS:** the `LedgerAPI` target in `apps/ios/Packages/LedgerKit` generates Swift types from the same file on every build. `LedgerKit` maps them to its models in `Networking/Wire.swift`.
- **Go:** a test fails when a route is missing from the spec or when `api/openapi.json` is stale.

## API testing

The Insomnia collection and the instructions to test each endpoint are in [`insomnia/`](insomnia/README.md).

## iOS

SwiftUI client in `apps/ios`. iOS 26, Liquid Glass, Swift 6 strict concurrency. The API client, auth, event stream and stores live in the `LedgerKit` package.

```sh
apps/ios/scripts/run.sh          # build, install and launch on a simulator, rebuild on save
apps/ios/scripts/run.sh --once   # build, install, launch, exit
```

Launch arguments: `--demo` (seeded data, no API), `--tab activity|settings`, `--open-asset <id>`, `--open-send`, `--open-receive`. `swift run ledger-reflex` in `apps/ios/Packages/LedgerKit` drives the app model headless, and the tests in that package use the same console.

| Login                        | Wallet                         | Asset                        |
| ---------------------------- | ------------------------------ | ---------------------------- |
| ![Login](docs/ios/login.png) | ![Wallet](docs/ios/wallet.png) | ![Asset](docs/ios/asset.png) |

| Send                       | Receive                          | Activity                           | Settings                           |
| -------------------------- | -------------------------------- | ---------------------------------- | ---------------------------------- |
| ![Send](docs/ios/send.png) | ![Receive](docs/ios/receive.png) | ![Activity](docs/ios/activity.png) | ![Settings](docs/ios/settings.png) |

1. **Login.** Email and password, or sign up. The token goes to the Keychain and refreshes on launch.
2. **Wallet.** Total balance and change for the day, then Send, Receive and Fund (faucet). Each asset row opens the asset.
3. **Asset.** Price, scrubbable chart with 1H to 1Y ranges, your balance, Send and Receive.
4. **Send.** Amount on a keypad with Max, then Confirm with the recipient account ID, then Sent. Each transfer carries an idempotency key.
5. **Receive.** QR code and account ID with Copy and Share.
6. **Activity.** Transfers grouped by day, paged, updated live from the event stream.
7. **Settings.** Profile, live feed status, server, account ID, log out.

## Web

Next.js client in `apps/web`. It calls the gateway from the browser with a bearer token kept in memory and sessionStorage. The API layer is one object per domain in `apps/web/services`, each method a `ledgerRequest(schema, path, options)` call parsed with zod.

```sh
bun install
cd apps/web && bun run dev       # http://localhost:3000, API at NEXT_PUBLIC_API_URL (default http://localhost:8080)
```

Pages: `/login`, `/` (portfolio), `/assets/[id]`, `/send`, `/receive`, `/activity`.

The shared TypeScript packages are in `packages/`: `@ledger/client` (fetch with retries, replayable only with an `Idempotency-Key`) and `@ledger/money`.
