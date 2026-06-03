# M2h-3 Source Pattern Differential Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a repeatable differential harness that checks source pattern intent against both the old `FindCombinations` behavior and the new typed `pattern.Detect` behavior.

**Architecture:** Because the repo has separate root and `api/` Go modules with the same module path, the harness is two-sided rather than a single in-process test. Shared JSON source cases live under `api/test/fixtures/pattern`; root-module tests feed old star arrays into `internal/tool/chart.FindCombinations`, while API-module tests build typed `project.ChartView` inputs and assert the new stable pattern IDs.

**Tech Stack:** Go tests, JSON fixtures, `internal/tool/chart.FindCombinations`, `api/internal/core/pattern`, `project.ChartView`, `rtk go test`, `rtk go vet`.

---

### Task 1: Shared Differential Cases

**Files:**
- Create: `api/test/fixtures/pattern/source_cases.json`

- [x] **Step 1: Write source cases**

Create compact cases covering star-only, transform, marker, VCD/exalted, life-stage, and accepted correction semantics.

- [x] **Step 2: Run red tests**

Run: `rtk go test ./internal/tool/chart`

Expected: no new tests exist yet, so this is the baseline before adding the root harness.

### Task 2: Root Source Harness

**Files:**
- Create: `internal/tool/chart/source_diff_test.go`

- [x] **Step 1: Write failing root harness**

Read `api/test/fixtures/pattern/source_cases.json`, feed cases that are old-source-checkable into `FindCombinations`, and assert expected source display names.

- [x] **Step 2: Run red/green root harness**

Run: `rtk go test ./internal/tool/chart`

Expected: PASS once the fixture loader and token map are complete.

### Task 3: API Typed Harness

**Files:**
- Create: `api/internal/core/pattern/source_diff_test.go`

- [x] **Step 1: Write failing API harness**

Read the same fixture file, build synthetic `ChartView` facts, run `Detect`, and assert expected stable pattern IDs.

- [x] **Step 2: Run red**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: FAIL until fixture mapping/building is implemented.

- [x] **Step 3: Implement fixture-to-ChartView mapping**

Map star tokens to `canon.StarID`, transforms to `TransformBits`, markers to `MarkerSpan`, life stages to `Seat.LifeStage`, and brightness/self-element facts.

- [x] **Step 4: Run green**

Run: `cd api && rtk go test ./internal/core/pattern`

Expected: PASS.

### Task 4: Tuning Report

**Files:**
- Create: `docs/superpowers/plans/2026-06-04-m2h-3-source-pattern-differential-report.md`

- [x] **Step 1: Record diff classes**

Document module-boundary constraints, covered detector families, accepted correction for `Phá Không Kiếp`, and next tuning work.

### Task 5: Verification Gate

**Files:**
- Read: command output

- [x] **Step 1: Run focused verification**

Run: `rtk go test ./internal/tool/chart`

Expected: PASS.

Run: `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp`

Expected: PASS.

- [x] **Step 2: Run full verification**

Run: `cd api && rtk go test ./...`

Expected: PASS.

Run: `cd api && rtk go vet ./...`

Expected: PASS.

Run: `rtk go test ./...`

Expected: PASS.

Run: `rtk go vet ./...`

Expected: PASS.
