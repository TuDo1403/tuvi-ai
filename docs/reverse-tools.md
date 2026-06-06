Đúng. Đây là mảnh còn thiếu rất quan trọng.

Hiện tool flow của bạn chủ yếu là forward lookup:

chart + year → view
chart + role → palace context
chart + year + role → analysis context

Nhưng câu hỏi kiểu:

“Khi nào dễ đổi việc?”
“Năm nào dễ có tình cảm?”
“Đại vận nào kích hoạt cung Tài?”
“Năm nào Hóa Kỵ bay vào Phu Thê?”
“Giai đoạn nào có tổ hợp lưu sao xấu vào Tật Ách?”

cần reverse search:

chart + condition/query + time range → candidate periods

Không nên để agent tự loop từng năm bằng view.get. Phải có một time query engine riêng.

⸻

1. Ý tưởng kiến trúc

Thêm một tầng mới:

project.Project(chart, time)
→ extract deterministic facts
→ build time index
→ query index with predicates
→ return candidate periods + evidence

Tức là thay vì agent hỏi:

view.get 2026
view.get 2027
view.get 2028
...

thì agent hỏi:

timeline.search:
  tìm các năm 2026-2050 có annual Hóa Quyền/Hóa Lộc kích hoạt Quan Lộc

Tool trả về:

2028 score 82
2032 score 74
2035 score 68
...

kèm evidence rõ ràng.

⸻

2. Core concept: temporal fact index

Mỗi đại vận / năm / tháng được biến thành một tập Fact.

Ví dụ một năm 2026 có thể sinh ra facts:

[
  {
    "kind": "cycle",
    "layer": "major_cycle",
    "role_id": "career",
    "branch_id": "thin"
  },
  {
    "kind": "placement",
    "layer": "annual",
    "star_id": "thai_tue",
    "role_id": "career",
    "branch_id": "thin"
  },
  {
    "kind": "transform",
    "source_layer": "annual",
    "transform_id": "ky",
    "star_id": "liem_trinh",
    "from_role_id": "wealth",
    "to_role_id": "spouse",
    "relation_to_topic": "opposition"
  },
  {
    "kind": "pattern",
    "pattern_id": "pattern.co_luong",
    "layer": "annual",
    "relation_to_topic": "viewing_set"
  }
]

Sau đó reverse search chỉ là:

scan facts over time range
→ match predicates
→ rank periods
→ return evidence

Đây là scalable vì bạn không cần hardcode từng câu hỏi.

⸻

3. Bộ tool nên thêm

Tôi đề xuất thêm nhóm tool timeline.*.

Minimum viable set:

timeline.search          // reverse search chính
timeline.match.get       // lấy detail một match
timeline.period.get      // lấy full context của một giai đoạn cụ thể
timeline.compare         // so sánh nhiều năm/giai đoạn
event.search             // search theo template sự kiện cao cấp
timeline.index.ensure    // optional cache/index builder

Trong đó quan trọng nhất là:

timeline.search

⸻

4. timeline.search

Purpose

Tìm ngược theo thời gian.

Dùng cho câu hỏi:

- Khi nào?
- Năm nào?
- Đại vận nào?
- Giai đoạn nào?
- Quá khứ năm nào ứng?
- Tương lai năm nào dễ xảy ra?

Input

{
  "chart_id": "abc123",
  "range": {
    "mode": "age",
    "from_age": 18,
    "to_age": 80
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
  "strategy": {
    "mode": "coarse_to_fine",
    "coarse_grain": "major_cycle",
    "fine_grain": "year"
  },
  "return": {
    "limit": 10,
    "include_evidence": true,
    "include_scores": true,
    "group_by": "major_cycle"
  }
}

⸻

range

Support nhiều kiểu range:

{
  "mode": "age",
  "from_age": 20,
  "to_age": 60
}
{
  "mode": "year",
  "from_year": 2026,
  "to_year": 2050
}
{
  "mode": "relative",
  "anchor_year": 2026,
  "direction": "future",
  "years": 20
}
{
  "mode": "lifetime"
}

Default hợp lý:

future question:
  current year → current year + 30
past question:
  birth year → current year
general “khi nào”:
  age 15 → age 80
lifetime:
  age 0 → age 120

Nhưng nên để client/agent truyền range rõ ràng nếu có thể.

⸻

grain

major_cycle
year
month
day
hour

M1 nên support:

major_cycle
year

Month/day/hour để sau.

⸻

5. Query DSL

Không nên để tool nhận raw natural language như:

{"query": "năm nào tốt cho sự nghiệp"}

Cái đó quá mơ hồ.

Agent có thể hiểu câu hỏi người dùng, sau đó compile thành structured query.

Dạng chuẩn:

{
  "must": [],
  "should": [],
  "must_not": [],
  "minimum_should_match": 1
}

must

Điều kiện bắt buộc.

should

Điều kiện cộng điểm.

must_not

Điều kiện loại trừ.

Ví dụ:

{
  "must": [
    {
      "id": "annual_transform_hits_career",
      "kind": "transform",
      "source_layer": "annual",
      "transform_id": "quyen",
      "to": {
        "scope": {"role": "career"},
        "relations": ["focus", "viewing_set"]
      },
      "weight": 30
    }
  ],
  "should": [
    {
      "id": "annual_loc_hits_career",
      "kind": "transform",
      "source_layer": "annual",
      "transform_id": "loc",
      "to": {
        "scope": {"role": "career"},
        "relations": ["focus", "viewing_set"]
      },
      "weight": 25
    }
  ],
  "must_not": [
    {
      "id": "annual_ky_direct_career",
      "kind": "transform",
      "source_layer": "annual",
      "transform_id": "ky",
      "to": {
        "scope": {"role": "career"},
        "relations": ["focus"]
      },
      "weight": -30
    }
  ],
  "minimum_should_match": 1
}

⸻

6. Criterion types

Đây là phần quan trọng nhất.

Một query cần support các criterion sau.

⸻

6.1 placement

Tìm sao nằm ở đâu đó.

{
  "id": "annual_thai_tue_hits_career",
  "kind": "placement",
  "layer": "annual",
  "star_id": "thai_tue",
  "where": {
    "scope": {"role": "career"},
    "relations": ["focus", "viewing_set"]
  },
  "weight": 20
}

Ý nghĩa:

Tìm năm nào Lưu Thái Tuế nằm tại cung Quan Lộc hoặc tam phương tứ chính của Quan Lộc.

⸻

6.2 combo

Tìm tổ hợp sao.

{
  "id": "annual_thai_tue_tang_mon_combo",
  "kind": "combo",
  "layer": "annual",
  "stars": ["thai_tue", "tang_mon"],
  "mode": "same_viewing_set",
  "where": {
    "scope": {"role": "health"},
    "relations": ["focus", "viewing_set"]
  },
  "weight": 35
}

mode nên support:

same_palace
same_branch
same_viewing_set
same_triad
same_opposition_axis

Ví dụ dùng được cho:

“Năm nào có Lưu Tang Môn + Lưu Bạch Hổ hội Tật Ách?”
“Năm nào có Lưu Lộc Tồn + Hóa Lộc kích hoạt Tài?”

⸻

6.3 star_class_count

Tìm số lượng cát tinh / sát tinh / bại tinh / trợ tinh.

{
  "id": "malefics_hit_spouse",
  "kind": "star_class_count",
  "layer": "annual",
  "class": "malefic",
  "min_count": 2,
  "where": {
    "scope": {"role": "spouse"},
    "relations": ["focus", "viewing_set"]
  },
  "weight": 30
}

Useful cho câu kiểu:

“Năm nào tình cảm dễ áp lực?”
“Năm nào sức khỏe cần chú ý?”

⸻

6.4 transform

Tìm Tứ Hóa Phi Tinh.

{
  "id": "annual_ky_to_spouse",
  "kind": "transform",
  "source_layer": "annual",
  "transform_id": "ky",
  "to": {
    "scope": {"role": "spouse"},
    "relations": ["focus", "opposition"]
  },
  "weight": 40
}

Support:

source_layer:
  natal
  major_cycle
  annual
  palace_stem
  monthly
  daily
transform_id:
  loc
  quyen
  khoa
  ky

Có thể thêm from:

{
  "id": "wealth_phi_ky_to_spouse",
  "kind": "transform",
  "source_layer": "annual",
  "transform_id": "ky",
  "from": {
    "scope": {"role": "wealth"},
    "relations": ["focus"]
  },
  "to": {
    "scope": {"role": "spouse"},
    "relations": ["focus"]
  },
  "weight": 45
}

Dùng cho câu:

“Năm nào tiền bạc ảnh hưởng hôn nhân?”

⸻

6.5 pattern

Tìm cách cục / phá cách.

{
  "id": "career_pattern",
  "kind": "pattern",
  "pattern_id": "pattern.co_luong",
  "layer": "major_cycle",
  "where": {
    "scope": {"role": "career"},
    "relations": ["focus", "viewing_set"]
  },
  "weight": 35
}

Support:

layer:
  natal
  major_cycle
  annual
  natal_and_time

Dùng cho:

“Đại vận nào có cách Cơ Lương?”
“Năm nào kích hoạt cách cục sẵn có?”

⸻

6.6 activation

Generic activation criterion.

{
  "id": "career_activated",
  "kind": "activation",
  "target": {"role": "career"},
  "by": [
    "major_cycle_palace",
    "annual_menh",
    "thai_tue",
    "flowing_star",
    "transform"
  ],
  "min_strength": "medium",
  "weight": 50
}

Tool sẽ dịch thành nhiều fact nhỏ.

Dùng cho câu hỏi rộng:

“Khi nào cung Quan Lộc được kích hoạt mạnh?”
“Khi nào Tài Bạch động?”
“Khi nào Phu Thê bị kích?”

⸻

6.7 cycle

Tìm đại vận / tiểu hạn / lưu niên rơi vào cung nào.

{
  "id": "major_cycle_enters_career",
  "kind": "cycle",
  "cycle": "major_cycle",
  "where": {
    "scope": {"role": "career"},
    "relations": ["focus"]
  },
  "weight": 35
}

Dùng cho:

“Đại vận nào đi vào Quan Lộc?”
“Đại vận nào đi vào Tài Bạch?”

⸻

6.8 marker

Tìm Tuần/Triệt hoặc marker đặc biệt.

{
  "id": "triet_hits_spouse",
  "kind": "marker",
  "marker": "triet",
  "layer": "natal",
  "where": {
    "scope": {"role": "spouse"},
    "relations": ["focus"]
  },
  "weight": -25
}

⸻

6.9 score

Cho phép dùng score đã tính sẵn.

{
  "id": "career_activation_score",
  "kind": "score",
  "metric": "career_activation",
  "gte": 70,
  "weight": 50
}

M1 chưa cần dùng ngay, nhưng nên chừa interface.

⸻

7. where selector

Nên chuẩn hóa selector như sau:

{
  "scope": {
    "role": "career"
  },
  "relations": [
    "focus",
    "triad_forward",
    "triad_backward",
    "opposition"
  ]
}

Shortcut:

{
  "scope": {"role": "career"},
  "relations": ["viewing_set"]
}

Tool expand:

viewing_set = focus + triad_forward + triad_backward + opposition

Supported relations:

focus
triad_forward
triad_backward
triad
opposition
viewing_set
left_flank
right_flank
flanking
harmony
same_branch
same_role
any

⸻

8. timeline.search output

Output phải evidence-first, không prose dài.

{
  "id": "chart_hash",
  "search_id": "search_abc",
  "grain": "year",
  "range": {
    "mode": "age",
    "from_age": 20,
    "to_age": 60
  },
  "topic": {
    "role_id": "career",
    "role": "Quan Lộc"
  },
  "matches": [
    {
      "match_id": "match_2028",
      "period": {
        "kind": "year",
        "year": 2028,
        "age": 35,
        "major_cycle": {
          "from_age": 26,
          "to_age": 35,
          "role_id": "wealth",
          "branch_id": "thin"
        }
      },
      "score": 82,
      "confidence": "medium",
      "polarity": "mixed_positive",
      "criteria": [
        {
          "criterion_id": "annual_transform_hits_career",
          "status": "matched",
          "score": 30,
          "evidence_ids": ["ev_001"]
        },
        {
          "criterion_id": "annual_ky_direct_career",
          "status": "not_matched",
          "score": 0,
          "evidence_ids": []
        }
      ],
      "evidence": [
        {
          "evidence_id": "ev_001",
          "kind": "transform",
          "layer": "annual",
          "transform_id": "quyen",
          "transform": "Hóa Quyền",
          "star_id": "vu_khuc",
          "star": "Vũ Khúc",
          "from": {
            "role_id": "wealth",
            "role": "Tài Bạch",
            "branch_id": "thin"
          },
          "to": {
            "role_id": "career",
            "role": "Quan Lộc",
            "branch_id": "than"
          },
          "relation_to_topic": "focus",
          "effect": "supports",
          "weight": 30
        }
      ],
      "summary_facts": [
        "Annual Hóa Quyền activates Quan Lộc",
        "Đại vận is in Tài Bạch, supporting Mệnh-Tài-Quan axis"
      ],
      "warnings": [
        "Annual activation alone is not enough; check natal career base and đại vận quality."
      ]
    }
  ],
  "facets": {
    "by_major_cycle": [
      {
        "from_age": 26,
        "to_age": 35,
        "match_count": 3,
        "max_score": 82
      }
    ]
  }
}

⸻

9. timeline.match.get

Purpose

Sau khi timeline.search trả top matches, agent gọi tool này để đào sâu một match.

Input

{
  "chart_id": "abc123",
  "search_id": "search_abc",
  "match_id": "match_2028",
  "include": {
    "period_context": true,
    "palace_context": true,
    "time_layers": true,
    "transforms": true,
    "patterns": true,
    "graph_nodes": true
  }
}

Output

{
  "match_id": "match_2028",
  "period": {
    "kind": "year",
    "year": 2028,
    "age": 35
  },
  "time_layers": {},
  "topic_context": {
    "role_id": "career",
    "palace_context": {}
  },
  "transforms": {
    "natal": [],
    "major_cycle": [],
    "annual": []
  },
  "patterns": [],
  "evidence": [],
  "analysis_hints": {
    "supporting_side": [],
    "weakening_side": [],
    "must_check": [
      "natal topic promise",
      "major cycle quality",
      "whether annual signal is isolated"
    ]
  }
}

Tool này không viết luận đoán. Nó chỉ trả context đầy đủ.

⸻

10. timeline.period.get

Purpose

Lấy context của một giai đoạn cụ thể.

Dùng khi agent hoặc user hỏi:

“Xem kỹ năm 2032”
“Đại vận 36-45 thế nào?”

Input

{
  "chart_id": "abc123",
  "period": {
    "kind": "year",
    "year": 2032
  },
  "topic": {
    "role": "career"
  },
  "include": {
    "overview": false,
    "time_layers": true,
    "topic_context": true,
    "transforms": true,
    "patterns": true
  }
}

Output

{
  "id": "chart_hash",
  "period": {},
  "time_layers": {},
  "topic_context": {},
  "transforms": {},
  "patterns": [],
  "evidence": []
}

Nó gần giống reading_context.get, nhưng period-specific hơn.

⸻

11. timeline.compare

Purpose

So sánh nhiều giai đoạn.

Dùng cho câu:

“Năm 2028 hay 2032 tốt hơn để đổi việc?”
“Đại vận 26-35 và 36-45 khác nhau thế nào?”

Input

{
  "chart_id": "abc123",
  "topic": {
    "role": "career"
  },
  "periods": [
    {"kind": "year", "year": 2028},
    {"kind": "year", "year": 2032}
  ],
  "criteria_profile": "career_opportunity"
}

Output

{
  "topic": {
    "role_id": "career",
    "role": "Quan Lộc"
  },
  "periods": [
    {
      "period": {"kind": "year", "year": 2028},
      "score": 82,
      "strengths": [],
      "risks": [],
      "evidence": []
    },
    {
      "period": {"kind": "year", "year": 2032},
      "score": 68,
      "strengths": [],
      "risks": [],
      "evidence": []
    }
  ],
  "ranking": [
    {"year": 2028, "rank": 1},
    {"year": 2032, "rank": 2}
  ]
}

⸻

12. event.search

timeline.search là generic. Nhưng nhiều câu hỏi người dùng là event-level:

“Khi nào dễ cưới?”
“Khi nào đổi việc?”
“Khi nào tài chính tốt?”
“Khi nào nên mua nhà?”

Agent có thể compile thủ công, nhưng scalable hơn là có template.

Input

{
  "chart_id": "abc123",
  "event_type": "career_breakthrough",
  "range": {
    "mode": "age",
    "from_age": 25,
    "to_age": 55
  },
  "strictness": "balanced",
  "return": {
    "limit": 5,
    "include_compiled_query": true
  }
}

Supported event_type:

career_breakthrough
career_change
wealth_growth
wealth_pressure
relationship_start
marriage_window
relationship_pressure
property_purchase
move_home
family_pressure
health_attention
study_exam_success
travel_move
social_network_expansion

Output:

{
  "event_type": "career_breakthrough",
  "compiled_query": {
    "must": [],
    "should": [],
    "must_not": []
  },
  "matches": []
}

Quan trọng: trả cả compiled_query để agent audit được.

⸻

13. timeline.index.ensure

Tool này optional nhưng tốt cho scale.

Purpose

Precompute facts cho range lớn.

Input

{
  "chart_id": "abc123",
  "range": {
    "mode": "age",
    "from_age": 0,
    "to_age": 120
  },
  "grains": ["major_cycle", "year"],
  "include": {
    "placements": true,
    "transforms": true,
    "patterns": true,
    "scores": true
  }
}

Output

{
  "index_id": "idx_abc",
  "chart_id": "abc123",
  "range": {},
  "grains": ["major_cycle", "year"],
  "cached": true,
  "period_count": 132,
  "fact_count": 18420
}

Then search can pass:

{
  "index_id": "idx_abc",
  "query": {}
}

But timeline.search should also work without index_id by building internally.

⸻

14. Internal Go shape

TemporalFact

type TemporalFact struct {
    ID        string
    ChartID   string
    Period    PeriodKey
    Kind      FactKind
    Layer     SourceLayer
    Role      canon.PalaceRole
    Branch    canon.Branch
    StarID    canon.StarID
    StarClass canon.StarClass
    Transform canon.Transform
    FromRole   canon.PalaceRole
    FromBranch canon.Branch
    ToRole     canon.PalaceRole
    ToBranch   canon.Branch
    PatternID string
    RelationToTopic RelationKind
    Strength StrengthHint
    Polarity  PolarityHint
    Weight int
}

PeriodKey

type PeriodKey struct {
    Kind TimeGrain // major_cycle, year, month...
    Year  int
    Month int
    Day   int
    Hour  int
    Age int
    MajorFromAge int
    MajorToAge   int
    MajorRole   canon.PalaceRole
    MajorBranch canon.Branch
}

TimelineIndex

type TimelineIndex struct {
    ID        string
    ChartKey  string
    Range     TimeRange
    Grains    []TimeGrain
    Periods   []IndexedPeriod
    CreatedAt time.Time
    Version   string
}

IndexedPeriod

type IndexedPeriod struct {
    Key   PeriodKey
    Facts []TemporalFact
    ByKind      map[FactKind][]int
    ByStar      map[canon.StarID][]int
    ByRole      map[canon.PalaceRole][]int
    ByTransform map[canon.Transform][]int
    ByPattern   map[string][]int
}

⸻

15. Search strategy

For “khi nào” questions, use two-stage search.

Stage 1: coarse search

Search đại vận first.

range age 0-120
grain major_cycle
query:
  topic palace activation
  major cycle relation to Mệnh/Tài/Quan/Di
  major transform support/blockage
  pattern activation

Stage 2: fine search

Search years inside top đại vận.

range selected major cycles
grain year
query:
  annual stars
  annual transforms
  lưu thái tuế
  tiểu hạn
  topic activation

This matches your methodology:

whole chart → đại vận → lưu niên → tiểu hạn → phi tinh

⸻

16. Example queries

16.1 “Đại vận nào có tổ hợp sao kích hoạt Quan Lộc?”

{
  "chart_id": "abc123",
  "range": {
    "mode": "age",
    "from_age": 15,
    "to_age": 80
  },
  "grain": "major_cycle",
  "topic": {"role": "career"},
  "query": {
    "must": [],
    "should": [
      {
        "id": "major_cycle_enters_career_axis",
        "kind": "cycle",
        "cycle": "major_cycle",
        "where": {
          "scope": {"role": "career"},
          "relations": ["focus", "viewing_set"]
        },
        "weight": 35
      },
      {
        "id": "major_benefic_combo_career",
        "kind": "star_class_count",
        "layer": "major_cycle",
        "class": "benefic",
        "min_count": 2,
        "where": {
          "scope": {"role": "career"},
          "relations": ["viewing_set"]
        },
        "weight": 25
      },
      {
        "id": "major_transform_support_career",
        "kind": "transform",
        "source_layer": "major_cycle",
        "transform_id": "quyen",
        "to": {
          "scope": {"role": "career"},
          "relations": ["focus", "viewing_set"]
        },
        "weight": 30
      }
    ],
    "minimum_should_match": 1
  },
  "return": {
    "limit": 5,
    "include_evidence": true,
    "group_by": "major_cycle"
  }
}

⸻

16.2 “Năm nào Hóa Kỵ bay vào Phu Thê?”

{
  "chart_id": "abc123",
  "range": {
    "mode": "year",
    "from_year": 2026,
    "to_year": 2050
  },
  "grain": "year",
  "topic": {"role": "spouse"},
  "query": {
    "must": [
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
    ],
    "should": [],
    "must_not": []
  },
  "return": {
    "limit": 20,
    "include_evidence": true
  }
}

⸻

16.3 “Năm nào lưu sao kích hoạt cung Tài?”

{
  "chart_id": "abc123",
  "range": {
    "mode": "age",
    "from_age": 20,
    "to_age": 60
  },
  "grain": "year",
  "topic": {"role": "wealth"},
  "query": {
    "should": [
      {
        "id": "annual_thai_tue_hits_wealth",
        "kind": "placement",
        "layer": "annual",
        "star_id": "thai_tue",
        "where": {
          "scope": {"role": "wealth"},
          "relations": ["focus", "viewing_set"]
        },
        "weight": 25
      },
      {
        "id": "annual_loc_ton_hits_wealth",
        "kind": "placement",
        "layer": "annual",
        "star_id": "loc_ton",
        "where": {
          "scope": {"role": "wealth"},
          "relations": ["focus", "viewing_set"]
        },
        "weight": 25
      },
      {
        "id": "annual_hoa_loc_to_wealth",
        "kind": "transform",
        "source_layer": "annual",
        "transform_id": "loc",
        "to": {
          "scope": {"role": "wealth"},
          "relations": ["focus", "viewing_set"]
        },
        "weight": 35
      }
    ],
    "minimum_should_match": 1
  },
  "return": {
    "limit": 10,
    "include_evidence": true
  }
}

⸻

16.4 “Năm nào có tổ hợp lưu Tang Môn/Bạch Hổ vào Tật Ách?”

{
  "chart_id": "abc123",
  "range": {
    "mode": "year",
    "from_year": 2026,
    "to_year": 2040
  },
  "grain": "year",
  "topic": {"role": "health"},
  "query": {
    "must": [
      {
        "id": "tang_mon_bach_ho_health_combo",
        "kind": "combo",
        "layer": "annual",
        "stars": ["tang_mon", "bach_ho"],
        "mode": "same_viewing_set",
        "where": {
          "scope": {"role": "health"},
          "relations": ["focus", "viewing_set"]
        },
        "weight": 50
      }
    ]
  },
  "return": {
    "limit": 10,
    "include_evidence": true
  }
}

Agent khi trả lời phải nói đây là symbolic health-attention window, không kết luận bệnh tật.

⸻

16.5 “Khi nào dễ đổi việc?”

Dùng event.search trước:

{
  "chart_id": "abc123",
  "event_type": "career_change",
  "range": {
    "mode": "age",
    "from_age": 25,
    "to_age": 55
  },
  "strictness": "balanced",
  "return": {
    "limit": 5,
    "include_compiled_query": true
  }
}

Tool compile nội bộ thành đại khái:

{
  "should": [
    {
      "kind": "activation",
      "target": {"role": "career"},
      "by": ["major_cycle_palace", "annual_menh", "thai_tue", "transform"],
      "weight": 40
    },
    {
      "kind": "transform",
      "source_layer": "annual",
      "transform_id": "quyen",
      "to": {
        "scope": {"role": "career"},
        "relations": ["focus", "viewing_set"]
      },
      "weight": 25
    },
    {
      "kind": "transform",
      "source_layer": "annual",
      "transform_id": "ky",
      "to": {
        "scope": {"role": "career"},
        "relations": ["focus", "opposition"]
      },
      "weight": 20
    },
    {
      "kind": "star_class_count",
      "layer": "annual",
      "class": "malefic",
      "min_count": 2,
      "where": {
        "scope": {"role": "career"},
        "relations": ["viewing_set"]
      },
      "weight": 15
    }
  ]
}

Lưu ý: đổi việc không nhất thiết là tốt. Có thể do Quyền/Lộc mở cơ hội hoặc Kỵ/sát tinh gây áp lực.

⸻

17. Agent flow cho câu hỏi “khi nào”

Add vào system prompt:

When the user asks “when”, “which year”, “which period”, “past”, “future”, “đại vận nào”, or any timing-window question, do not answer from intuition.
Use reverse temporal search.
Required flow:
1. Re-anchor to chart baseline.
2. Determine topic and time direction:
   - future
   - past
   - lifetime
   - explicit range
3. Establish or reuse natal promise for the topic.
4. Search major cycles first if the question is broad.
5. Search years inside relevant major cycles.
6. Use timeline.search or event.search.
7. Inspect top matches with timeline.match.get.
8. Explain:
   - searched range
   - search criteria
   - top candidate periods
   - why each period matched
   - what weakens each period
   - practical interpretation
9. Never claim certainty. These are activation windows, not guaranteed events.

⸻

18. Prompt add-on for reverse search

Copy block này vào system prompt của agent.

Reverse timing search policy:
If the user asks about timing, including “when”, “which year”, “which period”, “future”, “past”, “đại vận nào”, “năm nào”, or asks to find periods matching a condition, use reverse search tools instead of manually checking one year at a time.
Use timeline.search for structured searches:
- search đại vận when the question is broad or decade-level
- search years when the question is annual
- search months/days only when precise timing is explicitly requested and supported
Use event.search for high-level life-event templates such as career_change, career_breakthrough, wealth_growth, marriage_window, relationship_pressure, property_purchase, health_attention.
For timing questions:
1. Reuse baseline chart memory.
2. Confirm natal promise for the topic.
3. Search đại vận first unless the user explicitly asks for specific years only.
4. Search lưu niên inside the strongest or relevant đại vận.
5. Inspect top matches using timeline.match.get.
6. Use Tứ Hóa Phi Tinh to explain mechanism when transforms are involved.
7. Return a ranked list of candidate windows, not a single absolute answer.
Always state:
- the range searched
- the criteria used
- the top matches
- supporting evidence
- weakening evidence
- confidence
Never treat a temporary activation as guaranteed event.
Never use Lưu niên alone to predict a major event if natal structure and Đại vận do not support it.

⸻

19. Implementation roadmap

Làm theo thứ tự này.

Phase 1 — Generic fact extraction

Implement:

TemporalFact extractor
PeriodKey
TimeRange resolver
Year projection loop
Major cycle projection loop

Output internal facts only.

⸻

Phase 2 — timeline.search

Support first:

grain: major_cycle, year
criteria:
  placement
  combo
  star_class_count
  transform
  cycle
  activation

Skip month/day first.

⸻

Phase 3 — timeline.match.get

Cho agent đào sâu top matches.

⸻

Phase 4 — event.search

Add event templates:

career_change
career_breakthrough
wealth_growth
relationship_start
marriage_window
relationship_pressure
property_purchase
health_attention

⸻

Phase 5 — scoring profiles

Add reusable profiles:

career_opportunity
career_pressure
wealth_growth
wealth_risk
relationship_opening
relationship_pressure
health_attention
property_movement

⸻

Phase 6 — index cache

Add:

timeline.index.ensure

Cache by:

chart_key
convention
engine_version
range
grain
fact_extractor_version

⸻

20. Strong recommendation

Đừng thiết kế kiểu nhiều tool nhỏ như:

search_hoa_ky_years
search_thai_tue_years
search_dai_van_patterns
search_luu_sao

Nó sẽ nát về lâu dài.

Thiết kế đúng là:

timeline.search(query DSL)
+
event.search(template wrapper)
+
timeline.match.get(detail)

Một generic search engine sẽ cover gần như mọi câu hỏi:

Năm nào Hóa Kỵ vào Phu Thê?
Đại vận nào Quan Lộc được kích?
Năm nào Tài Bạch có Lộc?
Khi nào cách cục được kích hoạt?
Quá khứ năm nào ứng với biến cố gia đình?
Tương lai giai đoạn nào dễ đổi việc?

Câu chốt:

Forward tools trả lời “năm này có gì”. Reverse tools trả lời “khi nào có điều kiện này”.

Bạn đang thiếu reverse tools. Thêm timeline.search là đúng hướng.