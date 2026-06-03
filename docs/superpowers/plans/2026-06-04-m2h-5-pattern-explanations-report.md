# M2h-5 Pattern Explanations Report

**Date:** 2026-06-04

## What Changed

- Added `pattern.Explanation` and extended `pattern.Match` with:
  - `Relation`
  - `Focus`
  - `Explanation`
- Kept `Detect`, `DetectByFocus`, and `DetectWithDefinitions` API-compatible for existing callers.
- Captured explanation entries in the existing `matchCollector`, so each successful requirement contributes deterministic evidence during the normal detector pass.
- Extended the oracle fixture palace sweep to require explanation evidence for every active source-pattern match.

## Evidence Shape

Each explanation entry records:

- requirement kind and target;
- configured star set for `AnyStar` requirements plus the actual matched star;
- transform, marker, or life-stage predicate when applicable;
- contributing branches;
- contributing placement indexes when the predicate matched concrete placements;
- `Matched=true` for successful evidence entries.

Contextual predicates such as marker effects, empty-major-palace checks, and life-stage checks intentionally carry branch evidence without requiring placement indexes.

## Accepted Limit

This is an internal deterministic evidence payload, not the final UI narration layer. The next layer can translate these entries into Vietnamese display strings without re-running detection or inferring why a pattern matched.

## Verification

- `cd api && rtk go test ./internal/core/pattern` -> 23 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 40 passed.
- `cd api && rtk go test ./...` -> 164 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
