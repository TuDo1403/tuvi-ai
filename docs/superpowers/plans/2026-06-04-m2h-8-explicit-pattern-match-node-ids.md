# M2h-8 Explicit Pattern Match Node IDs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Represent each detected pattern match as its own graph node, even when multiple matches share the same pattern ID.

**Architecture:** Keep `pattern.ID` as catalog identity and introduce a separate graph node identity for the concrete match instance. The stable match node ID is derived from match ID, focus branch, relation, involved branches, and placement indexes. Board DTOs expose both `pattern_id` and `pattern_match_id`.

**Tech Stack:** Go, `api/internal/core/pattern`, `api/internal/core/graph`, `api/internal/board`, RTK-wrapped Go tests.

---

## Deferred Note

Severity/significance scoring remains deferred. When implemented, it should be modeled as interpretive weight metadata rather than hardcoded "badness": polarity, tier, strength, confidence, and structured score reasons can be added after per-match graph identity is stable.

### Task 1: Core Graph Match IDs

**Files:**
- Modify: `api/internal/core/graph/graph.go`
- Test: `api/internal/core/graph/graph_test.go`

- [x] **Step 1: Write the failing test**

Add a synthetic graph test that creates two matches with the same `pattern.ID`, different focus branches, and verifies two distinct pattern nodes:

```go
func TestToGraphBuildsDistinctNodesForRepeatedPatternID(t *testing.T) {
	view := project.ChartView{Effective: []resolve.ResolvedPlacement{
		{Placement: chart.Placement{ID: canon.StarTaPhu, At: canon.BranchTy, Source: chart.SourceRef{Layer: canon.LayerNatal}}},
		{Placement: chart.Placement{ID: canon.StarHuuBat, At: canon.BranchSuu, Source: chart.SourceRef{Layer: canon.LayerNatal}}},
	}}
	g := ToGraphWithPatterns(view, []pattern.Match{
		{ID: pattern.ID("repeat"), Name: "Repeat", Focus: canon.BranchTy, Relation: pattern.RelationConjunction, Branches: []canon.Branch{canon.BranchTy}, Placements: []int{0}},
		{ID: pattern.ID("repeat"), Name: "Repeat", Focus: canon.BranchSuu, Relation: pattern.RelationConjunction, Branches: []canon.Branch{canon.BranchSuu}, Placements: []int{1}},
	})

	firstID := PatternMatchNodeID(g.Node(PatternNodeID(pattern.ID("repeat"))).PatternMatch)
	require.NotEqual(t, firstID, PatternNodeID(pattern.ID("repeat")))
	require.NotNil(t, g.Node(firstID))
	require.Len(t, patternNodes(g, pattern.ID("repeat")), 2)
}
```

The final test can use tighter helper names, but it must prove same-catalog-ID matches do not collapse into one node.

- [x] **Step 2: Run test to verify it fails**

Run: `cd api && rtk go test ./internal/core/graph -run TestToGraphBuildsDistinctNodesForRepeatedPatternID`

Expected: build failure because `ToGraphWithPatterns`, `PatternMatchNodeID`, or match node fields do not exist.

- [x] **Step 3: Add stable match identity helpers**

Add:

```go
type PatternMatch struct {
	ID pattern.ID
	Focus canon.Branch
	Relation pattern.RelationMode
	Branches []canon.Branch
	Placements []int
}

func PatternMatchNodeID(match pattern.Match) string
```

The ID should be stable and explicit:

```text
pattern-match:<id>:focus:<focus>:relation:<relation>:branches:<csv>:placements:<csv>
```

- [x] **Step 4: Build graph with explicit pattern matches**

Add `ToGraphWithPatterns(view project.ChartView, matches []pattern.Match) Graph`, make `ToGraph` call it, and update `addPatterns` to create `NodePattern` nodes using `PatternMatchNodeID(match)` instead of `PatternNodeID(match.ID)`.

Keep `PatternNodeID(id)` as a catalog-level helper for compatibility, but do not use it as the concrete match node ID.

- [x] **Step 5: Run focused graph test**

Run: `cd api && rtk go test ./internal/core/graph -run 'TestToGraphBuildsDistinctNodesForRepeatedPatternID|TestToGraphBuildsFixedBranchAndProjectionEdges'`

Expected: PASS.

### Task 2: Board DTO Exposes Pattern Match IDs

**Files:**
- Modify: `api/internal/board/graph.go`
- Test: `api/internal/board/graph_test.go`

- [x] **Step 1: Write the failing board test**

Extend pattern node assertions:

```go
	require.NotEmpty(t, patternNode.PatternMatchID)
	require.NotEqual(t, patternNode.PatternID, patternNode.PatternMatchID)
```

- [x] **Step 2: Run test to verify it fails**

Run: `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges`

Expected: build failure because `PatternMatchID` is missing.

- [x] **Step 3: Add DTO field**

Extend `GraphNodeDTO`:

```go
	PatternMatchID string `json:"pattern_match_id,omitempty"`
```

Set it from `coregraph.Node.ID` for `NodePattern`.

- [x] **Step 4: Run focused board test**

Run: `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges`

Expected: PASS.

### Task 3: Docs And Verification

**Files:**
- Create: `docs/superpowers/plans/2026-06-04-m2h-8-explicit-pattern-match-node-ids-report.md`
- Modify: `docs/superpowers/plans/2026-06-03-m2c-graph-pattern.md`

- [x] **Step 1: Document severity deferral and match-node contract**

Record severity/significance scoring as deferred and document that graph pattern nodes now represent concrete matches, while `pattern_id` remains catalog identity.

- [x] **Step 2: Run verification**

Run:

```bash
cd api && rtk go test ./internal/core/graph ./internal/board
cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp
cd api && rtk go test ./...
cd api && rtk go vet ./...
rtk go test ./...
rtk go vet ./...
git diff --check
```

Expected: all pass, vet reports no issues, diff check clean.

Actual:

- `cd api && rtk go test ./internal/core/graph ./internal/board` -> 9 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 41 passed.
- `cd api && rtk go test ./...` -> 165 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
