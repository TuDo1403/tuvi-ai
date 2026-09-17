# Reverse Timeline Tools Spec

**Source:** `docs/reverse-tools.md`

**Goal:** Add deterministic reverse timing search so agents can ask "when does this condition occur?" without manually looping over projected yearly views.

**M1 Scope:** Implement `timeline.search` for `major_cycle` and `year` grains with a generic structured query DSL, ranked matches, and evidence-first output.

**Out of M1 Scope:** Month/day/hour grains, `timeline.match.get`, `timeline.period.get`, `timeline.compare`, `event.search`, score-profile templates, and persistent index caching.

---

## Problem

Existing tools answer forward questions:

- `chart + year -> view`
- `chart + role -> palace context`
- `chart + year + role -> analysis context`

Timing questions need reverse search:

- "Năm nào Hóa Kỵ bay vào Phu Thê?"
- "Đại vận nào kích hoạt cung Tài?"
- "Khi nào cung Quan Lộc được kích hoạt mạnh?"

The agent should not scan years by repeatedly calling `view.get`. The API should build deterministic temporal facts across a range, evaluate structured predicates, rank candidate periods, and return evidence.

---

## Architecture

Add `api/internal/core/timeline` as a pure deterministic package:

1. Resolve a requested time range into inclusive age/year bounds.
2. Project each requested period using `project.Project`.
3. Extract temporal facts for cycles, annual placements, and Tu Hoa transforms.
4. Evaluate structured query criteria against indexed facts.
5. Return ranked period matches with criterion status and evidence.

Expose the package through `api/internal/mcpserver` as `timeline.search`. The MCP layer should only parse user arguments, call the core package, localize IDs/names for DTO output, and preserve the existing strict schema rule.

---

## Supported M1 Input

`timeline.search` accepts the existing birth/chart arguments plus:

```json
{
  "range": {
    "mode": "age",
    "from_age": 20,
    "to_age": 60
  },
  "grain": "year",
  "topic": {
    "role": "career"
  },
  "query": {
    "must": [],
    "should": [],
    "must_not": [],
    "minimum_should_match": 1
  },
  "return": {
    "limit": 10,
    "include_evidence": true,
    "include_scores": true,
    "group_by": "major_cycle"
  }
}
```

### Range Modes

- `age`: inclusive `from_age` and `to_age`
- `year`: inclusive `from_year` and `to_year`
- `relative`: `anchor_year`, `direction` of `past` or `future`, and `years`
- `lifetime`: age `0..120`

Defaults:

- Missing range: age `15..80`
- Missing grain: `year`
- Missing topic: self palace
- Missing limit: `10`

### Grains

M1 supports:

- `major_cycle`
- `year`

---

## Supported M1 Criteria

All criteria include:

- `id`: stable caller-provided criterion ID
- `kind`: criterion kind
- `weight`: integer score contribution

### `cycle`

Matches the active major-cycle palace against a selector.

```json
{
  "id": "major_cycle_enters_career",
  "kind": "cycle",
  "cycle": "major_cycle",
  "where": {
    "scope": {"role": "career"},
    "relations": ["focus", "viewing_set"]
  },
  "weight": 35
}
```

### `placement`

Matches projected placements by layer, star, and selector.

```json
{
  "id": "annual_thai_tue_hits_career",
  "kind": "placement",
  "layer": "annual",
  "star_id": "thai_tue",
  "where": {
    "scope": {"role": "career"},
    "relations": ["viewing_set"]
  },
  "weight": 25
}
```

### `combo`

Matches a set of stars in the same palace, branch, viewing set, triad, or opposition axis.

```json
{
  "id": "annual_tang_mon_bach_ho_health",
  "kind": "combo",
  "layer": "annual",
  "stars": ["tang_mon", "bach_ho"],
  "mode": "same_viewing_set",
  "where": {
    "scope": {"role": "health"},
    "relations": ["viewing_set"]
  },
  "weight": 50
}
```

### `star_class_count`

Matches when at least `min_count` facts of a class hit a selector.

```json
{
  "id": "malefics_hit_spouse",
  "kind": "star_class_count",
  "layer": "annual",
  "class": "malefic",
  "min_count": 2,
  "where": {
    "scope": {"role": "spouse"},
    "relations": ["viewing_set"]
  },
  "weight": 30
}
```

### `transform`

Matches Tu Hoa transform lines by source layer, transform ID, optional source selector, and destination selector.

```json
{
  "id": "annual_ky_to_spouse",
  "kind": "transform",
  "source_layer": "annual",
  "transform_id": "ky",
  "to": {
    "scope": {"role": "spouse"},
    "relations": ["focus"]
  },
  "weight": 50
}
```

### `activation`

Generic topic activation wrapper. M1 maps it to cycle, annual placement, and transform facts that touch the target selector with at least the requested strength.

```json
{
  "id": "career_activated",
  "kind": "activation",
  "target": {"role": "career"},
  "by": ["major_cycle_palace", "thai_tue", "transform"],
  "min_strength": "medium",
  "weight": 50
}
```

---

## Selector Relations

Selectors use a topic scope and relation list:

```json
{
  "scope": {"role": "career"},
  "relations": ["focus", "triad_forward", "triad_backward", "opposition"]
}
```

M1 relation support:

- `focus`
- `triad_forward`
- `triad_backward`
- `triad`
- `opposition`
- `viewing_set`
- `left_flank`
- `right_flank`
- `flanking`
- `harmony`
- `same_branch`
- `same_role`
- `any`

`viewing_set` expands to `focus + triad_forward + triad_backward + opposition`.

---

## Output Contract

The tool returns evidence-first data:

```json
{
  "id": "chart_hash",
  "search_id": "search_hash",
  "grain": "year",
  "range": {
    "mode": "age",
    "from_age": 20,
    "to_age": 60,
    "from_year": 2009,
    "to_year": 2049
  },
  "topic": {
    "role_id": "career",
    "role": "Quan Lộc",
    "branch_id": "thin"
  },
  "matches": [
    {
      "match_id": "match_year_2028",
      "period": {
        "kind": "year",
        "year": 2028,
        "age": 39,
        "major_cycle": {
          "from_age": 36,
          "to_age": 45,
          "role_id": "career",
          "branch_id": "thin"
        }
      },
      "score": 82,
      "confidence": "medium",
      "polarity": "mixed_positive",
      "criteria": [
        {
          "criterion_id": "annual_ky_to_spouse",
          "status": "matched",
          "score": 50,
          "evidence_ids": ["ev_year_2028_transform_annual_ky_star_7"]
        }
      ],
      "evidence": [
        {
          "evidence_id": "ev_year_2028_transform_annual_ky_star_7",
          "kind": "transform",
          "layer": "annual",
          "transform_id": "ky",
          "star_id": "liem_trinh",
          "from": {"role_id": "wealth", "branch_id": "thin"},
          "to": {"role_id": "spouse", "branch_id": "than"},
          "relation_to_topic": "focus",
          "weight": 50
        }
      ]
    }
  ],
  "facets": {
    "by_major_cycle": [
      {
        "from_age": 36,
        "to_age": 45,
        "match_count": 3,
        "max_score": 82
      }
    ]
  }
}
```

Sorting must be deterministic:

1. Higher score first
2. Earlier year/age second
3. Stable period key third

---

## Correctness Requirements

- Facts must be derived from existing `project.Project`, `ansao.PlaceAnnualStars`, `ansao.AnnualTuHoa`, and `ansao.MajorCycleTuHoa`.
- `timeline.search` must not mutate the natal chart.
- `must` criteria must all match.
- `must_not` criteria exclude a period if matched.
- `should` criteria score periods; `minimum_should_match` controls admission when no `must` criteria exist.
- Evidence IDs must be stable for the same chart, range, query, and engine version.
- M1 must reject unsupported grains and invalid ranges with explicit errors.
- MCP schemas must remain top-level object schemas and avoid top-level `oneOf`, `anyOf`, `allOf`, `enum`, and `not`.

---

## Performance Requirements

- Resolve range once, then project each period at most once.
- Build per-period indexes by kind, star, role, transform, and layer for O(1)/small-slice criterion candidate lookups.
- Avoid repeated board DTO construction inside core search.
- Cap default results at `10`.
- Apply `limit` after deterministic ranking, not during scanning.

---

## Later Phases

1. `timeline.match.get`: detail expansion for one search match.
2. `timeline.period.get`: period-specific deterministic context.
3. `timeline.compare`: side-by-side period scoring.
4. `event.search`: audited event templates that compile to structured queries.
5. Score profiles for career, wealth, relationship, health, and property movement.
6. `timeline.index.ensure`: persistent/cacheable index by chart key, convention, engine version, range, and grain.
