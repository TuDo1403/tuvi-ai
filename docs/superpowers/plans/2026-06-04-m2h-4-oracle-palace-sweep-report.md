# M2h-4 Oracle Palace Sweep Report

**Date:** 2026-06-04

## What Changed

- Added `pattern.FocusMatch`, `DetectByFocus`, and `DetectWithDefinitionsByFocus`.
- Refactored `DetectWithDefinitions` to flatten and dedupe focus-aware matches, preserving the existing public `[]Match` behavior.
- Made `oracle.LoadFixtures` resolve fixture paths from its source file, so differential tests outside `api/internal/oracle` can reuse the same committed fixture corpus.
- Added `TestOracleFixturePatternFocusSweep`, which projects every oracle fixture chart and checks all 12 focus palaces.

## Sweep Contract

For every committed oracle fixture:

- Build the same natal chart used by the oracle differential harness.
- Apply the fixture's cohoc lunar day/month and birth-year can-chi.
- Project the chart for `input.namHan`.
- Reconfirm projected major/minor cycle palaces against cohoc oracle markers.
- Run source-pattern detection by focus.
- Require at least one active source-pattern match from each of the 12 focus palaces.
- Require every focus match to carry a stable ID, name, and valid branch set.

## Accepted Limitation

This is a chart-corpus and focus-coverage differential, not a semantic oracle pattern-name differential. The external cohoc fixtures do not emit the rewrite's source-pattern IDs. M2h-3 still covers direct old-source versus new-catalog row shapes through shared compact cases.

## Next Gate

The next useful gate is an explanation payload: each match should expose which requirements fired, which focus branch was scanned, and which branches/placements/markers contributed. That will make UI rendering and future source-row tuning much easier to review.

## Verification

- `cd api && rtk go test ./internal/core/pattern -run 'TestOracleFixturePatternFocusSweep|TestDetectWithDefinitionsByFocusReportsFocusPalace'` -> 2 passed.
- `cd api && rtk go test ./internal/core/pattern` -> 22 passed.
- `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp` -> 39 passed.
- `cd api && rtk go test ./...` -> 163 passed.
- `cd api && rtk go vet ./...` -> no issues.
- `rtk go test ./...` -> 84 passed.
- `rtk go vet ./...` -> no issues.
- `git diff --check` -> clean.
