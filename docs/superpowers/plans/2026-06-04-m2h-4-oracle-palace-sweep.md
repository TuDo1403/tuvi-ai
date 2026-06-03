# M2h-4 Oracle Palace Sweep Plan

**Date:** 2026-06-04

## Goal

Expand M2h-3 from compact source-shape differentials into real oracle fixture chart sweeps. The detector must expose which palace focus produced a match, then the test corpus must scan every committed oracle-projected chart through all 12 focus branches.

## Scope

- [x] Add a focus-aware pattern API that preserves the existing flattened `Detect` contract.
- [x] Add TDD coverage for focus reporting on an opposition match.
- [x] Reuse committed cohoc oracle fixtures through the existing oracle adapter path.
- [x] Validate each projected view still agrees with oracle major/minor active cycle palaces.
- [x] Assert every oracle fixture produces at least one source-pattern match from all 12 focus palaces.
- [x] Keep contextual patterns active even when they do not collect star placements, such as marker and empty-major-palace requirements.

## Out of Scope

- Semantic oracle pattern-label comparison. The cohoc oracle fixtures provide chart/palace/star/cycle data, not stable IDs for the rewrite's imported source-pattern catalog.
- Explanation payloads for UI rendering. The sweep validates active detection and focus coverage; explanation serialization remains a follow-up.
- Daily projection. Monthly projection already has an oracle differential; this step stays focused on annual projected charts and all focus palaces.

## Verification

- [x] `cd api && rtk go test ./internal/core/pattern -run 'TestOracleFixturePatternFocusSweep|TestDetectWithDefinitionsByFocusReportsFocusPalace'`
- [x] `cd api && rtk go test ./internal/core/pattern`
- [x] `cd api && rtk go test ./internal/core/pattern ./internal/core/graph ./internal/board ./internal/apihttp`
- [x] `cd api && rtk go test ./...`
- [x] `cd api && rtk go vet ./...`
- [x] `rtk go test ./...`
- [x] `rtk go vet ./...`
- [x] `git diff --check`
