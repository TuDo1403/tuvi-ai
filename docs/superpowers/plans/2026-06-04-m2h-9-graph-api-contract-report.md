# M2h-9 Graph API Contract Report

**Date:** 2026-06-04

## What Changed

- Added an API-level graph contract test for `GET /v1/charts/{id}/graph?year=2026&month=4`.
- Asserted that public pattern nodes include:
  - `pattern_id` as catalog identity;
  - `pattern_match_id` as concrete graph identity;
  - relation and focus labels;
  - `pattern_narrative`;
  - localized `pattern_explanation[].text` with structured branch evidence.
- Asserted deterministic repeated graph responses by comparing ETags, raw JSON response bodies, and repeated `pattern_match_id` values.
- Updated the M2c checkpoint to record the public API contract.

## Implementation Note

The focused M2h-9 test passed on the first run. No production-code change was needed because M2h-6 through M2h-8 already propagated pattern fields from core graph nodes through board DTOs and the graph route.

## Verification

- `cd api && rtk go test ./internal/apihttp -run TestGraphRouteReturnsPatternContract` -> 1 passed.
- `cd api && rtk go test ./internal/apihttp -run 'TestGraphRouteReturnsPatternContract|TestGraphRouteReturnsLocalizedGraphWithCacheHeaders'` -> 2 passed.
- `cd api && rtk go test ./internal/apihttp` -> 10 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 42 passed.
- `cd api && rtk go test ./...` -> 166 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
