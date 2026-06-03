# M2h-8 Explicit Pattern Match Node IDs Report

**Date:** 2026-06-04

## What Changed

- Added stable `PatternMatchNodeID(match)` graph node IDs for concrete pattern matches.
- Added `ToGraphWithPatterns(view, matches)` for deterministic graph tests and future callers that already have curated matches.
- Updated pattern graph node creation to use concrete match IDs instead of catalog pattern IDs.
- Added `pattern_match_id` to board graph pattern nodes while preserving `pattern_id` as catalog identity.
- Added regression coverage proving two matches with the same `pattern.ID` become two distinct graph nodes.

## Match Node ID Contract

Concrete pattern match nodes use:

```text
pattern-match:<pattern_id>:focus:<focus>:relation:<relation>:branches:<branch_csv>:placements:<placement_csv>
```

The ID is derived from canonical match evidence, not traversal order. Branches and placement indexes are sorted before serialization.

## Severity Deferred

Severity/significance scoring remains deferred. It should not be treated as pure "badness"; the future model should represent interpretive weight with fields such as polarity, tier, strength, confidence, and structured score reasons after per-match identity is stable.

## Verification

- `cd api && rtk go test ./internal/core/graph -run 'TestToGraphBuildsDistinctNodesForRepeatedPatternID|TestToGraphBuildsFixedBranchAndProjectionEdges'` -> 2 passed.
- `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges` -> 1 passed.
- `cd api && rtk go test ./internal/core/graph ./internal/board` -> 9 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 41 passed.
- `cd api && rtk go test ./...` -> 165 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
