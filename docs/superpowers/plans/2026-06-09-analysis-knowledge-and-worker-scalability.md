# Analysis Knowledge and Worker Scalability Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make pattern research generic enough to recover both supportive and breaking doctrine, and make analysis runs resilient to browser disconnects and backend worker restarts.

**Architecture:** Pattern definitions expose a structured research contract that expands semantic queries beyond pattern names. Analysis runs keep the browser SSE stream separate from execution, with queued/expired runs claimed by durable workers instead of relying only on route-owned goroutines.

**Tech Stack:** Go API, Postgres-backed repositories, OpenCode analysis adapter, existing `analysisworker` heartbeat/leader package, Go tests.

---

### Task 1: Generic Pattern Research Contracts

**Files:**
- Modify: `api/internal/core/pattern/types.go`
- Modify: `api/internal/core/pattern/catalog.go`
- Modify: `api/internal/core/pattern/keys.go`
- Modify: `api/internal/mcpserver/dto/reading.go`
- Modify: `api/internal/mcpserver/tools/pattern.go`
- Test: `api/internal/core/pattern/detect_test.go`
- Test: `api/internal/mcpserver/context_tools_test.go`

- [ ] Write failing tests requiring subtle patterns to expose `knowledge_profile` with positive, breaker, reverse, and required-answer terms.
- [ ] Run `rtk go test ./internal/core/pattern ./internal/mcpserver -count=1` from `api/` and confirm the new assertions fail.
- [ ] Add minimal `KnowledgeProfile` metadata and generic query expansion.
- [ ] Expose the profile through MCP pattern DTOs.
- [ ] Run focused tests and commit.

### Task 2: Prompt Consumption of Research Contracts

**Files:**
- Modify: `api/internal/analysis/prompt.go`
- Modify: `api/internal/apihttp/routes/analysis_prompt.go`
- Test: `api/internal/apihttp/analysis_prompt_test.go`

- [ ] Write failing prompt tests requiring `good_side`, `breaker_side`, `chart_fit_verdict`, and `confidence` reconciliation for every risky/subtle pattern.
- [ ] Run `rtk go test ./internal/apihttp -count=1` from `api/` and confirm the new assertions fail.
- [ ] Update prompt contracts to consume pattern knowledge profiles generically.
- [ ] Run focused tests and commit.

### Task 3: Durable Run Claim and Restart Semantics

**Files:**
- Modify: `api/internal/store/analysis_runs.go`
- Modify: `api/internal/store/analysis_run_memory.go`
- Modify: `api/internal/store/analysis_run_postgres.go`
- Modify: `api/internal/apihttp/routes/analysis_runs.go`
- Test: `api/internal/store/analysis_run_scaling_test.go`
- Test: `api/internal/apihttp/analysis_runs_test.go`

- [ ] Write failing repository tests proving expired `running` leases can be claimed or requeued.
- [ ] Write failing API tests proving a stale active run does not block a new execution forever.
- [ ] Run focused tests and confirm failures.
- [ ] Add lease-expiry-aware claim/requeue logic and use it from run creation.
- [ ] Run focused tests and commit.

### Task 4: Verification

**Files:**
- No new files expected.

- [ ] Run `rtk go test ./... -count=1` from `api/`.
- [ ] Run `git status --short` and confirm only intended files changed plus ignored user-local files.
- [ ] Commit final cleanup if needed.
