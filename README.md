# Mundo Invest API

Internal REST API to manage investor clients and their invested net worth, with
a **simulated** mapping to [Pipefy](https://www.pipefy.com/) via GraphQL: data is
persisted locally in PostgreSQL and the Pipefy mutations follow the official
[API spec](https://api-docs.pipefy.com/reference/mutations/overview/) — in simulated mode
the adapter logs the exact GraphQL payload and returns a fake card id instead of
calling the network.

## Architecture

Clean Architecture with a strict dependency rule:

```
interfaces/http  ->  usecase  ->  domain  <-  infrastructure
```

- **`internal/domain`** — entities (with the business rules), repository/gateway
  ports and application errors. Zero external dependencies.
- **`internal/usecase`** — orchestration. Depends only on domain abstractions.
- **`internal/infrastructure`** — pgx repositories and the simulated Pipefy adapter.
- **`internal/interfaces/http`** — Gin handlers, centralised error middleware and router.

```
cmd/api/main.go                          # entrypoint + manual DI
internal/
  domain/
    entity/        client.go             # Client + CalculatePriority (business rule)
                   webhook_event.go
    repository/    client_repository.go  # ClientRepository port
                   event_repository.go   # EventRepository port
    gateway/       pipefy_gateway.go      # PipefyGateway port
    apperr/        errors.go             # sentinel errors -> HTTP status
  usecase/         create_client.go
                   process_webhook.go
                   *_test.go             # the 3 mandatory tests + mocks
  infrastructure/
    database/postgres/  client_repo.go event_repo.go
    database/migrations/ 001_init.sql
    pipefy/             client.go        # mutations + simulated adapter
  interfaces/http/  handler/ middleware/ router.go
```

> **Design note.** The `PipefyGateway` port lives in `domain/gateway` (not in
> `infrastructure/pipefy`) so use cases depend only on domain abstractions. The
> `ClientRepository` port also exposes `UpdatePipefyCardID`, required by the
> create-client flow to store the card id returned after persisting the client.

## Tech stack

| Concern     | Choice                                   |
|-------------|------------------------------------------|
| Language    | Go 1.22+                                 |
| HTTP        | Gin                                      |
| Database    | PostgreSQL 16 (driver `pgx/v5`)          |
| Validation  | `go-playground/validator/v10`            |
| Tests       | `testify` (assert + mock)                |
| Config      | `joho/godotenv`                          |

## Requirements

- **Go 1.22+**
- **Docker + Docker Compose** for the full local stack (Postgres + migration).
  The mandatory unit tests use mocks and do **not** require Docker.

## Configuration

Environment variables (see [`.env.example`](.env.example)):

| Variable         | Default                                                                   | Description                                            |
|------------------|---------------------------------------------------------------------------|--------------------------------------------------------|
| `DATABASE_URL`   | `postgres://user:password@localhost:5433/mundoinvest?sslmode=disable`     | PostgreSQL connection string (host port `5433`)        |
| `SERVER_PORT`    | `8090`                                                                    | Port the API listens on (locally)                      |
| `PIPEFY_PIPE_ID` | `PIPE_ID_PLACEHOLDER`                                                      | Pipe id used to build the `createCard` payload         |
| `PIPEFY_API_URL` | `https://api.pipefy.com/graphql`                                          | Real endpoint (structured but unused in simulated mode)|
| `PIPEFY_TOKEN`   | `TOKEN_PLACEHOLDER`                                                        | Real token (unused in simulated mode)                  |
| `APP_ENV`        | `development`                                                             | `production` disables the simulated mutation logs      |
| `API_PORT`       | `8090`                                                                    | Host port docker-compose publishes for the API (→ 8080)|
| `POSTGRES_PORT`  | `5433`                                                                    | Host port docker-compose publishes for Postgres (→ 5432)|

> **Ports.** The container internals are unchanged (API on `8080`, Postgres on
> `5432`); only the **host** ports are remapped to `8090`/`5433` to avoid common
> clashes (e.g. another service on `8080`, a local Postgres on `5432`). Override
> `API_PORT`/`POSTGRES_PORT` in your `.env` if needed.

## Running

### Full stack with Docker (recommended)

```bash
cp .env.example .env   # optional: customize host ports (API_PORT / POSTGRES_PORT)
make up                # starts Postgres (migration auto-applied) and the API container
```

The API is then available on `http://localhost:8090` (the `API_PORT` host port).
Stop with `make down`.

### Local development (API on host, Postgres in Docker)

```bash
cp .env.example .env            # DATABASE_URL -> localhost:5433, SERVER_PORT -> 8090
docker compose up -d postgres   # just the database, migration auto-applied
make run                        # API on the host -> http://localhost:8090
```

> The API verifies the database connection on startup and exits if it cannot
> connect, so Postgres must be reachable at `DATABASE_URL`.

### Without Docker

Start a local PostgreSQL, create the database, apply the migration and point
`DATABASE_URL` to it:

```bash
psql "$DATABASE_URL" -f internal/infrastructure/database/migrations/001_init.sql
make run
```

## API

### `POST /clientes`

Creates a client with status `Aguardando Análise` and builds the Pipefy
`createCard` mutation.

```bash
curl -i -X POST http://localhost:8090/clientes \
  -H 'Content-Type: application/json' \
  -d '{
    "cliente_nome": "João Silva",
    "cliente_email": "joao.silva@example.com",
    "tipo_solicitacao": "Atualização cadastral",
    "valor_patrimonio": 250000
  }'
```

**201 Created**

```json
{
  "id": 1,
  "email": "joao.silva@example.com",
  "status": "Aguardando Análise",
  "pipefy_card_id": "sim_card_a1b2c3d4e5f6"
}
```

Errors: `400` (missing field / invalid email), `409` (email already registered),
`500` (internal). Repeating the request above returns `409`.

### `GET /clientes`

Lists clients with optional filters and pagination. Useful for the analysis team
to pull `prioridade_alta` clients first.

Query params: `status`, `prioridade`, `limit` (default 20, max 100), `offset` (default 0).

```bash
curl -s 'http://localhost:8090/clientes?prioridade=prioridade_alta&status=Processado&limit=20&offset=0'
```

**200 OK**

```json
{
  "clientes": [
    {
      "id": 1,
      "nome": "João Silva",
      "email": "joao.silva@example.com",
      "tipo_solicitacao": "Atualização cadastral",
      "valor_patrimonio": 250000,
      "status": "Processado",
      "prioridade": "prioridade_alta",
      "pipefy_card_id": "sim_card_a1b2c3d4e5f6",
      "created_at": "2026-05-29T03:00:00Z",
      "updated_at": "2026-05-29T03:05:00Z"
    }
  ],
  "limit": 20,
  "offset": 0,
  "count": 1
}
```

### `GET /clientes/{id}`

```bash
curl -i http://localhost:8090/clientes/1
```

`200` with the client (same shape as a list item); `400` invalid id; `404` not found.

### `PUT /clientes/{id}`

Updates the editable profile fields. Status, priority and email are managed by the
create/webhook flows and are **not** editable here. The change is reflected on the
Pipefy card: `updateCard` (title) + `updateCardField` (profile fields).

```bash
curl -i -X PUT http://localhost:8090/clientes/1 \
  -H 'Content-Type: application/json' \
  -d '{
    "cliente_nome": "João S. Silva",
    "tipo_solicitacao": "Revisão cadastral",
    "valor_patrimonio": 260000
  }'
```

`200` with the updated client; `400` invalid payload/id; `404` not found.

### `DELETE /clientes/{id}`

```bash
curl -i -X DELETE http://localhost:8090/clientes/1
```

`204 No Content` on success; `400` invalid id; `404` not found. The client's Pipefy
card is removed via the `deleteCard` mutation.

### `POST /webhooks/pipefy/card-updated`

Processes a Pipefy webhook: enforces idempotency by `event_id`, computes the
priority and builds two `updateCardField` mutations (status + priority).

```bash
curl -i -X POST http://localhost:8090/webhooks/pipefy/card-updated \
  -H 'Content-Type: application/json' \
  -d '{
    "event_id": "evt_123",
    "card_id": "card_456",
    "cliente_email": "joao.silva@example.com",
    "timestamp": "2026-05-18T12:00:00Z"
  }'
```

**200 OK**

```json
{
  "message": "Evento processado com sucesso",
  "prioridade": "prioridade_alta",
  "status": "Processado"
}
```

Priority rule (in the domain): `valor_patrimonio >= 200000` → `prioridade_alta`,
otherwise `prioridade_normal`.

Errors: `400` (invalid payload), `404` (client not found), `409` (duplicate
`event_id`), `500` (internal). Replaying the same `event_id` returns `409`.

### `GET /health`

Liveness probe returning `{"status":"ok"}`.

## Pipefy simulated mode

The adapter in `internal/infrastructure/pipefy/client.go` does not perform
network calls. It logs the exact GraphQL request envelope (`query` + `variables`)
that would be sent to the real API and returns a fake `sim_card_*` id. The
mutation strings (`createCard`, `updateCardField`, `updateCard`, `deleteCard`) and
their input structs are identical to the real ones — only the transport is replaced
by a structured log. `POST /clientes` uses `createCard`; the webhook and `PUT` use
`updateCardField` (`PUT` also uses `updateCard` for the title); `DELETE` uses
`deleteCard`. Set `APP_ENV=production` to silence the payload logs.

Example log line (createCard):

```json
{"level":"INFO","msg":"pipefy mutation simulated (no network call)","operation":"createCard","payload":"{\"query\":\"mutation CreateCard($input: CreateCardInput!) {...}\",\"variables\":{\"input\":{\"pipe_id\":\"PIPE_ID_PLACEHOLDER\",\"title\":\"João Silva\",\"fields_attributes\":[{\"field_id\":\"email\",\"field_value\":\"joao.silva@example.com\"},{\"field_id\":\"valor_patrimonio\",\"field_value\":\"250000\"},{\"field_id\":\"tipo_solicitacao\",\"field_value\":\"Atualização cadastral\"}]}}}"}
```

## Tests

```bash
make test        # go test ./... -v -count=1
go test ./...    # quiet
```

The mandatory use-case tests (`internal/usecase/*_test.go`, mocked dependencies):

1. **Create client** — valid payload persists the client, calls `CreateCard`
   once and assigns the returned card id; status is `Aguardando Análise`.
2. **Priority rule** — both branches: `250000 → prioridade_alta` and
   `150000 → prioridade_normal`.
3. **Webhook idempotency** — a duplicate `event_id` returns a conflict and
   performs no side effect (no card-field update, no local status update).

Plus unit tests for the domain rule (`CalculatePriority`, inclusive boundary)
and the error middleware (sentinel → HTTP status).

### Integration tests

Guarded by the `integration` build tag (so the commands above stay Docker-free),
they spin up a real PostgreSQL with [testcontainers](https://golang.testcontainers.org/)
and exercise the pgx repositories end to end: CRUD, `NUMERIC`→`float64`,
unique-violation→`409`, no-rows→`404`, and webhook idempotency.

```bash
make test-integration   # go test -tags=integration ./... (requires Docker)
```

## Quality

```bash
make fmt   # gofmt -w .
make vet   # go vet ./...
make lint  # golangci-lint run ./...  (requires golangci-lint installed)
```

## Production on AWS (reference)

| Current component         | AWS equivalent                         | Rationale                                                        |
|---------------------------|----------------------------------------|------------------------------------------------------------------|
| Go HTTP server            | API Gateway + Lambda (Go runtime)      | Scale zero-to-N without managing instances                       |
| PostgreSQL (Docker)       | RDS PostgreSQL (Multi-AZ)              | HA, automated backups, failover                                  |
| `webhook_events` table    | DynamoDB                               | Sub-ms idempotency lookups, TTL-based cleanup at scale           |
| Webhook endpoint          | SQS + Lambda consumer                  | Absorbs spikes, at-least-once with deduplication                 |
| Env variables             | Parameter Store / Secrets Manager      | Credential rotation without redeploy                             |
