# M2f-2 Postgres Store Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** add Postgres persistence scaffolding and a pgx-backed chart repository that satisfies the M2f store contract.

**Architecture:** keep `store.ChartRepository` as the API-facing boundary. Add migration SQL and sqlc query/config files under `api/db`, then add `store.PostgresChartRepository` using pgxpool so the server can switch from memory to Postgres via `DATABASE_URL`. Tests remain deterministic without a live database by validating SQL scaffolding and compile-testing pgx code; live restart-proof Postgres smoke is deferred until a local DB harness exists.

**Tech Stack:** Go 1.23, pgx v5, stdlib, testify, existing `api/internal/store` contract.

---

## File Structure

- Create `api/db/migrations/0001_charts.up.sql`: `charts` table with `subject jsonb`, `convention jsonb`, `build_hash bytea`, and unique `(user_id, build_hash)`.
- Create `api/db/migrations/0001_charts.down.sql`: drop `charts`.
- Create `api/db/queries/charts.sql`: named sqlc-compatible queries.
- Create `api/sqlc.yaml`: sqlc v2 config targeting pgx/v5.
- Create `api/internal/store/postgres.go`: pgxpool-backed repository implementation.
- Create `api/internal/store/postgres_test.go`: SQL scaffolding tests.
- Modify `api/cmd/server/main.go`: use Postgres repository when `DATABASE_URL` is present.

## Task 1: Migration + sqlc Scaffolding

- [ ] **Step 1: Write failing tests**

Add tests that assert:

```go
readDBFile(t, "db/migrations/0001_charts.up.sql")
require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS charts")
require.Contains(t, sql, "UNIQUE (user_id, build_hash)")
require.Contains(t, sql, "subject JSONB NOT NULL")
require.Contains(t, sql, "build_hash BYTEA NOT NULL")
readDBFile(t, "db/queries/charts.sql")
require.Contains(t, queries, "-- name: UpsertChart :one")
require.Contains(t, queries, "-- name: GetChart :one")
```

Run:

```bash
cd api && rtk go test ./internal/store
```

Expected: FAIL because DB files are missing.

- [ ] **Step 2: Add SQL files and sqlc config**

Add migration up/down files, query file, and `sqlc.yaml`.

- [ ] **Step 3: Verify green**

Run:

```bash
cd api && rtk go test ./internal/store
```

Expected: PASS.

## Task 2: pgx Repository

- [ ] **Step 1: Write failing compile tests**

Add a test that checks:

```go
var _ ChartRepository = (*PostgresChartRepository)(nil)
```

Run:

```bash
cd api && rtk go test ./internal/store
```

Expected: FAIL because `PostgresChartRepository` does not exist.

- [ ] **Step 2: Add pgx dependency**

Run:

```bash
cd api && go get github.com/jackc/pgx/v5@latest
```

- [ ] **Step 3: Implement repository**

Implement `NewPostgresChartRepository(pool *pgxpool.Pool) *PostgresChartRepository` and the four `ChartRepository` methods using the same semantics as `MemoryChartRepository`.

- [ ] **Step 4: Verify green**

Run:

```bash
cd api && rtk go test ./internal/store
```

Expected: PASS.

## Task 3: Server DATABASE_URL Wiring

- [ ] **Step 1: Write/adjust compile coverage**

Keep `api/cmd/server` under the full package test/build gate so missing imports fail.

- [ ] **Step 2: Wire main**

If `DATABASE_URL` is set, create a pgxpool, use `store.NewPostgresChartRepository(pool)`, and pass it through `apihttp.NewServerWithStore`. If unset, keep the memory repository.

- [ ] **Step 3: Verify green**

Run:

```bash
cd api && rtk go test ./...
cd api && rtk go vet ./...
```

Expected: PASS.

## Task 4: Gate

- [ ] Run:

```bash
cd api && rtk go test ./internal/store ./internal/apihttp
cd api && rtk go test ./...
cd api && rtk go vet ./...
```

- [ ] Update this plan with an implementation checkpoint and a note that live migration/sqlc generation smoke is blocked until `sqlc`, `migrate`, and a local Postgres harness are installed.

## Implementation Checkpoint

- Added Postgres scaffolding:
  - `api/db/migrations/0001_charts.up.sql`;
  - `api/db/migrations/0001_charts.down.sql`;
  - `api/db/queries/charts.sql`;
  - `api/sqlc.yaml`, targeting pgx/v5 and the up migration only.
- Added `store.PostgresChartRepository`:
  - satisfies `ChartRepository`;
  - uses pgxpool;
  - stores only `chart.Subject`, convention id JSON, `build_hash`, user/label metadata, and timestamps;
  - returns public chart IDs as hex `build_hash`, matching the memory repository/API contract.
- Wired `api/cmd/server`:
  - default remains memory store;
  - `DATABASE_URL` creates a pgx pool, pings it, and uses the Postgres repository.
- Dependency decision:
  - pinned `github.com/jackc/pgx/v5` to `v5.7.6` because it supports the repo's Go 1.23 baseline;
  - avoided pgx v5.8+ because those releases raise the Go directive beyond this module's current baseline.
- Verification:
  - `cd api && rtk go test ./internal/store` → 7 tests passed.
  - `cd api && rtk go test ./internal/store ./internal/apihttp` → 12 tests passed.
  - `cd api && rtk go test ./...` → 140 tests passed.
  - `cd api && rtk go vet ./...` → no issues found.
  - repo root `rtk go test ./...` → 77 tests passed.
  - repo root `rtk go vet ./...` → no issues found.
- Blocked live smoke:
  - `sqlc` CLI is not installed;
  - `migrate` CLI is not installed;
  - no local Postgres harness exists in this repo yet.
  - The next persistence slice should add a reproducible DB harness and run `migrate up`, `sqlc generate`, and a restart-proof Postgres repository integration test.

## Self-Review

- **Spec coverage:** Postgres schema and pgx repository exist behind the existing store contract; server can use `DATABASE_URL`.
- **Deferred:** generated sqlc package and live migration smoke are deferred only because the local CLIs/DB harness are absent.
- **Placeholder scan:** no placeholder patterns remain.
