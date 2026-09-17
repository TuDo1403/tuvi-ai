# M2h-2 Active Source Pattern Catalog Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Import every source pattern row from `internal/tool/chart/combinations.go` into the new pattern catalog and make each row actively detectable in the deterministic core.

**Architecture:** Replace the current star-only default catalog with typed pattern requirements evaluated over `project.ChartView`: star placements, transform bits, marker spans, empty major-star palaces, life-stage seats, brightness/status, and focus-branch include/exclude constraints. Keep the existing public `Definition` fields backward-compatible while adding requirement families for full source coverage.

**Tech Stack:** Go, `api/internal/core/pattern`, `project.ChartView`, `resolve.ResolvedPlacement`, `chart.MarkerSpan`, `canon.TransformBits`, `rtk go test`, `rtk go vet`.

---

### Task 1: Full Catalog Tests

**Files:**
- Modify: `api/internal/core/pattern/pattern_test.go`

- [x] **Step 1: Write the failing source-catalog test**

Add a test that asserts every source row or source-row clone has a default definition, including transform, marker, VCD, life-stage, and corrected `Phá Không Kiếp` definitions.

- [x] **Step 2: Run the red test**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: FAIL because typed requirement fields and the remaining source definitions do not exist yet.

### Task 2: Typed Requirement Evaluator

**Files:**
- Modify: `api/internal/core/pattern/pattern.go`
- Modify: `api/internal/core/pattern/pattern_test.go`

- [x] **Step 1: Write focused failing evaluator tests**

Add synthetic `ChartView` tests for transform requirements, marker requirements, VCD/empty-major requirements, life-stage requirements, and brightness/element requirements.

- [x] **Step 2: Run the red tests**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: FAIL because requirement kinds and evaluators are not implemented.

- [x] **Step 3: Implement typed requirements**

Add `RequirementKind`, `Requirement`, focus/relative branch targeting, and matching helpers over `ChartView`.

- [x] **Step 4: Run the green tests**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: PASS.

### Task 3: Active Source Catalog

**Files:**
- Modify: `api/internal/core/pattern/pattern.go`
- Modify: `docs/superpowers/plans/2026-06-04-m2h-placeholder-audit.md`
- Modify: `docs/superpowers/plans/2026-06-03-m2c-graph-pattern.md`

- [x] **Step 1: Replace partial catalog wording**

Update M2h audit/checkpoint wording from partial import to active source catalog import.

- [x] **Step 2: Populate all source definitions**

Add every source row as an active typed definition. Clone rows when the source row has slightly different detector shape or duplicate display name. Correct `Phá Không Kiếp` to `Phá Quân + Địa Không + Địa Kiếp`.

- [x] **Step 3: Run catalog tests**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: PASS.

### Task 4: Graph/API Regression Gate

**Files:**
- Read: affected package outputs

- [x] **Step 1: Run focused packages**

Run: `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp`

Expected: PASS.

- [x] **Step 2: Run full API and root verification**

Run: `cd api && rtk go test ./...`

Expected: PASS.

Run: `cd api && rtk go vet ./...`

Expected: PASS.

Run: `rtk go test ./...`

Expected: PASS.

Run: `rtk go vet ./...`

Expected: PASS.
