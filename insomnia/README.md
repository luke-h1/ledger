# Test the API with Insomnia

`collection.json` is an Insomnia collection for the public gateway API. It also has requests for the health endpoints of each service.

## Before you start

1. Start the stack with `make start`.
2. Make sure that `curl http://localhost:8080/readyz` returns `{"status":"ready"}`.

## Import the collection

1. In Insomnia, select **Import**.
2. Select `insomnia/collection.json`.
3. Open the **Ledger API** collection.
4. In the environment menu, select **Local (make start)**.

The environment has these values:

| Name                                | Value                                                    |
| ----------------------------------- | -------------------------------------------------------- |
| `base_url`                          | `http://localhost:8080` (the gateway)                    |
| `ws_url`                            | `ws://localhost:8080`                                    |
| `email`, `password`, `display_name` | The user for **Sign up** and **Login**                   |
| `admin_email`, `admin_password`     | `admin@ledger.local` and `admin-password-dev`            |
| `totp_code`                         | `000000`, the dev TOTP code (`TOTP_DEV_CODE` in `.env`)  |
| `asset_id`                          | `FAKEUSD`                                                |
| `access_token` and others           | Response tags. Insomnia fills them from other responses. |

## Run the requests in this order

1. **Auth / Sign up**. Do this one time. If you get 409, the user exists. Go to the next step.
2. **Auth / Login**. This gives `access_token`.
3. **Faucet & Deposits / Faucet**. This sends 500 FAKEUSD on chainsim to your deposit address.
4. Wait approximately 10 seconds. chainwatcher credits the ledger after the asset has enough confirmations.
5. **Faucet & Deposits / List deposits** and **Balances & Ledger / List balances**. Make sure that the deposit and the balance show.
6. **Auth / Sign up recipient**. This makes a new user each time and gives `recipient_id`.
7. **Balances & Ledger / Transfer**. This sends 10 FAKEUSD to the recipient.
8. **Balances & Ledger / List balances (read your write)**.
9. **Withdrawals / Create withdrawal (small)**. This sends 5 FAKEUSD to your deposit address. `dest_address` must have the form `<asset in lower case>1<40 hex characters>`, for example `fakeusd1` and then 40 hex characters. Any other value returns 400.
10. **Auth / Step-up**, then **Withdrawals / Create withdrawal (step-up)**.
11. **Documents**, **Events** and **GraphQL** in any order.

To use a different user, change `email` in the environment. Then run **Sign up** and **Login** again.

## How the token chaining works

Some environment values are Insomnia response tags. A response tag reads a value from the last response of a different request.

| Value             | Source request               | Field                      |
| ----------------- | ---------------------------- | -------------------------- |
| `access_token`    | Auth / Login                 | `$.access_token`           |
| `admin_token`     | Auth / Login as admin        | `$.access_token`           |
| `stepup_token`    | Auth / Step-up               | `$.access_token`           |
| `recipient_id`    | Auth / Sign up recipient     | `$.user.id`                |
| `deposit_address` | Faucet & Deposits / Faucet   | `$.address`                |
| `ticket`          | Events / Issue stream ticket | `$.ticket`                 |
| `min_sequence`    | Balances & Ledger / Transfer | `X-Ledger-Sequence` header |

`access_token` and `admin_token` send Login again when the last response is older than 14 minutes. An access token expires after 15 minutes (`ACCESS_TTL`).

If a request shows an error about a response tag, run the source request first.

Requests that need a user send `Authorization: Bearer {{ _.access_token }}`.

## Refresh and logout

Login sets an HTTP-only `refresh_token` cookie. Insomnia keeps it in the cookie jar.

- **Refresh** uses the cookie and returns a new access token.
- **Logout** revokes the cookie. After Logout, Refresh returns 401 `invalid or expired refresh token`. The access token stays valid until it expires.

## Idempotency

These requests need an `Idempotency-Key` header:

- `POST /v1/transfers`
- `POST /v1/withdrawals`
- `POST /v1/documents`
- `POST /v1/admin/mint`
- `POST /v1/admin/cache/purge`

The collection sets the header to `{% uuid 'v4' %}`, so each send is a new request.

To test a replay:

1. Change the header to a fixed value, for example `test-1`.
2. Send the request two times. The second response has `"replayed": true`.
3. Change the body and send again with the same key. The gateway returns 409.

If you do not send the header, the gateway returns 400.

## Read your own write

The ledger can read balances and entries from the Postgres replica. The replica can lag behind the primary.

1. Send **Transfer**. The response has an `X-Ledger-Sequence` header.
2. Send **List balances (read your write)**. It sends that value in `X-Ledger-Min-Sequence`.

If the replica has not applied that sequence, the ledger reads from the primary. `GET /v1/entries` also accepts the header.

## Step-up and TOTP

A withdrawal above 100 USD needs a step-up token. Without it, the gateway returns 403 `step-up required`.

1. Optional: send **TOTP setup**, then **TOTP confirm** with `000000`.
2. Send **Step-up** with `000000`. This gives `stepup_token`.
3. Send **Create withdrawal (step-up)** in the next 5 minutes.

In local dev, the auth service accepts `000000` as the TOTP code (`TOTP_DEV_CODE`). Any other wrong code returns 403 `invalid code`.

## Admin requests

Send **Login as admin** first. The auth service makes this user at startup.

- **Admin mint** adds funds to a user. It sends to `recipient_id`.
- **Admin cache purge** deletes the cached prices and returns the deleted keys, for example `{"purged": true, "keys": ["price:all", "price:FAKEUSD"]}`. The next price request loads the prices again.

A normal user gets 403 `admin scope required`.

## GraphQL

`/v1/graphql` follows GraphQL over HTTP. The collection uses the Insomnia GraphQL body, so you can edit the query and the variables in separate panes.

- `POST` takes a JSON body with `query` and optional `variables` and `operationName`.
- `GET` takes the same values as query parameters. `variables` is a JSON string. `GET` works for queries only. A mutation over `GET` returns 405.

```json
{
  "query": "query Price($assetId: String!) { price(assetId: $assetId) { assetId price quote } }",
  "variables": { "assetId": "FAKEBTC" },
  "operationName": "Price"
}
```

The fields are `assets`, `prices`, `price(assetId)`, `balances` and `transfers(limit)`. `balances` and `transfers` need a bearer token. Without one, they are empty lists.

Errors:

- A body that is not valid JSON, a missing `query`, or `variables` that is not an object returns 400.
- A query with a syntax or validation error returns 200 with an `errors` array, as the GraphQL specification says.
- A query deeper than 6 levels returns 400 `query is too deep`. A query with more than 50 fields returns 400 `query selects too many fields`. Fragments count toward both limits.

## Event stream (websocket)

1. Send **Events / Issue stream ticket**. A ticket is valid for 60 seconds and works for one connection only. To connect again, issue a new ticket.
2. Open **Events / Event stream (WebSocket)** and select **Connect**.

The gateway sends all your events, then each new event, as JSON text messages.

If your Insomnia version does not import the WebSocket request, use a different client:

```sh
websocat "ws://localhost:8080/v1/events/stream?ticket=<ticket>"
```

## Service health

The **Service health** folder has `/healthz` and `/readyz` for each service on ports 8080 to 8089. It also has the auth JWKS.

- `/healthz` returns 200 when the process runs.
- `/readyz` returns 200 when Postgres and Redis respond. It returns 503 while the service shuts down.

## Test the internal gRPC services

The gateway calls the services over gRPC. You do not need these calls for the Insomnia collection, but you can call the services directly with `grpcurl`.

The servers do not have gRPC reflection. Give `grpcurl` the proto files from `api/proto`. Each call must send the service token (`SERVICE_TOKEN`, `dev-service-token` in local dev).

```sh
grpcurl -plaintext -import-path api/proto -proto ledger/v1/prices.proto \
  -H 'authorization: Bearer dev-service-token' \
  localhost:9094 ledger.v1.PriceService/ListPrices
```

The gRPC ports are 9091 (auth) to 9099 (documents). The main README lists each service and its methods.

Each server also has the standard `grpc.health.v1.Health` service. A health check does not need the token:

```sh
grpc_health_probe -addr=localhost:9093
```

## Test with curl only

```sh
B=http://localhost:8080
EMAIL="me-$RANDOM@ledger.local"

TOKEN=$(curl -s -X POST $B/v1/auth/signup -H 'content-type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"correct-horse-battery\",\"display_name\":\"Me\"}" | jq -r .access_token)
AUTH="authorization: Bearer $TOKEN"

curl -s -H "$AUTH" $B/v1/me
curl -s -X POST -H "$AUTH" -H 'content-type: application/json' $B/v1/faucet \
  -d '{"asset_id":"FAKEUSD","amount":"500"}'
sleep 10
curl -s -H "$AUTH" $B/v1/balances

TO=$(curl -s -X POST $B/v1/auth/signup -H 'content-type: application/json' \
  -d "{\"email\":\"to-$RANDOM@ledger.local\",\"password\":\"correct-horse-battery\",\"display_name\":\"To\"}" | jq -r .user.id)
curl -s -X POST -H "$AUTH" -H 'content-type: application/json' -H "Idempotency-Key: $(uuidgen)" \
  $B/v1/transfers -d "{\"asset_id\":\"FAKEUSD\",\"amount\":\"10\",\"to_user_id\":\"$TO\"}"
```
