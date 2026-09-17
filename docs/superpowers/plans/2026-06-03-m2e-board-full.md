# M2e Board Full Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** make `board` the complete read DTO projection for natal and projected chart views, including active cycles, role lookup, and localized graph output.

**Architecture:** `board` stays a pure edge package over immutable core facts. `Build` remains the natal board entry, `BuildView` projects a `NatalChart` through `project.Project`, and graph DTOs wrap `graph.ToGraph` with Vietnamese labels from `lexicon`. HTTP and persistence wiring remain in M2f/M2g because the current server only stores rendered boards, not replayable chart inputs.

**Tech Stack:** Go 1.23, stdlib, testify, existing `api/internal/core/*` packages.

---

## File Structure

- Modify `api/internal/board/board.go`: add view build entrypoints, cycle DTOs, role lookup, and projected transform labels.
- Create `api/internal/board/graph.go`: convert pure graph nodes/edges into route-ready localized DTOs.
- Modify `api/internal/board/board_test.go`: add tests for projected boards, cycle DTOs, transform prefixes, and role lookup.
- Create `api/internal/board/graph_test.go`: add graph DTO localization tests.

## Task 1: Projected Board DTO

**Files:**
- Modify: `api/internal/board/board.go`
- Modify: `api/internal/board/board_test.go`

- [ ] **Step 1: Write the failing tests**

Add tests that call `BuildView(nc, project.TimeCoord{Year: 2026, Month: 4}, conv)` and assert:

```go
dto, err := BuildView(nc, project.TimeCoord{Year: 2026, Month: 4}, conv)
require.NoError(t, err)
require.NotEmpty(t, dto.Cells[view.Cycles.Annual.Palace].Cycles)
require.Contains(t, cycleLabels(dto.Cells[view.Cycles.Annual.Palace].Cycles), "Lưu niên")
require.Contains(t, cycleLabels(dto.Cells[view.Cycles.Monthly.Palace].Cycles), "Nguyệt hạn")
require.True(t, containsStarPrefix(dto, "L."))
```

Run:

```bash
cd api && rtk go test ./internal/board
```

Expected: FAIL because `BuildView`, `CellDTO.Cycles`, and `CycleDTO` do not exist.

- [ ] **Step 2: Implement minimal projected board support**

Add `CycleDTO`, add `Cycles []CycleDTO` to `CellDTO`, add `BuildView`, and route both `Build` and `BuildView` through one internal builder that accepts resolved placements, markers, and active cycles.

- [ ] **Step 3: Verify green**

Run:

```bash
cd api && rtk go test ./internal/board
```

Expected: PASS.

## Task 2: Projected Transform Labels

**Files:**
- Modify: `api/internal/board/board.go`
- Modify: `api/internal/board/board_test.go`

- [ ] **Step 1: Write the failing test**

Use the same projected view, find a star with an annual transform bit, and assert the board star contains the prefixed label:

```go
label := lexicon.Vietnamese.SourcePrefix(canon.LayerAnnual) + " " + lexicon.Vietnamese.Transform(transform)
require.Contains(t, star.Transforms, label)
```

Run:

```bash
cd api && rtk go test ./internal/board
```

Expected: FAIL because `starDTO` currently checks only natal transform bits.

- [ ] **Step 2: Implement layer-aware transform labels**

Iterate canonical layers and transforms in stable order. Keep natal labels unchanged (`"Hóa Lộc"`), and prefix non-natal labels (`"L. Hóa Lộc"`, `"Đ. Hóa Quyền"`).

- [ ] **Step 3: Verify green**

Run:

```bash
cd api && rtk go test ./internal/board
```

Expected: PASS.

## Task 3: Role Lookup DTO Helper

**Files:**
- Modify: `api/internal/board/board.go`
- Modify: `api/internal/board/board_test.go`

- [ ] **Step 1: Write the failing test**

Add a test for `PalaceByRole(dto, canon.RoleSelf)` returning the Mệnh cell and an unsupported role returning `false`.

- [ ] **Step 2: Implement helper**

Implement:

```go
func PalaceByRole(dto DTO, role canon.PalaceRole) (CellDTO, bool)
```

Scan the fixed cell array and match `RoleID`.

- [ ] **Step 3: Verify green**

Run:

```bash
cd api && rtk go test ./internal/board
```

Expected: PASS.

## Task 4: Localized Graph DTO

**Files:**
- Create: `api/internal/board/graph.go`
- Create: `api/internal/board/graph_test.go`

- [ ] **Step 1: Write the failing test**

Build a projected view and assert `BuildGraph(view, conv)` returns non-empty nodes/edges, palace nodes have Vietnamese branch labels, role nodes have Vietnamese role labels, and graph edges have Vietnamese relation labels.

- [ ] **Step 2: Implement graph DTO conversion**

Add:

```go
type GraphDTO struct { Nodes []GraphNodeDTO `json:"nodes"`; Edges []GraphEdgeDTO `json:"edges"` }
type GraphNodeDTO struct { ID string; Kind string; Label string; Branch string; Role string; Star string; Layer string; Transform string; Pattern string }
type GraphEdgeDTO struct { From string; To string; Kind string; Label string }
func BuildGraph(view project.ChartView, conv convention.Convention) GraphDTO
```

Use `graph.ToGraph(view)` and `lexicon.Vietnamese` for labels.

- [ ] **Step 3: Verify green**

Run:

```bash
cd api && rtk go test ./internal/board
```

Expected: PASS.

## Task 5: M2e Gate

- [ ] Run:

```bash
cd api && rtk go test ./internal/board ./internal/core/project ./internal/core/graph ./internal/core/pattern
cd api && rtk go test ./...
cd api && rtk go vet ./...
```

- [ ] Update this plan with an implementation checkpoint listing shipped DTOs and deferred HTTP/store wiring.

## Implementation Checkpoint

- Added projected board entrypoints:
  - `board.BuildView(nc, time, conv)` projects through `project.Project`;
  - `board.BuildChartView(view, conv)` renders a precomputed `project.ChartView`.
- Added `CycleDTO` and `CellDTO.Cycles` so the board can surface active đại-vận, lưu-niên, tiểu-hạn, and nguyệt-hạn palace overlays.
- Updated `StarDTO.Transforms` to include all transform layers in stable order:
  - natal labels stay unprefixed, e.g. `"Hóa Lộc"`;
  - projected labels are prefixed, e.g. `"Đ. Hóa Quyền"` and `"L. Hóa Lộc"`.
- Added `board.PalaceByRole(dto, role)` as the pure helper for future `palace/{role}` HTTP reads.
- Added `board.BuildGraph(view, conv)` plus `GraphDTO`, `GraphNodeDTO`, and `GraphEdgeDTO` to localize the pure M2c graph for read APIs/tools.
- Verification:
  - `cd api && rtk go test ./internal/board ./internal/core/project ./internal/core/graph ./internal/core/pattern` → 14 tests passed.
  - `cd api && rtk go test ./...` → 131 tests passed.
  - `cd api && rtk go vet ./...` → no issues found.
- Deferred as planned:
  - HTTP `GET .../view?year`, `.../palace/{role}`, and `.../graph` routing, ETag/cache headers, and metrics remain M2g.
  - Durable chart-input persistence and recomputation/LRU remain M2f.
  - Core graph cycle IDs still follow the M2c layer-based contract; board cycles carry distinct annual/minor/monthly labels for UI consumption.

## Self-Review

- **Spec coverage:** M2e board DTO consumes resolve/lexicon/project/graph. `view?year`, `palace/{role}`, and `graph` have route-ready pure DTO builders.
- **Deferred:** HTTP routes, ETag, persistence, and metrics remain M2f/M2g per the M2 overview.
- **Placeholder scan:** no placeholder patterns remain.
- **Type consistency:** `BuildView`, `PalaceByRole`, `BuildGraph`, `CycleDTO`, `GraphDTO`, `GraphNodeDTO`, and `GraphEdgeDTO` are defined by the tasks before use.
