# M2h-6 Graph Board Pattern Explanations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Expose structured pattern explanation evidence through the semantic graph and localized board graph DTO.

**Architecture:** Keep pattern detection as the source of truth. Copy `pattern.Match` focus/relation/explanation data onto pattern graph nodes, then localize that canonical evidence in `board.GraphNodeDTO` without inventing user-facing prose.

**Tech Stack:** Go, `api/internal/core/pattern`, `api/internal/core/graph`, `api/internal/board`, RTK-wrapped Go tests.

---

### Task 1: Core Graph Carries Pattern Evidence

**Files:**
- Modify: `api/internal/core/graph/graph.go`
- Test: `api/internal/core/graph/graph_test.go`

- [x] **Step 1: Write the failing graph test**

Add assertions to `TestToGraphBuildsFixedBranchAndProjectionEdges`:

```go
	patternNode := g.Node(PatternNodeID(pattern.PatternSatPhaTham))
	require.NotNil(t, patternNode)
	require.Equal(t, spt.Focus, patternNode.PatternFocus)
	require.Equal(t, spt.Relation, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternExplanation)
	require.Equal(t, spt.Explanation[0].Kind, patternNode.PatternExplanation[0].Kind)
```

- [x] **Step 2: Run test to verify it fails**

Run: `cd api && rtk go test ./internal/core/graph -run TestToGraphBuildsFixedBranchAndProjectionEdges`

Expected: build failure because graph `Node` does not expose `PatternFocus`, `PatternRelation`, or `PatternExplanation`.

- [x] **Step 3: Add graph node fields**

Extend `coregraph.Node`:

```go
	PatternRelation    pattern.RelationMode
	PatternFocus       canon.Branch
	PatternExplanation []pattern.Explanation
```

- [x] **Step 4: Populate pattern node fields**

Update `addPatterns`:

```go
	b.addNode(Node{
		ID: PatternNodeID(match.ID), Kind: NodePattern, Pattern: match.ID,
		PatternRelation: match.Relation, PatternFocus: match.Focus,
		PatternExplanation: append([]pattern.Explanation(nil), match.Explanation...),
	})
```

- [x] **Step 5: Run focused graph test**

Run: `cd api && rtk go test ./internal/core/graph -run TestToGraphBuildsFixedBranchAndProjectionEdges`

Expected: PASS.

### Task 2: Board DTO Localizes Pattern Evidence

**Files:**
- Modify: `api/internal/board/graph.go`
- Test: `api/internal/board/graph_test.go`

- [x] **Step 1: Write the failing board DTO test**

Add pattern-node assertions to `TestBuildGraphLocalizesNodesAndEdges`:

```go
	patternNode := requireFirstPatternNode(t, dto)
	require.NotEmpty(t, patternNode.PatternExplanation)
	require.NotNil(t, patternNode.PatternFocusID)
	require.NotEmpty(t, patternNode.PatternFocus)
	require.NotEmpty(t, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Kind)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Branches)
```

Add helper:

```go
func requireFirstPatternNode(t *testing.T, dto GraphDTO) GraphNodeDTO {
	t.Helper()
	for _, node := range dto.Nodes {
		if node.Kind == "pattern" {
			return node
		}
	}
	t.Fatalf("pattern node not found")
	return GraphNodeDTO{}
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges`

Expected: build failure because graph DTO pattern explanation fields do not exist.

- [x] **Step 3: Add DTO types**

Add:

```go
type GraphPatternExplanationDTO struct {
	KindID uint8 `json:"kind_id"`
	Kind string `json:"kind"`
	TargetID uint8 `json:"target_id"`
	Target string `json:"target"`
	StarID *uint16 `json:"star_id,omitempty"`
	Star string `json:"star,omitempty"`
	Stars []GraphStarRefDTO `json:"stars,omitempty"`
	TransformID *uint8 `json:"transform_id,omitempty"`
	Transform string `json:"transform,omitempty"`
	MarkerID *uint8 `json:"marker_id,omitempty"`
	Marker string `json:"marker,omitempty"`
	LifeStageID *uint8 `json:"life_stage_id,omitempty"`
	LifeStage string `json:"life_stage,omitempty"`
	Branches []GraphBranchRefDTO `json:"branches"`
	Placements []int `json:"placements,omitempty"`
	Matched bool `json:"matched"`
}

type GraphBranchRefDTO struct {
	ID uint8 `json:"id"`
	Name string `json:"name"`
}

type GraphStarRefDTO struct {
	ID uint16 `json:"id"`
	Name string `json:"name"`
}
```

Extend `GraphNodeDTO`:

```go
	PatternRelationID *uint8 `json:"pattern_relation_id,omitempty"`
	PatternRelation string `json:"pattern_relation,omitempty"`
	PatternFocusID *uint8 `json:"pattern_focus_id,omitempty"`
	PatternFocus string `json:"pattern_focus,omitempty"`
	PatternExplanation []GraphPatternExplanationDTO `json:"pattern_explanation,omitempty"`
```

- [x] **Step 4: Map graph node evidence to DTO**

In the `NodePattern` branch of `graphNodeDTO`, set relation/focus fields and call `patternExplanationDTO` for every explanation entry. Use existing `lexicon.Vietnamese` methods for star, branch, transform, marker, and life-stage labels.

- [x] **Step 5: Run focused board test**

Run: `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges`

Expected: PASS.

### Task 3: Docs And Verification

**Files:**
- Create: `docs/superpowers/plans/2026-06-04-m2h-6-graph-board-pattern-explanations-report.md`
- Modify: `docs/superpowers/plans/2026-06-03-m2c-graph-pattern.md`

- [x] **Step 1: Document the payload exposure**

Record that graph nodes now carry canonical pattern evidence and board DTOs expose localized labels for downstream APIs/tools.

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

Expected: all pass, vet reports no issues, and diff check is clean.

Actual:

- `cd api && rtk go test ./internal/core/graph ./internal/board` -> 8 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 40 passed.
- `cd api && rtk go test ./...` -> 164 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
