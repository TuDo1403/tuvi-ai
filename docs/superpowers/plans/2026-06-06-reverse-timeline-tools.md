# Reverse Timeline Tools Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement `timeline.search` as a deterministic reverse timing search over major-cycle and yearly periods.

**Architecture:** Add a pure `api/internal/core/timeline` package for range resolution, fact extraction, indexing, and query evaluation. Add a thin `api/internal/mcpserver` adapter that parses MCP arguments and returns localized DTO output while preserving strict schema compatibility.

**Tech Stack:** Go 1.23, `testify/require`, existing `ansao`, `project`, `board`, `canon`, `lexicon`, and `mcpserver` packages.

**Implementation Status:** Executed in this workspace on 2026-06-06. Focused and broad API verification passed after implementation.

---

## File Structure

- Create `api/internal/core/timeline/types.go`: public query, range, fact, match, and result types.
- Create `api/internal/core/timeline/range.go`: time range normalization and validation.
- Create `api/internal/core/timeline/relations.go`: selector relation expansion and branch matching.
- Create `api/internal/core/timeline/index.go`: period projection and fact extraction.
- Create `api/internal/core/timeline/search.go`: query evaluation, scoring, sorting, and facets.
- Create `api/internal/core/timeline/timeline_test.go`: focused core red/green tests.
- Modify `api/internal/mcpserver/server.go`: add schema, args parsing, `timeline.search` tool registration, dispatcher, DTO conversion, and helper parsers.
- Modify `api/internal/mcpserver/server_test.go`: add strict schema and end-to-end MCP tool tests.
- Modify `api/internal/mcpserver/m4_test.go`: include `timeline.search` in read-only tool list.

---

### Task 1: Spec Commit Surface

**Files:**
- Create: `docs/superpowers/specs/2026-06-06-reverse-timeline-tools.md`
- Create: `docs/superpowers/plans/2026-06-06-reverse-timeline-tools.md`

- [x] **Step 1: Convert the raw note into an M1 spec**

Capture M1 scope, query DSL, selector relations, output contract, correctness requirements, performance requirements, and later phases.

- [x] **Step 2: Save this implementation plan**

Use the same docs/superpowers plan format as the rest of the repo.

### Task 2: Core Timeline Tests

**Files:**
- Create: `api/internal/core/timeline/timeline_test.go`

- [ ] **Step 1: Write failing tests**

Cover:

- `Search` resolves age ranges into inclusive year bounds.
- `Search` returns annual transform evidence for a `must` transform criterion.
- `must_not` excludes periods.
- `minimum_should_match` admits only periods with enough matching `should` criteria.
- `grain=major_cycle` returns one match per active major cycle.
- Unsupported grain and invalid ranges return explicit errors.

- [ ] **Step 2: Run red tests**

Run: `rtk go test ./internal/core/timeline -count=1`

Expected: FAIL because package or symbols are missing.

### Task 3: Core Timeline Implementation

**Files:**
- Create: `api/internal/core/timeline/types.go`
- Create: `api/internal/core/timeline/range.go`
- Create: `api/internal/core/timeline/relations.go`
- Create: `api/internal/core/timeline/index.go`
- Create: `api/internal/core/timeline/search.go`

- [ ] **Step 1: Implement types**

Define `Grain`, `Range`, `Topic`, `Query`, `Criterion`, `Selector`, `Fact`, `PeriodKey`, `IndexedPeriod`, `SearchRequest`, `SearchResult`, `Match`, `CriterionResult`, `Evidence`, and `Facet` types.

- [ ] **Step 2: Implement range normalization**

Support `age`, `year`, `relative`, `lifetime`, and default `15..80` age range.

- [ ] **Step 3: Implement selector matching**

Expand `viewing_set`, `triad`, `flanking`, `same_branch`, `same_role`, and `any` into deterministic branch checks against a topic branch.

- [ ] **Step 4: Implement fact extraction**

Extract:

- Major-cycle cycle facts
- Annual-cycle cycle facts for year grain
- Annual placement facts from `project.Project(...).Effective`
- Major-cycle and annual transform facts from `view.Effective` transform bits

- [ ] **Step 5: Implement query evaluation**

Apply `must`, `should`, `must_not`, `minimum_should_match`, weighted score, criterion status, evidence IDs, polarity, confidence, deterministic sorting, and major-cycle facets.

- [ ] **Step 6: Run green core tests**

Run: `rtk go test ./internal/core/timeline -count=1`

Expected: PASS.

### Task 4: MCP Timeline Tests

**Files:**
- Modify: `api/internal/mcpserver/server_test.go`
- Modify: `api/internal/mcpserver/m4_test.go`

- [ ] **Step 1: Write failing MCP tests**

Cover:

- `timeline.search` appears in read-only tool lists.
- Tool schema is a top-level object and follows existing strict schema constraints.
- `timeline.search` with birth args, age range, year grain, career topic, and annual transform criterion returns ranked matches with evidence.
- Invalid grain returns an MCP error result instead of panicking.

- [ ] **Step 2: Run red MCP tests**

Run: `rtk go test ./internal/mcpserver -count=1`

Expected: FAIL because tool is not registered.

### Task 5: MCP Implementation

**Files:**
- Modify: `api/internal/mcpserver/server.go`

- [ ] **Step 1: Add timeline args**

Extend `chartArgs` with `Range`, `Grain`, `Return`, and `TimelineQuery` JSON fields using map/struct types that avoid top-level schema composition.

- [ ] **Step 2: Register `timeline.search`**

Add a schema that accepts `chart_id` or birth args plus `range`, `grain`, `topic`, `query`, and `return`.

- [ ] **Step 3: Dispatch `timeline.search`**

Add `case "timeline.search"` in `CallTool`.

- [ ] **Step 4: Convert MCP args to core request**

Parse roles, star IDs, source layers, transform IDs, relations, and return limit.

- [ ] **Step 5: Return DTO output**

Include `id`, `search_id`, `grain`, normalized range, localized topic, matches, criteria, evidence, and major-cycle facets.

- [ ] **Step 6: Run green MCP tests**

Run: `rtk go test ./internal/mcpserver -count=1`

Expected: PASS.

### Task 6: Verification

**Files:**
- All changed Go files

- [ ] **Step 1: Format Go**

Run: `gofmt -w api/internal/core/timeline/*.go api/internal/mcpserver/server.go api/internal/mcpserver/server_test.go api/internal/mcpserver/m4_test.go`

- [ ] **Step 2: Run focused verification**

Run: `rtk go test ./internal/core/timeline ./internal/mcpserver -count=1`

Expected: PASS.

- [ ] **Step 3: Run broader API verification**

Run: `rtk go test ./...`

Expected: PASS.
