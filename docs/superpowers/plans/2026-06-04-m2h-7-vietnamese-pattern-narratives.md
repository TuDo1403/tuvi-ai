# M2h-7 Vietnamese Pattern Narratives Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add deterministic Vietnamese narrative strings for pattern graph explanations on top of the structured board DTO evidence.

**Architecture:** Keep canonical evidence in `pattern.Match` and `core/graph`. Render localized, user-facing text only in `internal/board`, where Vietnamese labels already live. Add one pattern-node summary string plus one text string per explanation entry.

**Tech Stack:** Go, `api/internal/board`, existing `lexicon.Vietnamese`, RTK-wrapped Go tests.

---

### Task 1: Board DTO Narrative Fields

**Files:**
- Modify: `api/internal/board/graph.go`
- Test: `api/internal/board/graph_test.go`

- [x] **Step 1: Write the failing test**

Extend `TestBuildGraphLocalizesNodesAndEdges`:

```go
	patternNode := requireFirstPatternNode(t, dto)
	require.NotEmpty(t, patternNode.PatternNarrative)
	require.Contains(t, patternNode.PatternNarrative, patternNode.Pattern)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternFocus)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Text)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Kind)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Branches[0].Name)
```

- [x] **Step 2: Run test to verify it fails**

Run: `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges`

Expected: build failure because `PatternNarrative` and explanation `Text` do not exist.

- [x] **Step 3: Add DTO fields**

Extend `GraphNodeDTO`:

```go
	PatternNarrative string `json:"pattern_narrative,omitempty"`
```

Extend `GraphPatternExplanationDTO`:

```go
	Text string `json:"text"`
```

- [x] **Step 4: Render deterministic Vietnamese text**

Add helpers:

```go
func patternNarrativeDTO(dto GraphNodeDTO) string
func patternExplanationTextDTO(e GraphPatternExplanationDTO) string
func branchNamesDTO(branches []GraphBranchRefDTO) string
func starNamesDTO(stars []GraphStarRefDTO) string
```

Node narrative shape:

```text
<Pattern> lập tại cung <focus> theo quan hệ <relation>.
```

Evidence text shapes:

```text
Điều kiện <kind> tại <branches>: <star/transform/marker/life-stage/context>.
```

Keep the renderer data-driven and avoid interpretation beyond the existing evidence fields.

- [x] **Step 5: Run focused board test**

Run: `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges`

Expected: PASS.

### Task 2: Docs And Verification

**Files:**
- Create: `docs/superpowers/plans/2026-06-04-m2h-7-vietnamese-pattern-narratives-report.md`
- Modify: `docs/superpowers/plans/2026-06-03-m2c-graph-pattern.md`

- [x] **Step 1: Document rendering boundary**

Record that narrative rendering is board/API presentation logic and does not feed back into detector truth.

- [x] **Step 2: Run verification**

Run:

```bash
cd api && rtk go test ./internal/board
cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp
cd api && rtk go test ./...
cd api && rtk go vet ./...
rtk go test ./...
rtk go vet ./...
git diff --check
```

Expected: all pass, vet reports no issues, diff check clean.

Actual:

- `cd api && rtk go test ./internal/board` -> 7 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 40 passed.
- `cd api && rtk go test ./...` -> 164 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
