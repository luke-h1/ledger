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

## API testing

The Insomnia collection and the instructions to test each endpoint are in [`insomnia/`](insomnia/README.md).
