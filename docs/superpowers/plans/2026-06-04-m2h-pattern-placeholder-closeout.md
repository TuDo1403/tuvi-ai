# M2h Pattern Catalog And Placeholder Closeout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close the M2 pattern deferral by importing every currently representable legacy star combination and record the remaining placeholders with concrete owners.

**Architecture:** Keep `api/internal/core/pattern` definition-driven. Legacy rows that map to existing `canon.StarID` values and conjunction/opposition/triad relations become data entries; rows requiring transforms-as-stars, VCD, Tuần/Triệt, Tràng Sinh phase stars, or exaltation predicates remain explicit audit items.

**Tech Stack:** Go core packages, existing `project.ChartView` projection model, `rtk go test`, `rtk go vet`.

---

### Task 1: Expand Pattern Definitions

**Files:**
- Modify: `api/internal/core/pattern/pattern.go`
- Modify: `api/internal/core/pattern/pattern_test.go`

- [x] **Step 1: Write failing catalog tests**

Add tests that assert default definitions include the representable legacy catalog, preserve multiple relation modes, and clone relation slices defensively.

- [x] **Step 2: Verify red**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: FAIL because imported IDs and `Definition.Relations` are missing.

- [x] **Step 3: Add relation-list support and catalog data**

Add `Relations []RelationMode`, make detection evaluate every relation on a definition, and port all star-only legacy rows with supported relation semantics.

- [x] **Step 4: Verify green**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: PASS.

### Task 2: Close Placeholder Audit

**Files:**
- Modify: `api/internal/core/convention/convention.go`
- Modify: `docs/superpowers/plans/2026-06-03-m2c-graph-pattern.md`
- Create: `docs/superpowers/plans/2026-06-04-m2h-placeholder-audit.md`

- [x] **Step 1: Scan code and docs**

Run: `rg -n "TODO|TBD|placeholder|Placeholder|FIXME|XXX|not implemented|deferred|Deferred|reserved" docs api/internal api/cmd api/db api/scripts`

Expected: only intentional design notes, no unresolved implementation placeholders in the M2 pattern/API path.

- [x] **Step 2: Update stale comments**

Replace comments that still describe completed M1d placeholders with current M2-era wording.

- [x] **Step 3: Record remaining deferred primitives**

Create an audit file listing each remaining pattern primitive that cannot be represented yet and the subsystem that should own it.

### Task 3: Final Gate

**Files:**
- Read: repository diff

- [x] **Step 1: Run focused package tests**

Run: `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp`

Expected: PASS.

- [x] **Step 2: Run full API tests and vet**

Run: `cd api && rtk go test ./...`

Expected: PASS.

Run: `cd api && rtk go vet ./...`

Expected: PASS.

- [x] **Step 3: Run root tests and vet**

Run: `rtk go test ./...`

Expected: PASS.

Run: `rtk go vet ./...`

Expected: PASS.
