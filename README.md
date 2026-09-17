# TuVi AI API Platform

This repository now runs on the API/MCP-first stack under `api/`.

Legacy root-level CLI and server entrypoints have been removed.

## Current Architecture

- `api/` — Go backend with
  - `cmd/server` for the HTTP API
  - `cmd/mcp` for MCP protocol server
  - `internal/...` domain logic used by both services
  - `pkg/...` reusable config, logging, and retry helpers
  - `db/migrations` for PostgreSQL schema history
- `web/` — Next.js front-end that calls the API
- `opencode.jsonc` — MCP invocation for local CLI tooling
- Root-level files (`docker-compose.yml`, `.env`, `.env.example`) for local deployment

## Quick Start

1. Install dependencies (Go 1.23+, Docker).
2. Copy environment defaults (optional):

```bash
cp .env.example .env
```

3. Start the full stack with Docker:

```bash
docker compose up -d
```

That starts:

- PostgreSQL (`postgres`)
- API + MCP image (`api`)
- Front-end (`web`)

You can then use:

- API health check: `GET http://localhost:8081/healthz`
- Front-end: `http://localhost:3939`

## API-First Layout

### Server entrypoint

`api/cmd/server/main.go` boots:

- API service on `TUVI_HTTP_ADDR` or `PORT` (default `:8081`)
- `/healthz` and `/metrics` endpoints
- v1 API under `/v1/...`
- optional opencode bootstrap (controlled by `TUVI_OPENCODE_AUTOSTART`)

### MCP entrypoint

`api/cmd/mcp/main.go` boots an MCP server for tool-style analysis.

`opencode.jsonc` runs MCP via:

```text
docker compose exec -T api /app/tuvi-mcp
```

## API Surface

API paths are all mounted on the API server and protected by `TUVI_INTERNAL_API_TOKEN` when set.

- `GET /healthz`
- `GET /metrics`
- `GET /v1/charts?limit=&cursor=` (keyset-paginated; response may include `next_cursor`)
- `POST /v1/charts`
- `GET /v1/charts/{id}`
- `GET /v1/charts/{id}/view?year=&month=&day=&hour=`
- `GET /v1/charts/{id}/graph?year=&month=&day=&hour=`
- `GET /v1/charts/{id}/palace/{role}`
- `GET /v1/charts/{id}/analysis?scope=&entity=&time`
- `GET /v1/charts/{id}/analyze?scope=&entity=&question=&topic=&time`
- `POST /v1/charts/{id}/analysis-runs`
- `GET /v1/charts/{id}/analysis-runs`
- `GET /v1/analysis-runs/{run_id}`
- `GET /v1/analysis-runs/{run_id}/stream`
- `GET /v1/charts/{id}/analysis-conversations`
- `POST /v1/charts/{id}/analysis-conversations`
- `GET /v1/analysis-conversations/{conversation_id}`
- `GET /v1/analysis-conversations/{conversation_id}/messages`
- `POST /v1/analysis-conversations/{conversation_id}/messages`
- `PATCH /v1/analysis-conversations/{conversation_id}/messages/{message_id}`

## Example Requests

Create chart:

```bash
curl -X POST http://localhost:8081/v1/charts \
  -H 'Content-Type: application/json' \
  -d '{"calendar":"lunar","day":6,"month":12,"year":1990,"hour":10,"minute":0,"male":true}'
```

Fetch chart analysis:

```bash
curl http://localhost:8081/v1/charts/{chart_id}/analysis
```

Run an SSE analysis:

```bash
curl -N "http://localhost:8081/v1/charts/{chart_id}/analyze?entity=palace:self&question=Lu%C3%A2n%20gi%E1%BA%A3i%20m%E1%BB%81nh%20t%E1%BB%95ng%20qu%C3%A1t"
```

Create and inspect a conversation:

```bash
curl -X POST http://localhost:8081/v1/charts/{chart_id}/analysis-conversations \
  -H 'Content-Type: application/json' \
  -d '{"title":"Luận lá số bản mệnh","entity_addr":"palace:self","target":"palace","status":"active"}'

curl http://localhost:8081/v1/analysis-conversations/{conversation_id}/messages
```

## Runtime Commands

### API module commands (`api/`)

```bash
cd api
make run                # run API with in-memory stores
make run-persistent      # run API with DATABASE_URL + migrations
make test               # run API tests
make lint               # run go vet
go test ./...           # run API tests
go run ./cmd/server --help
go run ./cmd/mcp       # run MCP service directly
```

### Containers (`root`)

```bash
docker compose up -d
docker compose logs -f api
docker compose logs -f web
docker compose down
```

### Frontend

```bash
cd web
npm install
npm run dev
```

## Configuration

Most runtime settings live in environment variables.

Use `.env.example` as a starting point:

Core values:

- `OPENAI_API_KEY`
- `PORT` (default `8081`)
- `TUVI_HTTP_ADDR` (optional full listen address)
- `TUVI_INTERNAL_API_TOKEN` (shared secret between web and API)
- `TUVI_KNOWLEDGE_ROOT` (optional path override for MCP `knowledge.search` data)
- `TUVI_LOG_LEVEL` (`debug`, `info`, `warn`, `error`)
- `TUVI_LOG_FORMAT` (`console`, `terminal`, `json`)
- `TUVI_MCP_ANALYSIS_WRITES`
- `TUVI_TRACE_LOGS`
- `TUVI_TRACE_LOG_DELTAS`
- `TUVI_AUTO_MIGRATE`
- `TUVI_MIGRATIONS_DIR`
- `DATABASE_URL`

OpenCode / model options are also supported (`OPENCODE_BASE_URL`, `OPENCODE_MODEL`, `OPENCODE_PROVIDER_ID`, `OPENCODE_MODEL_ID`).

## Notes

- `TUVI_INTERNAL_API_TOKEN` is enforced for `/v1/*` routes while health/metrics remain open.
- API image ships with both binaries:
  - `/app/tuvi-api`
  - `/app/tuvi-mcp`
- `data/` is an active MCP knowledge source; `mcpserver` reads `data/preprocessed` for `knowledge.search` when available.
- `prompts/` and `tools/` were identified as inactive legacy assets and are removed from the active stack.
- `docs/legacy-cleanup-checklist.md` tracks remaining cleanup verification.
- Root `Makefile` and legacy `cmd/server`, `cmd/cli`, `internal/*`, `server/*`, and `deployments/*` paths are no longer part of the shipped stack.

## Project Status

### Validation done during cleanup

- `go test ./...` in `api/`
- Legacy root entrypoints and deployment artifacts removed
- Public docs updated to match active API routes
