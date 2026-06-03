# M2h-7 Vietnamese Pattern Narratives Report

**Date:** 2026-06-04

## What Changed

- Added `pattern_narrative` to pattern graph nodes in the board DTO.
- Added `text` to each `pattern_explanation` entry.
- Kept all structured evidence fields from M2h-6 intact, so downstream clients can use either machine-readable evidence or deterministic Vietnamese text.

## Rendering Shape

Pattern node narrative:

```text
<Pattern> lập tại cung <focus> theo quan hệ <relation>.
```

Explanation entry narrative:

```text
Điều kiện <kind> tại <branches>: <matched detail>.
```

Matched detail is derived from the already-localized evidence fields:

- concrete star;
- actual star plus configured star group for `AnyStar`;
- transform;
- marker;
- life-stage;
- contextual target when the predicate is not placement-backed.

## Boundary

Narrative rendering is presentation logic in `internal/board`. It does not change detector truth, graph topology, oracle differential semantics, or the structured evidence contract.

## Verification

- `cd api && rtk go test ./internal/board -run TestBuildGraphLocalizesNodesAndEdges` -> 1 passed.
- `cd api && rtk go test ./internal/board` -> 7 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 40 passed.
- `cd api && rtk go test ./...` -> 164 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
