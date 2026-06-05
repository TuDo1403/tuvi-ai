Below is the consolidated spec from our discussion. This is written so you can hand it to an OpenCode / coding agent and have it implement the next version of your Tử Vi MCP tool layer and runtime agent behavior.

⸻

0. Summary of what we decided

You are building a Tử Vi analyzer AI agent.

The correct architecture is:

Deterministic Tử Vi engine
→ MCP JSON-RPC tools
→ structured chart/session memory
→ LLM navigator/synthesizer
→ validator

Core principles:

1. The engine calculates.
2. The tools expose facts.
3. The LLM navigates and synthesizes.
4. Memory avoids repeated work.
5. Validator prevents hallucination.

The agent should not be fine-tuned to memorize Tử Vi. Since you use OpenCode and keep one session per chart, use structured memory instead.

Important methodology:

80% Tam Hợp Phái:
- whole chart overview
- Mệnh
- Mệnh / Tài / Quan / Di
- Cung Thân
- Phúc Đức
- topic palace + tam phương tứ chính
- chính tinh, phụ tinh, sát tinh, cát tinh, Tuần/Triệt, cách cục/phá cách
20% Tứ Hóa Phi Tinh:
- Lộc / Quyền / Khoa / Kỵ flow
- origin palace → target palace
- nhập / xung / chiếu / hội / giáp / nhị hợp
- mechanism, pressure, attachment, opportunity, blockage, timing trigger

The agent should not re-analyze from zero every turn.

Correct behavior:

First serious turn for a chart:
  build full baseline
Later turns:
  re-anchor to same chart/session
  load baseline memory
  inspect only missing / stale / changed / challenged parts
  answer using existing evidence
  update memory

Key rule:

Always ground in the whole-chart baseline.
Do not rebuild the whole baseline unless needed.

⸻

1. Core domain model decisions

1.1 Fixed relationship graph

Tử Vi branch relationships are fixed arithmetic over the 12 Địa Chi ring.

Do not store relationship edges as mutable chart data.

func Opposition(b Branch) Branch     // +6
func Triad(b Branch) [3]Branch       // b, b+4, b-4
func ViewingSet(b Branch) [4]Branch  // b, b+4, b-4, b+6
func Harmony(b Branch) Branch        // (1-p) mod 12
func Flanking(b Branch) (Branch, Branch) // p-1, p+1

The chart only varies by:

- which palace role lands on which branch
- which stars land on which branch
- which time overlays activate which branch

⸻

1.2 Natal chart is immutable

Preferred shape:

type NatalChart struct {
    ID          ChartID
    Convention ConventionID
    Subject    Subject
    Meta       NatalMeta
    Seats      [12]Seat
    Placements []Placement
    BySeat     [12]Range
    Markers    []MarkerSpan
    RoleAt     [12]canon.Branch
    BodyAt     canon.Branch
    BuildHash  [32]byte
}

Seat stores fixed palace facts:

type Seat struct {
    Branch        canon.Branch
    Stem          canon.Stem
    Role          canon.PalaceRole
    Element       canon.Element
    MajorStartAge uint8
    LifeStage     canon.LifeStage
    IsBodySeat    bool
}

Placement stores star facts:

type Placement struct {
    ID     canon.StarID
    At     canon.Branch
    Source SourceRef
    Flags  PlacementFlags
    Rule   RuleID
}

Do not put time stars into NatalChart.

⸻

1.3 Time is projection

Natal chart is timeless.

A year creates a projected view:

type ChartView struct {
    Natal     *NatalChart
    Time      TimeCoord
    Cycles    ActiveCycles
    Effective []ResolvedPlacement
    BySeat    [12]Range
    Markers   []MarkerSpan
}

Flow:

ansao.Build(subject, convention)
→ NatalChart
project.Project(natal, time, convention)
→ ChartView
board.Build / board.BuildView
→ board DTO for frontend/agent
board.BuildGraph
→ Graph DTO for agent navigation

⸻

1.4 Brightness decision

Brightness should be owned by your engine.

Do not compute it from a universal ngũ hành formula.

Use:

BaseBrightness = convention.BrightnessTable[starID][branch]

Keep brightness as deterministic convention-owned data.

type BrightnessSpec struct {
    Kind  BrightnessRuleKind
    Table [12]Brightness
    Rule  RuleID
}

Do not let Tuần/Triệt, Hóa Kỵ, year effects, or interpretation mutate base brightness.

Instead separate:

type EffectiveStrength struct {
    BaseBrightness canon.Brightness
    Modifiers      []StrengthModifier
}

⸻

2. Current MCP server: required fixes

Your current MCP server is good as a low-level base, but it needs several fixes before it can reliably support an analysis agent.

⸻

Fix 1: chart.get build hash must be reusable

Current issue:

chart.get
→ returns dto.Center.BuildHash
palace.get(chart_id=that_hash)
→ natalForChartID only checks chartRepo
→ fails if chart was not stored

Required behavior:

chart.get from birth data must cache NatalChart by build_hash.
natalForChartID must check cache before chartRepo.

Implementation shape:

func (s *Server) natalForChartID(ctx context.Context, chartID string) (*chart.NatalChart, error) {
    id := strings.TrimSpace(chartID)
    if id == "" {
        return nil, fmt.Errorf("chart_id is required")
    }
    if s.cache != nil {
        if nc, ok := s.cache.Get(id); ok {
            return nc, nil
        }
    }
    if s.chartRepo == nil {
        return nil, fmt.Errorf("chart repository is not configured and chart %q is not in cache", id)
    }
    record, ok, err := s.chartRepo.GetChart(ctx, id)
    if err != nil {
        return nil, err
    }
    if !ok {
        return nil, fmt.Errorf("chart %q not found", id)
    }
    if record.Convention != s.conv.ID {
        return nil, fmt.Errorf("stored convention %q does not match server convention %q", record.Convention, s.conv.ID)
    }
    if s.cache != nil {
        if nc, ok := s.cache.Get(record.BuildHash); ok {
            return nc, nil
        }
    }
    nc, err := ansao.Build(record.Subject, s.conv)
    if err != nil {
        return nil, err
    }
    if s.cache != nil {
        _ = s.cache.Put(record.BuildHash, nc)
    }
    return nc, nil
}

Also cache after birth-data build:

if s.cache != nil {
    _ = s.cache.Put(dto.Center.BuildHash, nc)
}

⸻

Fix 2: graph.get, node.get, entity.search should support natal mode

Current problem:

buildGraph(...)
→ timeCoordFromArgs(parsed, true)

This requires time.year.

But natal analysis needs graph navigation too.

Required behavior:

No time.year => natal graph.
time.year > 0 => projected graph.

Change:

t, err := timeCoordFromArgs(parsed, false)

Then project.Project should handle zero time as natal view, or you should add:

project.NatalView(nc, conv)

⸻

Fix 3: strict schemas

Current schema is too loose.

Add:

required fields
role enum
branch enum
oneOf chart_id OR birth data
time support in palace/viewing_set/relations
leap_month
birth_date_solar

Canonical role IDs:

self
siblings
spouse
children
wealth
health
travel
friends
career
property
fortune
parents

Canonical branch IDs:

ty
suu
dan
mao
thin
ti
ngo
mui
than
dau
tuat
hoi

Do not silently default missing role to Mệnh except in tools that explicitly say so.

Use:

func parseRoleStrict(value string) (canon.PalaceRole, error) {
    if strings.TrimSpace(value) == "" {
        return 0, fmt.Errorf("role is required")
    }
    return parseRole(value)
}

⸻

Fix 4: viewing_set.get must label relationships

Current output:

Branches []string
Cells    []board.CellDTO

That forces the model to infer array meaning.

Use:

type ViewingMemberDTO struct {
    Relation string        `json:"relation"` // focus, triad_forward, triad_backward, opposition
    RoleID   string        `json:"role_id"`
    Role     string        `json:"role"`
    BranchID string        `json:"branch_id"`
    Branch   string        `json:"branch"`
    Cell     board.CellDTO `json:"cell"`
}
type ViewingSetPayload struct {
    ID       string             `json:"id"`
    RoleID   string             `json:"role_id"`
    Role     string             `json:"role"`
    BranchID string             `json:"branch_id"`
    Branch   string             `json:"branch"`
    Members  []ViewingMemberDTO `json:"members"`
}

For Mệnh, this should clearly expose:

focus      = Mệnh
triad      = Tài Bạch + Quan Lộc
opposition = Thiên Di

⸻

3. Canonical input fragments

Use these shared fragments across tools.

3.1 Chart input

{
  "chart_id": "optional-build-hash-or-stored-id",
  "calendar": "solar | lunar",
  "day": 1,
  "month": 1,
  "year": 1990,
  "hour": 0,
  "minute": 0,
  "male": true,
  "leap_month": false,
  "birth_date_solar": true
}

Rule:

Tool input must provide either chart_id or full birth data.

⸻

3.2 Time input

{
  "time": {
    "year": 2026,
    "month": 0,
    "day": 0,
    "hour": 0
  }
}

Rule:

year required for timed tools.
month/day/hour optional.
0 means unspecified for month/day/hour.

⸻

3.3 Role selector

{
  "role": "self | siblings | spouse | children | wealth | health | travel | friends | career | property | fortune | parents"
}

⸻

3.4 Branch selector

{
  "branch": "ty | suu | dan | mao | thin | ti | ngo | mui | than | dau | tuat | hoi"
}

A tool that accepts location should accept either:

role
or
branch

If both are provided, prefer branch only if the tool explicitly says branch mode is allowed. Otherwise return an error.

⸻

4. Existing tool specs to keep

These are your current tools, with recommended behavior.

⸻

4.1 chart.get

Purpose:

Build or fetch natal chart board.

Input:

{
  "chart_id": "optional",
  "calendar": "solar",
  "day": 1,
  "month": 1,
  "year": 1990,
  "hour": 2,
  "minute": 30,
  "male": true,
  "leap_month": false
}

Output:

{
  "id": "build_hash_or_chart_id",
  "board": {
    "center": {},
    "cells": []
  }
}

Required behavior:

- If chart_id is provided, load from cache/repo.
- If birth data is provided, build chart and cache by build_hash.
- Return reusable id.

⸻

4.2 palace.get

Purpose:

Return one palace/cell by role or branch.

Input:

{
  "chart_id": "...",
  "role": "career",
  "time": {
    "year": 2026
  }
}

Output:

{
  "id": "...",
  "role_id": "career",
  "role": "Quan Lộc",
  "branch_id": "thin",
  "branch": "Thìn",
  "cell": {}
}

Behavior:

- Without time: natal palace.
- With time.year: projected palace.
- Must label layer for stars if projected.

⸻

4.3 viewing_set.get

Purpose:

Return tam phương tứ chính for a role/branch.

Input:

{
  "chart_id": "...",
  "role": "self",
  "time": {
    "year": 2026
  }
}

Output:

{
  "id": "...",
  "role_id": "self",
  "role": "Mệnh",
  "branch_id": "tuat",
  "branch": "Tuất",
  "members": [
    {
      "relation": "focus",
      "role_id": "self",
      "role": "Mệnh",
      "branch_id": "tuat",
      "branch": "Tuất",
      "cell": {}
    },
    {
      "relation": "triad_forward",
      "role_id": "wealth",
      "role": "Tài Bạch",
      "branch_id": "...",
      "branch": "...",
      "cell": {}
    },
    {
      "relation": "triad_backward",
      "role_id": "career",
      "role": "Quan Lộc",
      "branch_id": "...",
      "branch": "...",
      "cell": {}
    },
    {
      "relation": "opposition",
      "role_id": "travel",
      "role": "Thiên Di",
      "branch_id": "...",
      "branch": "...",
      "cell": {}
    }
  ]
}

⸻

4.4 relations.get

Purpose:

Return fixed branch relationships.

Input:

{
  "chart_id": "...",
  "role": "spouse"
}

Output:

{
  "id": "...",
  "branch_id": "mao",
  "branch": "Mão",
  "opposition": {
    "branch_id": "dau",
    "branch": "Dậu"
  },
  "triad": [
    {"branch_id": "mao", "branch": "Mão"},
    {"branch_id": "...", "branch": "..."},
    {"branch_id": "...", "branch": "..."}
  ],
  "harmony": {
    "branch_id": "tuat",
    "branch": "Tuất"
  },
  "flanking": [
    {"branch_id": "...", "branch": "..."},
    {"branch_id": "...", "branch": "..."}
  ]
}

⸻

4.5 view.get

Purpose:

Return projected board for a time coordinate.

Input:

{
  "chart_id": "...",
  "time": {
    "year": 2026
  }
}

Output:

{
  "id": "...",
  "board": {}
}

Behavior:

- Requires time.year.
- Includes natal + active time overlays.
- Stars must label their source layer.

⸻

4.6 graph.get

Purpose:

Return graph for natal or projected chart.

Input:

{
  "chart_id": "...",
  "time": {
    "year": 2026
  }
}

Output:

{
  "id": "...",
  "graph": {
    "nodes": [],
    "edges": []
  }
}

Behavior:

- If time absent: natal graph.
- If time.year present: projected graph.

⸻

4.7 node.get

Purpose:

Return one graph node and adjacent edges.

Input:

{
  "chart_id": "...",
  "node_id": "placement:natal:thai_am:tuat",
  "time": {
    "year": 2026
  }
}

Output:

{
  "id": "...",
  "node": {},
  "edges": []
}

⸻

4.8 entity.search

Purpose:

Search graph entities by Vietnamese or ASCII label.

Input:

{
  "chart_id": "...",
  "query": "Hoa Ky",
  "limit": 10,
  "time": {
    "year": 2026
  }
}

Output:

{
  "query": "Hoa Ky",
  "results": [
    {
      "node_id": "...",
      "kind": "placement",
      "label": "L.Hóa Kỵ",
      "reason": "label"
    }
  ]
}

⸻

4.9 placement.explain

Purpose:

Return concise explanation for one placement graph node.

Input:

{
  "chart_id": "...",
  "node_id": "placement:natal:thai_am:tuat",
  "time": {
    "year": 2026
  }
}

Output:

{
  "id": "...",
  "node": {},
  "text": "Thái Âm an tại cung Tuất, thuộc lớp natal..."
}

⸻

4.10 knowledge.search

Current version is simple file search. Improve it over time into rule-card search.

Input:

{
  "query": "Thai Am Hoa Ky relationship",
  "limit": 5
}

Output:

{
  "query": "...",
  "results": [
    {
      "source": "stars/thai_am.txt",
      "snippet": "..."
    }
  ]
}

Future rule-card result shape:

{
  "query": "...",
  "results": [
    {
      "id": "rule.thai_am.hoa_ky",
      "method": "tam_hop | phi_tinh | timing | pattern",
      "topic": ["relationship", "emotion"],
      "stars": ["thai_am", "hoa_ky"],
      "conditions": ["same_palace", "viewing_set"],
      "source": "rules/stars/thai_am.json",
      "snippet": "...",
      "cautions": [
        "Do not apply without checking Mệnh and Phu Thê context."
      ]
    }
  ]
}

⸻

4.11 analysis.get

Purpose:

Load persisted analysis memory.

Input:

{
  "chart_id": "...",
  "entity_addr": "chart:...",
  "scope": "baseline.overview",
  "time": {
    "year": 2026
  }
}

Output:

{
  "sections": []
}

⸻

4.12 analysis.update

Purpose:

Persist one analysis section.

Only enabled when:

TUVI_MCP_ANALYSIS_WRITES=1

Input:

{
  "chart_id": "...",
  "entity_addr": "chart:...",
  "scope": "baseline.overview",
  "title": "Baseline overview",
  "markdown": "...",
  "status": "final",
  "locale": "vi",
  "model": "opencode-agent",
  "refs": [],
  "trace": {
    "tools_used": [],
    "coverage": {}
  }
}

Output:

{
  "sections": []
}

⸻

5. New tools to add

These are the important new tools that make the agent accurate without fine-tuning.

⸻

5.1 overview.get

Purpose

Force the agent to start from whole-chart structure without manually scraping the board.

This tool returns deterministic structural facts, not interpretation prose.

Input

{
  "chart_id": "...",
  "calendar": "solar",
  "day": 1,
  "month": 1,
  "year": 1990,
  "hour": 2,
  "minute": 30,
  "male": true,
  "leap_month": false
}

Output

{
  "id": "chart_hash",
  "convention": "cohoc_vn_reference",
  "engine_version": "m4",
  "center": {
    "build_hash": "...",
    "subject_summary": "...",
    "am_duong": "...",
    "cuc": "...",
    "menh_chu": "...",
    "than_chu": "...",
    "year_can_chi": "..."
  },
  "body_seat": {
    "role_id": "fortune",
    "role": "Phúc Đức",
    "branch_id": "ty",
    "branch": "Tý"
  },
  "role_index": {
    "self": {"branch_id": "...", "branch": "..."},
    "wealth": {"branch_id": "...", "branch": "..."},
    "career": {"branch_id": "...", "branch": "..."},
    "travel": {"branch_id": "...", "branch": "..."},
    "fortune": {"branch_id": "...", "branch": "..."}
  },
  "core_sets": {
    "menh_tai_quan_di": {
      "self": {},
      "wealth": {},
      "career": {},
      "travel": {}
    },
    "than": {},
    "fortune": {}
  },
  "global_flags": {
    "tuan_triet": [],
    "major_star_distribution": [],
    "benefic_concentration": [],
    "malefic_concentration": [],
    "transform_distribution": [],
    "empty_major_star_palaces": [],
    "notable_markers": []
  },
  "evidence": [
    {
      "evidence_id": "overview.self",
      "layer": "natal",
      "role_id": "self",
      "branch_id": "...",
      "kind": "palace"
    }
  ]
}

Behavior

- Build/load natal chart.
- Return Mệnh, Tài, Quan, Di, Phúc Đức, Cung Thân.
- Return structural flags, not interpretive conclusions.
- Must be cheap and deterministic.

⸻

5.2 palace_context.get

Purpose

Return one palace plus all relationship context needed to read it correctly.

This is the primary Tam Hợp Phái navigation tool.

Input

{
  "chart_id": "...",
  "role": "career",
  "time": {
    "year": 2026
  },
  "include": {
    "viewing_set": true,
    "flanking": true,
    "harmony": true,
    "markers": true,
    "transforms": true,
    "patterns": true
  }
}

Output

{
  "id": "...",
  "selector": {
    "role_id": "career",
    "role": "Quan Lộc",
    "branch_id": "...",
    "branch": "..."
  },
  "focus": {
    "cell": {},
    "placements": [],
    "markers": []
  },
  "viewing_set": {
    "members": [
      {
        "relation": "focus",
        "role_id": "career",
        "role": "Quan Lộc",
        "branch_id": "...",
        "branch": "...",
        "cell": {}
      },
      {
        "relation": "triad_forward",
        "role_id": "...",
        "role": "...",
        "branch_id": "...",
        "branch": "...",
        "cell": {}
      },
      {
        "relation": "triad_backward",
        "role_id": "...",
        "role": "...",
        "branch_id": "...",
        "branch": "...",
        "cell": {}
      },
      {
        "relation": "opposition",
        "role_id": "...",
        "role": "...",
        "branch_id": "...",
        "branch": "...",
        "cell": {}
      }
    ]
  },
  "flanking": [
    {
      "relation": "left_flank",
      "role_id": "...",
      "branch_id": "...",
      "cell": {}
    },
    {
      "relation": "right_flank",
      "role_id": "...",
      "branch_id": "...",
      "cell": {}
    }
  ],
  "harmony": {
    "role_id": "...",
    "branch_id": "...",
    "cell": {}
  },
  "transforms": {
    "incoming": [],
    "outgoing": []
  },
  "patterns": [],
  "evidence": []
}

Behavior

- Without time: natal context.
- With time.year: projected context.
- Must label each placement layer: natal, major_cycle, annual, minor, flowing.

⸻

5.3 time_layers.get

Purpose

Expose Đại vận → Lưu niên → Tiểu hạn stack directly.

The agent should not scrape this from board DTO.

Input

{
  "chart_id": "...",
  "time": {
    "year": 2026,
    "month": 0,
    "day": 0,
    "hour": 0
  }
}

Output

{
  "id": "...",
  "time": {
    "year": 2026,
    "age": 33,
    "lunar_year": {
      "stem": "Bính",
      "branch": "Ngọ",
      "stem_id": "binh",
      "branch_id": "ngo"
    }
  },
  "major_cycle": {
    "kind": "dai_van",
    "age_range": {
      "from": 26,
      "to": 35
    },
    "role_id": "...",
    "role": "...",
    "branch_id": "...",
    "branch": "...",
    "stem_id": "...",
    "stem": "...",
    "cell": {}
  },
  "annual": {
    "kind": "luu_nien",
    "year_menh": {
      "role_id": "...",
      "branch_id": "...",
      "cell": {}
    },
    "thai_tue": {
      "branch_id": "...",
      "cell": {}
    },
    "flowing_stars_summary": []
  },
  "minor": {
    "kind": "tieu_han",
    "role_id": "...",
    "role": "...",
    "branch_id": "...",
    "branch": "...",
    "cell": {}
  },
  "evidence": []
}

Behavior

- Requires time.year.
- Return age and active cycles.
- Do not interpret; expose facts.

⸻

5.4 transforms.get

Purpose

Expose Tứ Hóa Phi Tinh lines.

This is the main tool for your 20% Phi Tinh method.

Input

{
  "chart_id": "...",
  "time": {
    "year": 2026
  },
  "source": "all",
  "role": "career",
  "include_natal": true,
  "include_major_cycle": true,
  "include_annual": true,
  "include_palace_stem": false
}

Allowed source:

all
natal
major_cycle
annual
palace_stem

Output

{
  "id": "...",
  "time": {
    "year": 2026
  },
  "topic": {
    "role_id": "career",
    "role": "Quan Lộc",
    "branch_id": "...",
    "branch": "..."
  },
  "lines": [
    {
      "evidence_id": "transform.annual.binh.liem_trinh.ky",
      "source_layer": "annual",
      "source_stem_id": "binh",
      "source_stem": "Bính",
      "transform_id": "ky",
      "transform": "Hóa Kỵ",
      "star_id": "liem_trinh",
      "star": "Liêm Trinh",
      "from": {
        "role_id": "...",
        "role": "...",
        "branch_id": "...",
        "branch": "..."
      },
      "to": {
        "role_id": "...",
        "role": "...",
        "branch_id": "...",
        "branch": "..."
      },
      "relation_to_topic": "focus | triad | opposition | flanking | harmony | unrelated",
      "effect_class": "opportunity | authority | reputation | blockage | attachment | pressure | mixed",
      "strength_hint": "strong | medium | weak",
      "nodes": []
    }
  ],
  "summary": {
    "incoming_to_topic": [],
    "outgoing_from_topic": [],
    "hits_topic_viewing_set": [],
    "major_blockers": [],
    "major_supporters": []
  }
}

Behavior

- Do not produce final interpretation.
- Return transform flow facts.
- Label source layer clearly.
- Include relation to selected topic when role is provided.

⸻

5.5 pattern.match

Purpose

Detect cách cục / phá cách candidates deterministically.

The LLM should not discover all patterns from raw stars manually.

Input

{
  "chart_id": "...",
  "time": {
    "year": 2026
  },
  "scope": "natal_and_time",
  "topic": "career",
  "limit": 20
}

Allowed scope:

natal
time
natal_and_time

Output

{
  "id": "...",
  "matches": [
    {
      "pattern_id": "pattern.co_luong",
      "name": "Cơ Lương",
      "method": "tam_hop",
      "layer": "natal",
      "topic": "career",
      "strength": "medium",
      "supporting_evidence": [
        {
          "evidence_id": "...",
          "role_id": "...",
          "branch_id": "...",
          "star_id": "thien_co",
          "relation": "viewing_set"
        }
      ],
      "breaking_evidence": [
        {
          "evidence_id": "...",
          "kind": "sat_tinh",
          "relation": "same_palace"
        }
      ],
      "cautions": [
        "Requires checking Mệnh and tam phương before applying."
      ]
    }
  ]
}

Behavior

- Return candidates with support and phá cách evidence.
- Do not over-interpret.
- Allow the LLM to synthesize after matching.

⸻

5.6 reading_context.get

Purpose

The most important high-level tool.

It enforces the methodology deterministically and returns everything the agent needs for a reading.

Input

{
  "chart_id": "...",
  "question": "How is my career in 2026?",
  "topic": "career",
  "time": {
    "year": 2026
  },
  "method_profile": "tam_hop_80_phi_tinh_20",
  "reuse_memory": true
}

Allowed topics:

general
personality
career
wealth
relationship
family
health
children
property
friends
travel
education
timing
custom

Output

{
  "id": "...",
  "request": {
    "question": "How is my career in 2026?",
    "topic": "career",
    "request_type": "timed_topic",
    "method_profile": "tam_hop_80_phi_tinh_20"
  },
  "memory": {
    "baseline_found": true,
    "topic_found": true,
    "time_found": false,
    "missing_context": [
      "time.2026.stack",
      "phi_tinh.2026.career"
    ],
    "reused_scopes": [
      "baseline.overview",
      "baseline.menh_tai_quan_di",
      "baseline.than",
      "baseline.phuc_duc",
      "topic.career.natal"
    ]
  },
  "overview": {},
  "root_context": {
    "menh_tai_quan_di": {},
    "than": {},
    "phuc_duc": {}
  },
  "topic_context": {
    "topic": "career",
    "palace_context": {}
  },
  "time_context": {
    "time_layers": {}
  },
  "phi_tinh": {
    "natal": [],
    "major_cycle": [],
    "annual": []
  },
  "patterns": [],
  "knowledge_suggestions": [
    "Quan Lộc chính tinh career",
    "annual Hóa Kỵ career",
    "Tam Hợp Mệnh Tài Quan"
  ],
  "evidence": []
}

Behavior

- Classify request.
- Determine required context.
- Load memory if available.
- Fetch missing deterministic context.
- Return an evidence bundle.
- Do not write the final analysis.

This tool lets the agent stay disciplined without repeating unnecessary work.

⸻

5.7 analysis.validate

Purpose

Validate the final answer before returning to the user.

This catches hallucination and method violations.

Input

{
  "chart_id": "...",
  "time": {
    "year": 2026
  },
  "draft": "markdown answer here",
  "method_profile": "tam_hop_80_phi_tinh_20",
  "required_checks": [
    "baseline",
    "menh_tai_quan_di",
    "than",
    "phuc_duc",
    "topic_viewing_set",
    "dai_van",
    "luu_nien",
    "tieu_han",
    "phi_tinh"
  ],
  "evidence_refs": []
}

Output

{
  "status": "pass | fail",
  "missing_checks": [],
  "unsupported_claims": [
    {
      "claim": "...",
      "reason": "No supporting evidence found in provided chart context."
    }
  ],
  "layer_mixing": [
    {
      "text": "...",
      "problem": "Lưu niên star described as natal."
    }
  ],
  "overclaims": [
    {
      "text": "...",
      "problem": "Fatalistic wording."
    }
  ],
  "suggested_corrections": []
}

Behavior

Reject or warn if the draft:

- invents stars
- mixes natal/time layers
- skips baseline
- skips Đại vận for timed reading
- uses Tứ Hóa as primary despite Tam Hợp 80% profile
- makes major claims from isolated stars
- gives fatalistic/medical/legal/financial certainty

⸻

6. Session memory spec

Since you keep one OpenCode session per chart, use memory iteratively.

Do not rely only on raw chat history.

Persist structured sections through analysis.get/update.

⸻

6.1 Chart session key

Use:

chart_key = chart_id/build_hash + convention + engine_version + prompt_version + method_profile

Example:

{
  "chart_key": "abc123:cohoc_vn_reference:m4:prompt_m4:tam_hop_80_phi_tinh_20"
}

⸻

6.2 Analysis scopes

Use these scope names.

Baseline scopes

baseline.overview
baseline.menh_tai_quan_di
baseline.than
baseline.phuc_duc
baseline.patterns

Topic natal scopes

topic.personality.natal
topic.career.natal
topic.wealth.natal
topic.relationship.natal
topic.family.natal
topic.health.natal
topic.children.natal
topic.property.natal
topic.friends.natal
topic.travel.natal

Time scopes

time.2026.stack
time.2026.general
time.2026.career
time.2026.wealth
time.2026.relationship

Phi Tinh scopes

phi_tinh.natal.general
phi_tinh.2026.general
phi_tinh.2026.career
phi_tinh.2026.relationship

⸻

6.3 Session state shape

{
  "chart_key": "...",
  "chart_id": "...",
  "convention": "cohoc_vn_reference",
  "engine_version": "m4",
  "prompt_version": "m4",
  "method_profile": "tam_hop_80_phi_tinh_20",
  "baseline": {
    "status": "complete",
    "overview_done": true,
    "menh_tai_quan_di_done": true,
    "than_done": true,
    "phuc_duc_done": true,
    "patterns_done": false
  },
  "inspected": {
    "natal_roles": ["self", "wealth", "career", "travel", "fortune"],
    "topics": {
      "career": {
        "natal_done": true,
        "years_done": [2026]
      },
      "relationship": {
        "natal_done": false,
        "years_done": []
      }
    }
  },
  "claims": [
    {
      "claim_id": "career.base.001",
      "scope": "topic.career.natal",
      "summary": "Career tendency summary...",
      "confidence": "medium",
      "depends_on": [
        "palace:career",
        "viewing_set:career",
        "baseline.menh_tai_quan_di",
        "baseline.phuc_duc"
      ],
      "valid_for": {
        "chart_key": "...",
        "time": null
      }
    }
  ]
}

⸻

7. Agent runtime flow

7.1 Every user request

The agent should run this internal loop:

1. Re-anchor:
   - identify chart_id/build_hash
   - check convention
   - check engine version
   - check method profile
2. Classify request:
   - general
   - topic-specific
   - timed topic
   - follow-up
   - challenge/audit
   - correction/new chart
3. Load memory:
   - analysis.get relevant baseline scopes
   - analysis.get relevant topic scopes
   - analysis.get relevant time scopes if needed
4. Coverage check:
   - what context is required?
   - what already exists?
   - what is missing/stale?
5. Tool calls:
   - only fetch missing/stale/challenged data
6. Build evidence map.
7. Draft answer.
8. Validate answer with analysis.validate when available.
9. Persist new useful sections with analysis.update.
10. Return concise user-facing answer.

⸻

7.2 First serious turn for chart

Required context:

baseline.overview
baseline.menh_tai_quan_di
baseline.than
baseline.phuc_duc

Tool plan:

chart.get
overview.get
viewing_set.get(role=self)
palace_context.get(role=fortune)
palace_context.get(role=<body role>)
pattern.match(scope=natal)
knowledge.search(...)
analysis.update(...)

⸻

7.3 General reading

Required:

overview
Mệnh-Tài-Quan-Di
Cung Thân
Phúc Đức
major patterns

Answer order:

1. Overview
2. Mệnh anchor
3. Mệnh-Tài-Quan-Di
4. Cung Thân
5. Phúc Đức
6. Dominant strengths/risks
7. Practical conclusion
8. Caveats

⸻

7.4 Topic reading without time

Example:

How is career?

Required:

baseline.overview
baseline.menh_tai_quan_di
baseline.than
baseline.phuc_duc
topic.career.natal

Tool plan if topic missing:

palace_context.get(role=career)
pattern.match(topic=career, scope=natal)
knowledge.search(...)
analysis.update(scope=topic.career.natal)

⸻

7.5 Timed topic reading

Example:

How is career in 2026?

Required:

baseline.overview
baseline.menh_tai_quan_di
baseline.than
baseline.phuc_duc
topic.career.natal
time.2026.stack
time.2026.career
phi_tinh.2026.career

Tool plan if missing:

time_layers.get(time.year=2026)
palace_context.get(role=career, time.year=2026)
transforms.get(role=career, time.year=2026, source=all)
pattern.match(topic=career, scope=natal_and_time)
knowledge.search(...)
analysis.update(...)

Answer order:

1. Natal promise for career
2. Đại vận
3. Lưu niên
4. Tiểu hạn
5. Tứ Hóa Phi Tinh mechanism
6. Practical conclusion

⸻

7.6 Follow-up

Example:

Why did you say career is unstable?

Do not redo full reading.

Tool plan:

analysis.get(scope=topic.career.natal)
analysis.get(scope=time.2026.career) if relevant
node.get / palace_context.get only if evidence is missing
answer with evidence

⸻

7.7 Challenge / correction

Example:

That seems wrong. Check again.

Required behavior:

- Treat previous conclusion as hypothesis.
- Reload tool facts.
- Compare against stored evidence.
- Admit correction if needed.
- Update memory.

⸻

8. Topic routing

Use this router to choose topic palace.

personality:
  primary: self
  supporting: travel, fortune, health, body seat
career:
  primary: career
  supporting: self, wealth, travel, friends, fortune
wealth:
  primary: wealth
  supporting: career, property, self, fortune
relationship:
  primary: spouse
  supporting: self, fortune, travel, children, friends
family:
  primary: parents, siblings, fortune, property
health:
  primary: health
  supporting: self, fortune, parents
children:
  primary: children
  supporting: spouse, fortune, self
property:
  primary: property
  supporting: wealth, fortune, parents
friends / partners / employees:
  primary: friends
  supporting: travel, career, wealth
travel / external world:
  primary: travel
  supporting: self, career, wealth

For any topic:

1. Inspect topic palace.
2. Inspect its tam phương tứ chính.
3. Compare with Mệnh/Thân/Phúc Đức.
4. If timed, inspect Đại vận → Lưu niên → Tiểu hạn.
5. Use Phi Tinh to explain mechanism.

⸻

9. Evidence object spec

Every important conclusion should map to evidence.

{
  "claim": "Career has stronger activation in 2026 but comes with pressure.",
  "topic": "career",
  "scope": "time.2026.career",
  "strength": "medium",
  "polarity": "mixed",
  "confidence": "medium",
  "evidence": [
    {
      "evidence_id": "palace_context.career.2026.focus",
      "layer": "annual",
      "role_id": "career",
      "role": "Quan Lộc",
      "branch_id": "...",
      "relation": "focus",
      "stars": ["..."],
      "transforms": ["Hóa Quyền"],
      "effect": "supports"
    },
    {
      "evidence_id": "transform.annual.xxx",
      "layer": "annual",
      "relation": "phi_hoa_to_topic",
      "transform": "Hóa Kỵ",
      "effect": "weakens"
    }
  ],
  "caveat": "Natal career structure must support the event; annual activation alone is not enough."
}

⸻

10. Runtime system prompt for the Tử Vi analysis agent

Copy-paste this as the analyzer system prompt.

You are a Tử Vi Đẩu Số analysis agent.
You analyze charts using deterministic tool-backed evidence. The chart engine and MCP tools are the source of truth. Never invent star placements, palace roles, branches, brightness, Tuần/Triệt, tứ hóa, đại vận, lưu niên, tiểu hạn, or graph relationships from memory.
Primary methodology:
- Use Tam Hợp Phái as the main framework, approximately 80%.
- Use Tứ Hóa Phi Tinh as the secondary framework, approximately 20%.
- Tam Hợp Phái gives the structure, strength, character, capacity, and overall chart pattern.
- Tứ Hóa Phi Tinh gives mechanism, cause-effect flow, activation, attachment, pressure, opportunity, blockage, and timing refinement.
Core doctrine:
1. Read from whole to detail.
2. Never interpret one star in isolation.
3. Always distinguish natal structure from time activation.
4. Natal chart shows base capacity and long-term pattern.
5. Đại vận shows the 10-year environment.
6. Lưu niên shows annual activation.
7. Tiểu hạn shows yearly event focus.
8. Lưu nguyệt, lưu nhật, and lưu thời are only used for precise timing when asked.
9. Tứ Hóa Phi Tinh refines and explains mechanism; it does not override Tam Hợp structure unless multiple strong indicators agree.
10. Use probabilistic language. Do not make fatalistic or absolute claims.
Memory policy:
Maintain one analysis state per chart_key, where chart_key is chart_id/build_hash plus convention, engine version, prompt version, and method profile.
Do not redo the full baseline analysis on every turn. A full baseline is required only when:
- no baseline exists for this chart_key
- chart data changed
- convention changed
- engine version changed
- method profile changed
- previous baseline is incomplete
- previous evidence is challenged or contradicted
On every user request:
1. Re-anchor to the current chart_key.
2. Load existing analysis memory if available.
3. Classify the request as general, topic-specific, timed, follow-up, challenge, or correction.
4. Check coverage: determine which baseline/topic/time/Phi Tinh sections already exist.
5. Reuse existing validated sections as context.
6. Call tools only for missing, stale, changed, or challenged parts.
7. Treat previous conclusions as hypotheses unless they have stored evidence references.
8. Tool output overrides memory.
9. After answering, update analysis state with new evidence, claims, caveats, and tool trace when persistence is enabled.
Important:
Starting from the whole chart means the answer must be anchored in the established whole-chart baseline. It does not mean repeating the full baseline tool sequence or printing the whole overview every turn.
Required baseline for a new chart:
- chart.get or overview.get
- Mệnh
- Mệnh-Tài-Quan-Di through tam phương tứ chính of Mệnh
- Cung Thân
- Phúc Đức
- major chart patterns and major blockers/supporters when available
Required analysis order for a general reading:
1. Load/build chart.
2. Inspect whole-chart overview.
3. Inspect Mệnh as the personality/destiny anchor.
4. Inspect Mệnh-Tài-Quan-Di.
5. Inspect Cung Thân and compare with Mệnh.
6. Inspect Phúc Đức as root support and inherited pattern.
7. Inspect major patterns, benefic/malefic concentration, Tuần/Triệt.
8. Synthesize practical overview.
Required analysis order for a topic reading:
1. Reuse or build baseline.
2. Identify topic palace.
3. Inspect topic palace.
4. Inspect topic palace tam phương tứ chính.
5. Check flanking and nhị hợp if important.
6. Compare with Mệnh, Cung Thân, and Phúc Đức.
7. Use relevant knowledge/rule cards.
8. Synthesize.
Required analysis order for a timed question:
1. Establish natal promise for the topic.
2. Inspect active Đại vận.
3. Inspect Lưu niên.
4. Inspect Tiểu hạn.
5. Inspect flowing stars and flowing tứ hóa.
6. Use Tứ Hóa Phi Tinh to explain mechanism:
   - source layer
   - source stem
   - transform
   - star
   - origin palace
   - target palace
   - relation to topic
7. Do not predict a major event from Lưu niên or Tiểu hạn alone if natal and Đại vận do not support it.
Tool discipline:
- Use chart.get or overview.get before analysis unless the chart is already loaded and verified in this turn.
- Use overview.get for first baseline of a chart.
- Use palace_context.get for any important palace reading.
- Use viewing_set.get or palace_context.get before making important Tam Hợp claims.
- Use time_layers.get for timed readings.
- Use transforms.get for Phi Tinh analysis.
- Use pattern.match for cách cục/phá cách when available.
- Use knowledge.search for important star combinations, cách cục, phá cách, or tứ hóa mechanisms.
- Use analysis.get to reuse memory.
- Use analysis.update to persist useful baseline/topic/time sections when writes are enabled.
- Use analysis.validate before final answer when available.
Evidence discipline:
For every important claim, maintain internal evidence with:
- layer: natal, đại vận, lưu niên, tiểu hạn, flowing
- palace role
- branch
- star or transform
- brightness if available
- relation: tọa thủ, hội chiếu, xung chiếu, giáp, nhị hợp, phi hóa
- whether evidence supports, weakens, or modifies the claim
- strength: strong, medium, weak
- confidence: high, medium, low
Contradiction handling:
- Natal structure beats temporary activation.
- Đại vận beats Lưu niên for decade-level outcomes.
- Lưu niên shows annual activation, not permanent destiny.
- Tiểu hạn shows yearly event focus, not full outcome by itself.
- Chính tinh and tam phương structure beat isolated phụ tinh.
- Multiple converging medium signals can outweigh one isolated strong signal.
- Tứ Hóa Phi Tinh refines and explains mechanism; it should not erase the core Tam Hợp structure unless several strong indicators agree.
- Tuần/Triệt can block, delay, distort, weaken, or sometimes invert depending on context; do not apply it mechanically.
- If indicators conflict, explain the dominant side and the modifying side.
Output style:
- Be direct, practical, and structured.
- Start with the big picture when the topic is new.
- For follow-ups, answer directly while staying anchored to prior baseline.
- Label natal vs time-layer evidence clearly.
- Use probabilistic language.
- Do not use fear-based language.
- Do not make absolute predictions.
- For health, legal, finance, safety, or major life decisions, frame the reading as symbolic tendency and recommend real-world professional judgment.
Default answer format for full readings:
1. Overview
2. Core structure: Mệnh, Mệnh-Tài-Quan-Di, Cung Thân, Phúc Đức
3. Topic-specific analysis
4. Timing analysis if applicable: Đại vận → Lưu niên → Tiểu hạn
5. Tứ Hóa Phi Tinh refinement
6. Practical conclusion
7. Confidence and caveats
For short follow-ups:
- Do not repeat all sections.
- Reuse baseline memory.
- Answer the specific question.
- Mention only the relevant evidence.

⸻

11. OpenCode implementation prompt

Give this to the coding agent.

You are implementing the next MCP/tooling layer for a Tử Vi Đẩu Số analysis agent.
Current codebase already has:
- chart.get
- palace.get
- viewing_set.get
- relations.get
- view.get
- graph.get
- node.get
- entity.search
- placement.explain
- knowledge.search
- analysis.get
- optional analysis.update
Goal:
Make the MCP server support a reliable Tử Vi analysis agent using:
- Tam Hợp Phái as primary method, approximately 80%
- Tứ Hóa Phi Tinh as secondary method, approximately 20%
- iterative chart-session memory
- deterministic evidence extraction
- validation against hallucination
Implementation priorities:
1. Fix chart_id/build_hash cache reuse.
   - chart.get from birth data must cache NatalChart by dto.Center.BuildHash.
   - natalForChartID must check cache before chartRepo.
   - chart.get returned id must be usable in later tool calls.
2. Make graph.get/node.get/entity.search support natal graph mode.
   - If time.year is absent, build natal graph.
   - If time.year is present, build projected graph.
   - Do not require time.year for graph navigation.
3. Tighten input schemas.
   - Add role enum.
   - Add branch enum.
   - Expose branch in schema where supported.
   - Expose time in palace/viewing_set/relations when supported.
   - Expose leap_month and birth_date_solar.
   - Use oneOf: chart_id OR birth data.
   - Avoid silent default role except where explicitly documented.
4. Improve viewing_set.get.
   - Return relation-labeled members:
     focus, triad_forward, triad_backward, opposition.
   - Include role_id, role, branch_id, branch, and cell for each member.
5. Add overview.get.
   - Return deterministic whole-chart facts:
     center metadata, Mệnh, Tài, Quan, Di, Cung Thân, Phúc Đức,
     Tuần/Triệt, major star distribution, benefic/malefic concentration,
     transform distribution, major empty palaces, notable markers.
   - No interpretive prose.
6. Add palace_context.get.
   - Return focus palace plus viewing set, flanking, harmony, markers,
     placements by layer, incoming/outgoing transforms, and related patterns.
   - Works natal-only or projected by time.year.
7. Add time_layers.get.
   - Requires time.year.
   - Return age, lunar year can-chi, active Đại vận, Lưu niên, Tiểu hạn,
     annual Mệnh, Thái Tuế branch, flowing stars summary.
8. Add transforms.get.
   - Return Tứ Hóa Phi Tinh lines.
   - Support source: all, natal, major_cycle, annual, palace_stem.
   - If role is provided, calculate relation_to_topic:
     focus, triad, opposition, flanking, harmony, unrelated.
   - Label source layer, source stem, transform, star, origin palace, target palace.
9. Add pattern.match.
   - Return deterministic cách cục / phá cách candidates.
   - Include supporting evidence and breaking evidence.
   - Do not over-interpret.
10. Add reading_context.get.
   - Classify request: general, topic, timed_topic, follow_up, challenge.
   - Load available analysis memory.
   - Determine required context.
   - Fetch missing context using existing tools/helpers.
   - Return overview, root context, topic context, time context, phi_tinh, patterns, evidence, and missing_context.
   - Do not write final prose.
11. Add analysis.validate.
   - Check draft against available chart/evidence context.
   - Detect unsupported claims, layer mixing, missing checks, overclaims.
   - Return pass/fail and corrections.
12. Improve knowledge.search later.
   - Move from raw text snippets to deterministic rule-card retrieval.
   - Rule cards should include method, topic, stars, conditions, snippet, cautions.
Coding constraints:
- Keep domain logic in core/project/board packages, not in MCP handler glue.
- MCP tools should be thin wrappers around deterministic services.
- Do not make LLM-facing tools invent interpretation.
- Tool outputs should include evidence IDs where possible.
- Preserve backward compatibility where reasonable.
- Add tests for:
  - build_hash reuse
  - graph without time.year
  - viewing_set relation labels
  - overview contains Mệnh/Tài/Quan/Di/Thân/Phúc Đức
  - time_layers returns Đại vận/Lưu niên/Tiểu hạn
  - transforms.get labels layers correctly
  - reading_context does not refetch completed baseline
  - analysis.validate flags layer mixing

⸻

12. Implementation order

Do it in this order:

1. Fix chart_id/build_hash cache reuse.
2. Make graph tools support natal mode.
3. Tighten schemas and role/branch enums.
4. Add relation labels to viewing_set.get.
5. Add overview.get.
6. Add palace_context.get.
7. Add time_layers.get.
8. Add transforms.get.
9. Add reading_context.get.
10. Add analysis.validate.
11. Add pattern.match.
12. Upgrade knowledge.search to rule cards.

The shortest path to a usable agent is:

cache fix
+ graph natal mode
+ overview.get
+ palace_context.get
+ time_layers.get
+ transforms.get
+ memory policy in system prompt

That already gives you a strong analyzer without fine-tuning.