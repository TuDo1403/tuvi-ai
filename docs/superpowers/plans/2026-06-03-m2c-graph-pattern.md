# M2c — graph + pattern

**Goal:** derive a graph read model from a projected `ChartView` and add pure pattern detection over that
view. The graph is generated from immutable chart facts and fixed branch arithmetic; it is never stored as
truth and never depends on board/grid layout.

## Scope

- `internal/core/graph`: `ToGraph(view)` returns stable semantic nodes and edges for:
  - chart, palace, role, placement, cycle, marker, transform, and pattern nodes;
  - fixed branch relationships: opposition, triad, flanking, harmony;
  - projection relationships: cycle activation, marker effects, transform edges;
  - pattern relationships: pattern node to involved palaces and placements.
- `internal/core/pattern`: definition-driven deterministic pattern detection. Start with one major-star
  definition, but keep the evaluator generic so adding catalog entries is data-shaped.

## Gate

- Branch relationship edges must match `chart.Opposition`, `chart.Triad`, `chart.Harmony`, and
  `chart.Flanking`.
- Active `ChartView` cycles must be represented through `EdgeActivatedByCycle`.
- Pattern matches must produce pattern nodes and `EdgeFormsPattern` links.
- Known sample chart detects `Sát Phá Tham`.
- Default pattern definitions expose relation mode, scope, required stars, and excluded stars.
- Custom definitions can be evaluated without adding a custom detector function.

## Implementation checkpoint

- Added `pattern.Detect(view)` with `PatternSatPhaTham`.
- Hardened `pattern` into a registry-driven evaluator:
  - `Definition{ID, Name, Required, Excluded, Relation, Scope}`;
  - relation modes: conjunction, triad, opposition, viewing set;
  - scopes: any, natal, projected;
  - `DefaultDefinitions()` and `DetectWithDefinitions(view, definitions)`.
- Added `graph.ToGraph(view)` with stable node ID helpers and de-duplicated edges.
- Added tests:
  - `TestDetectSatPhaThamOnSampleChart`
  - `TestDefaultDefinitionsExposeSatPhaThamRule`
  - `TestDetectWithDefinitionsUsesProvidedRegistry`
  - `TestToGraphBuildsFixedBranchAndProjectionEdges`

## M2h checkpoints

- Imported 47 representable source definitions from `internal/tool/chart/combinations.go` into the
  default pattern catalog.
- Added `Definition.Relations` for source rows with multiple relation methods while preserving the
  existing `Definition.Relation` field for compatibility.
- Added catalog tests for imported IDs, relation-list cloning, and multi-relation detection.
- Documented unsupported legacy primitives in
  `docs/superpowers/plans/2026-06-04-m2h-placeholder-audit.md`.
- M2h-2 replaced the partial import with an active source catalog:
  - every source row is represented by a default definition;
  - `Definition.Requirements` supports star, transform, marker, empty-major-palace, life-stage,
    and exalted-self-element predicates;
  - `Phá Không Kiếp` is corrected to `Phá Quân + Địa Không + Địa Kiếp`;
  - the audit now records active predicate families instead of unsupported source rows.
- M2h-3 added a compact source differential:
  - shared fixture cases compare old source display names against new stable pattern IDs;
  - covered star, transform, marker, VCD/status, life-stage, cloned display-name, and corrected
    source-row cases.
- M2h-4 added oracle fixture palace sweeps:
  - `DetectByFocus` exposes focus-indexed matches while `Detect` preserves the flattened API;
  - every committed oracle fixture is projected, checked against oracle major/minor cycle markers,
    and scanned across all 12 palace focus branches.
- M2h-5 added deterministic pattern explanations:
  - `Match` now carries focus, relation, and structured requirement evidence;
  - source-pattern oracle sweeps require every active match to include explanation branches.
- M2h-6 exposed pattern explanations through graph/board payloads:
  - pattern graph nodes carry focus, relation, and canonical explanation evidence;
  - localized board graph DTO pattern nodes include relation/focus labels and requirement evidence refs.
- M2h-7 added deterministic Vietnamese narratives:
  - pattern DTO nodes include a concise `pattern_narrative`;
  - each requirement evidence entry includes a localized `text` sentence derived from structured fields.
- M2h-8 added explicit per-match pattern graph IDs:
  - concrete pattern graph nodes now use stable `pattern-match:*` IDs derived from match evidence;
  - board DTOs expose both `pattern_id` for catalog identity and `pattern_match_id` for graph identity;
  - same-ID pattern matches no longer collapse into one graph node.
- M2h-9 pinned the public graph API contract:
  - `GET /v1/charts/{id}/graph` returns per-match pattern node IDs, catalog IDs, relation/focus labels,
    Vietnamese narratives, and localized explanation text;
  - identical graph requests return stable ETags, stable JSON bodies, and stable `pattern_match_id` values.

## Deferred

- Pattern severity/significance scoring is deferred. It should model interpretive weight rather than
  only "badness", with future metadata such as polarity, tier, strength, confidence, and score reasons.
- Semantic oracle pattern-label tuning when a source can provide stable pattern IDs or expectation rows.
