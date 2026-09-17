# M2h-5 Pattern Explanations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add deterministic explanation payloads to pattern matches so each detected source pattern can show why it matched.

**Architecture:** Extend `pattern.Match` with stable, structured evidence entries. The evaluator already centralizes requirement matching, so explanation capture should happen in the existing collector without adding a second pass or changing the flattened `Detect` API.

**Tech Stack:** Go, `api/internal/core/pattern`, existing `project.ChartView`/`resolve.ResolvedPlacement` types, RTK-wrapped Go tests.

---

### Task 1: Match Explanation Types

**Files:**
- Modify: `api/internal/core/pattern/pattern.go`
- Test: `api/internal/core/pattern/pattern_test.go`

- [x] **Step 1: Write the failing test**

Add a test that detects an opposition pair and asserts the focus match includes evidence for each star requirement:

```go
func TestDetectWithDefinitionsByFocusExplainsMatchedRequirements(t *testing.T) {
	view := project.ChartView{Effective: []resolve.ResolvedPlacement{
		{Placement: chart.Placement{ID: canon.StarTaPhu, At: canon.BranchTy, Source: chart.SourceRef{Layer: canon.LayerNatal}}},
		{Placement: chart.Placement{ID: canon.StarHuuBat, At: canon.BranchNgo, Source: chart.SourceRef{Layer: canon.LayerNatal}}},
	}}

	matches := DetectWithDefinitionsByFocus(view, []Definition{{
		ID: ID("opposition_pair"), Name: "Opposition Pair",
		Required: []canon.StarID{canon.StarTaPhu, canon.StarHuuBat},
		Relations: []RelationMode{RelationOpposition}, Scope: ScopeNatal,
	}})

	require.NotEmpty(t, matches)
	require.Equal(t, RelationOpposition, matches[0].Match.Relation)
	require.Len(t, matches[0].Match.Explanation, 2)
	require.Equal(t, RequirementStar, matches[0].Match.Explanation[0].Kind)
	require.Equal(t, canon.StarTaPhu, matches[0].Match.Explanation[0].Star)
	require.Contains(t, matches[0].Match.Explanation[0].Branches, canon.BranchTy)
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `cd api && rtk go test ./internal/core/pattern -run TestDetectWithDefinitionsByFocusExplainsMatchedRequirements`

Expected: build failure because `Match.Relation` and `Match.Explanation` do not exist.

- [x] **Step 3: Add minimal explanation model**

Add:

```go
type Explanation struct {
	Kind       RequirementKind
	Target     RequirementTarget
	Star       canon.StarID
	Stars      []canon.StarID
	Transform  canon.Transform
	Marker     canon.MarkerKind
	LifeStage  canon.LifeStage
	Branches   []canon.Branch
	Placements []int
	Matched    bool
}
```

Extend `Match` with:

```go
Relation    RelationMode
Focus       canon.Branch
Explanation []Explanation
```

- [x] **Step 4: Capture evidence in the existing collector**

Have successful requirement checks append one explanation entry with the requirement kind, target, matching branches, and contributing placement indices where applicable. Marker, empty-major-palace, and life-stage requirements should also emit evidence even when they do not add star placements.

- [x] **Step 5: Run the focused test**

Run: `cd api && rtk go test ./internal/core/pattern -run TestDetectWithDefinitionsByFocusExplainsMatchedRequirements`

Expected: PASS.

### Task 2: Oracle Sweep Explanation Guard

**Files:**
- Modify: `api/internal/core/pattern/oracle_sweep_test.go`

- [x] **Step 1: Add explanation assertions**

Inside `TestOracleFixturePatternFocusSweep`, assert every focus match has at least one explanation entry and every entry carries valid branches.

- [x] **Step 2: Run the oracle sweep**

Run: `cd api && rtk go test ./internal/core/pattern -run TestOracleFixturePatternFocusSweep`

Expected: PASS.

### Task 3: Docs And Verification

**Files:**
- Create: `docs/superpowers/plans/2026-06-04-m2h-5-pattern-explanations-report.md`
- Modify: `docs/superpowers/plans/2026-06-03-m2c-graph-pattern.md`

- [x] **Step 1: Document payload shape and accepted limits**

Record that explanation payloads are internal deterministic evidence, not yet the final UI wording layer.

- [x] **Step 2: Run verification**

Run:

```bash
cd api && rtk go test ./internal/core/pattern
cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp
cd api && rtk go test ./...
cd api && rtk go vet ./...
rtk go test ./...
rtk go vet ./...
git diff --check
```

Expected: all pass, vet has no issues, diff check clean.

Actual:

- `cd api && rtk go test ./internal/core/pattern` -> 23 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 40 passed.
- `cd api && rtk go test ./...` -> 164 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
