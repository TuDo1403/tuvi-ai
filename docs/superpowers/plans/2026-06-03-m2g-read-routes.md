# M2g Read Routes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** expose the M2 read API routes for projected board views, role-focused palaces, graph DTOs, deterministic cache headers, and basic Prometheus-style metrics.

**Architecture:** HTTP remains stdlib `net/http`. The API layer loads `store.ChartRecord`, recomputes `NatalChart` through the M2f cache, and delegates DTO construction to `board.BuildView`, `board.PalaceByRole`, and `board.BuildGraph`. ETags are deterministic hashes over route kind, build hash, convention, and time coordinates; metrics are dependency-free text exposition.

**Tech Stack:** Go 1.23, stdlib, testify, existing `api/internal/board`, `api/internal/core/project`, and `api/internal/store`.

---

## File Structure

- Modify `api/internal/apihttp/server.go`: route dispatch, response DTOs, time/role parsing, ETag/cache headers, metrics.
- Modify `api/internal/apihttp/server_test.go`: read-route tests and metrics tests.
- Create `docs/superpowers/plans/2026-06-03-m2g-read-routes.md`: this plan and checkpoint.

## Task 1: Projected View Route

- [ ] **Step 1: Write failing test**

Add a test that creates a chart, then calls:

```go
GET /v1/charts/{id}/view?year=2026&month=4
```

Assert `200`, stable `ETag`, `Cache-Control`, matching chart id, projected board cycles contain `"Lưu niên"` and `"Nguyệt hạn"`, and repeating the same request returns the same ETag.

- [ ] **Step 2: Verify red**

Run:

```bash
cd api && rtk go test ./internal/apihttp
```

Expected: FAIL because `/view` is not routed.

- [ ] **Step 3: Implement view route**

Parse year/month into `project.TimeCoord`, recompute natal from the stored record, call `project.Project`, render `board.BuildChartView`, set deterministic headers, and return `{id, board}`.

## Task 2: Palace Role Route

- [ ] **Step 1: Write failing test**

Call:

```go
GET /v1/charts/{id}/palace/self?year=2026
```

Assert the payload contains the Mệnh palace cell, has Vietnamese labels, and has cache headers. Also assert an unknown role returns `400`.

- [ ] **Step 2: Implement role parser and route**

Accept role aliases: `self`, `menh`, `spouse`, `phu-the`, `wealth`, `tai-bach`, plus numeric role ids. Build natal or projected board, then call `board.PalaceByRole`.

## Task 3: Graph Route

- [ ] **Step 1: Write failing test**

Call:

```go
GET /v1/charts/{id}/graph?year=2026&month=4
```

Assert the payload has localized graph nodes/edges and deterministic cache headers.

- [ ] **Step 2: Implement graph route**

Project the chart with the parsed time coordinate, call `board.BuildGraph`, set headers, and return `{id, graph}`.

## Task 4: Metrics Route

- [ ] **Step 1: Write failing test**

Call `/metrics` after creating and reading a chart. Assert `200`, text/plain content, and counters for chart create/read paths.

- [ ] **Step 2: Implement minimal metrics**

Track counters in the server for chart create, read, view, palace, graph, and cache hits/misses. Expose a text format at `/metrics`.

## Task 5: Gate

- [ ] Run:

```bash
cd api && rtk go test ./internal/apihttp ./internal/board ./internal/store
cd api && rtk go test ./...
cd api && rtk go vet ./...
```

- [ ] Update this plan with an implementation checkpoint.

## Implementation Checkpoint

- Added read routes:
  - `GET /v1/charts/{id}/view?year=&month=&day=&hour=`;
  - `GET /v1/charts/{id}/palace/{role}?year=&month=`;
  - `GET /v1/charts/{id}/graph?year=&month=&day=&hour=`.
- Added response DTOs in `apihttp`:
  - `PalaceResponse`;
  - `GraphResponse`.
- Added route parsing:
  - projection `year` is required for `view` and `graph`;
  - projection `year` is optional for `palace`;
  - role parser supports numeric ids plus ASCII aliases such as `self`, `menh`, `spouse`, `phu-the`, `wealth`, and `tai-bach`.
- Added deterministic cache headers:
  - `ETag` is a sha256 hash over route kind, build hash, convention, time coordinate, and role where relevant;
  - `Cache-Control: public, max-age=300`;
  - `If-None-Match` returns `304`.
- Added dependency-free text metrics at `/metrics`, including chart create/read/view/palace/graph counters and natal cache hit/miss counters.
- Updated `cmd/server` to forward `/metrics` to the API handler.
- Verification:
  - `cd api && rtk go test ./internal/apihttp` → 9 tests passed.
  - `cd api && rtk go test ./internal/apihttp ./internal/board ./internal/store` → 23 tests passed.

## Self-Review

- **Spec coverage:** M2g read endpoints, deterministic cache headers, and basic metrics are exposed.
- **Deferred:** DELETE route and production-grade Prometheus histograms can land after the M2 gate if needed.
- **Placeholder scan:** no placeholder patterns remain.
