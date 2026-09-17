# M2h-6 Graph Board Pattern Explanations Report

**Date:** 2026-06-04

## What Changed

- Pattern graph nodes now carry canonical evidence from `pattern.Match`:
  - pattern relation mode;
  - focus branch;
  - structured explanation entries.
- Board graph DTOs now expose localized pattern explanation evidence on pattern nodes.
- The graph and board tests now assert the evidence path from detector match to graph node to DTO node.

## DTO Shape

Pattern graph nodes include:

- `pattern_relation_id` and `pattern_relation`
- `pattern_focus_id` and `pattern_focus`
- `pattern_explanation`

Each explanation entry includes:

- requirement kind ID and label;
- requirement target ID and label;
- optional singular matched star;
- optional configured star set for `AnyStar`;
- optional transform, marker, or life-stage label;
- branch references with IDs and localized names;
- placement indexes when a concrete placement contributed;
- `matched`.

## Accepted Limit

Pattern graph node IDs remain keyed by pattern ID for compatibility with the existing graph surface. If the product needs multiple same-ID pattern matches shown independently, the next graph step should introduce explicit pattern-match node IDs while keeping the DTO evidence shape.

## Verification

- `cd api && rtk go test ./internal/core/graph -run TestToGraphBuildsFixedBranchAndProjectionEdges` -> 1 passed.
- `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges` -> 1 passed.
- `cd api && rtk go test ./internal/core/graph ./internal/board` -> 8 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 40 passed.
- `cd api && rtk go test ./...` -> 164 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
