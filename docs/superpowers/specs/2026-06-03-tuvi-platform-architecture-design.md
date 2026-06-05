# Tử Vi Platform — Reboot Architecture

- **Date:** 2026-06-03
- **Status:** Design approved; ready for implementation planning (M1)
- **Scope:** Holistic system architecture, with deep treatment of the chart data model (the anchor)

---

## 1. Context

The current project (`internal/tool/chart`) does **not** own chart generation: `client.go` calls
`https://tuvi.cohoc.net/Core.html` and parses its JSON; `calculator.go` only derives from that
response. The actual *an sao* (star placement) is outsourced. The agent layer is OpenAI-API-based
over a YouTube-derived knowledge base (`data/` SRT → preprocessed text → tagged JSON). Stack: Go +
Gin + Swagger, CLI + server entrypoints. No DB, no frontend.

**This reboot reclaims the algorithm and rebuilds around it** as a production-grade, agent-native
platform: own *an sao* from scratch, structure the chart so agents can reason over it, and surface
streamed analysis in an animated, interactive frontend.

### Salvage from the current code
- `Palace` / `ChartInfo` VN→EN field mapping (reference only — wrong source of truth).
- `combinations.go` → becomes the new pure `pattern` (cách cục) detection.
- `internal/tool/lunar_solar` → ported into the owned VN-lunar `calendar` package.
- `data/raw|preprocessed|tag` → the Tier-1 content + RAG corpus.

---

## 2. Goals & non-goals

**Goals**
1. Own *an sao* natively, deterministically, and **documented** — correctness is non-negotiable.
2. A chart data model that serves five masters at once: the engine, time-navigation
   (đại vận / tiểu hạn / lưu niên), the relationship graph, the agent, and the FE.
3. Pure-English code; Vietnamese/Hán-Việt/Hán live only as data.
4. Lazy, per-entity AI analysis (palace / star / pattern / flow / đại vận / year), streamed like
   ChatGPT/Claude, surfaced back onto the chart.
5. Cross-chart reuse of analysis where — and only where — it is provably identical.
6. A beautiful, animated, interactive frontend (authentic square lá số).

**Non-goals (v1)**
- Multi-tenant SaaS, public accounts, billing. (Seams kept; infra not built.)
- Monthly / daily / hourly hạn projection. (Enum + `TimeCoord` fields reserved.)
- pgvector semantic search. (`Retriever` seam kept; tag+FTS now.)
- Provider robustness for a public service. (Personal-tool subscription path is acceptable.)

---

## 3. Locked decisions

| # | Decision | Choice |
|---|---|---|
| D1 | Design scope | Holistic architecture, chart-model-deep |
| D2 | Usage & scale | Personal / small-circle, **product-ready seams** (single-tenant now) |
| D3 | Agent runtime | Hybrid: chart exposed as **MCP** tools; **opencode + ChatGPT account** now; swappable `Analyzer` seam |
| D4 | Engine correctness | Native *an sao*; **differential-test vs cohoc.net** now; `Convention` seam for school differences; **algorithm documented** |
| D5 | Chart model | Hybrid: pure functional core + **derived graph view** + `Lexicon`. *Facts immutable · time overlay · text edge · color theme · graph projection.* |
| D6 | Language | Pure-English canonical IDs; star-name policy **hybrid** (English where clear, romanized Hán-Việt for obscure minors); registry anchors Hán-Việt + chữ Hán |
| D7 | Calendar | Own VN-lunar (port existing / Hồ Ngọc Đức astronomical algo); pinned `calendarDataVer` |
| D8 | Correctness oracle | Cached **golden fixtures** from cohoc (offline, reproducible) + optional wide live sweep |
| D9 | Analysis modes | **palace** (cached), **overview** (cached, structured), **question** (threaded conversation) |
| D10 | Analysis granularity | Every graph entity is analysable; add pure **`pattern`** detection |
| D11 | Content tiers | **Tier 1** canonical (indexed from `data/`, instant) · **Tier 2** contextual (agent, lazy, cached) |
| D12 | Cross-chart reuse | **Content-addressed by strict structural signature**; default-deny widening; drift audit |
| D13 | Frontend | Next.js App Router + TS, Tailwind v4 + shadcn/ui, Framer Motion, TanStack Query + Zustand; **SVG** board |
| D14 | Board direction | **Authentic square địa bàn**, modern skin, `layoutId` moving stars |
| D15 | Persistence | Store **inputs**, not derived state; in-memory LRU by `build_hash`; pgx + sqlc; golang-migrate |
| D16 | Build order | M1 engine → M2 structure+API → M3 FE board → M4 agent |

---

## 4. Architecture overview

> **`ansao` → immutable `NatalChart{Seats, Placements, MarkerSpans}` → `Branch` arithmetic for
> relationships → `Project(year)` → `ChartView{Effective ResolvedPlacements, cycles, transforms}` →
> `board.DTO` for the FE, `graph` for the agent, `lexicon`/theme for text & color.**

Five subsystems:

1. **Chart engine** — *an sao* from scratch (pure, no I/O).
2. **Chart structure & navigation** *(the anchor)* — palaces as a fixed positional ring; relationships
   as arithmetic; time as projection; the DAG as a derived view.
3. **Language layer** — canonical code ↔ Vietnamese display (`canon` / `lexicon`).
4. **Agent analysis** — MCP chart surface + `Analyzer` (opencode/ChatGPT), lazy per-entity, streamed.
5. **Backend (Go/Postgres) + Frontend (Next.js)**.

### The one rule that matters most
`internal/tuvi/` is a **pure island**: no network, no DB, no agent, no clock-reading. Birth input in,
deterministic chart structures out. Everything else is the **shell** that wraps it. This makes the
engine trivially testable against cohoc, fast (no I/O on the hot path), cacheable, and 1:1 with the
algorithm doc.

---

## 5. Repo layout (monorepo, mirrors rise-bridge)

```
tuvi-ai/
├── api/                              # Go backend
│   ├── cmd/{server,mcp,cli}/
│   ├── internal/
│   │   ├── tuvi/                     # ★ PURE DOMAIN — no I/O, deterministic
│   │   │   ├── canon/                #   canonical IDs/enums (the "English code" layer)
│   │   │   ├── calendar/             #   solar↔VN-lunar, can/chi, hour→branch
│   │   │   ├── convention/           #   {Placement, Tables} facets (school differences)
│   │   │   ├── registry/             #   StarDef + embedded brightness/transform tables
│   │   │   ├── ansao/                #   THE engine: Subject → NatalChart (rule pipeline)
│   │   │   ├── chart/                #   Seat/Placement/NatalChart/MarkerSpan + Branch arithmetic
│   │   │   ├── resolve/              #   Placement → ResolvedPlacement (brightness/order/class)
│   │   │   ├── project/              #   ChartView/overlays (đại vận/tiểu hạn/lưu niên); calls resolve
│   │   │   ├── pattern/              #   cách cục detection over a view
│   │   │   └── graph/                #   ToGraph(view) → nodes+edges read model (the DAG)
│   │   ├── lexicon/                  # canonical ID → {vi, hán-việt, en}
│   │   ├── theme/                    # VisualStyle for SERVER renderers only (CLI/PNG)
│   │   ├── board/                    # BoardDTO builder (GridCoord table + lexicon)
│   │   ├── analysis/                 # Analyzer + opencode adapter; signatures; SSE; modes
│   │   ├── knowledge/                # RAG over data/ (ingest + retrieval)
│   │   ├── store/                    # Postgres (pgx + sqlc): Chart/Analysis/Knowledge/Conversation
│   │   ├── apihttp/                  # Gin handlers, routing, SSE, ETag
│   │   ├── mcpserver/                # MCP tools over the domain
│   │   └── config/                   # config + structured logging/metrics
│   ├── migrations/  test/  docs/  config/  deploy/  scripts/{oracle,ingest}/
├── web/                              # Next.js: app/ components/ hooks/ lib/ styles/
├── data/                             # existing raw/preprocessed/tag knowledge base
└── docs/                             # docs/algorithm/an-sao.md + docs/superpowers/specs/
```

The pure domain lives in `internal/tuvi` (not externally importable yet); promote to `pkg/tuvi` only
if a second consumer appears (YAGNI).

---

## 6. Domain model (the anchor)

**Core insight:** in Tử Vi the relationship graph is a *fixed positional structure*, identical for
every chart. The 12 branches (Tý…Hợi) are a fixed ring; only the *contents* (which role and which
stars land on each seat) vary. So relationships are never stored — they are modular arithmetic — and
can never drift.

### 6.1 Canonical identity (`canon`, pure, no text)
```go
type Branch uint8     // BranchTy=0 … BranchHoi=11 — the fixed ring
type Stem   uint8     // StemGiap=0 … StemQuy=9
type Element, Polarity, PalaceRole, StarKind, Brightness, Transform, RelationKind uint8
type StarID uint16    // registry key: StarPurpleStar, StarMoon, …
```

### 6.2 Seats, placements, markers
```go
type Seat struct {
    Branch        canon.Branch      // fixed index Tý..Hợi
    Stem          canon.Stem        // palace stem (ngũ hổ độn)
    Role          canon.PalaceRole  // Mệnh, Phụ Mẫu, … (rotates per birth)
    Element       canon.Element     // nạp âm (convention-derived; may be Unknown)
    MajorStartAge uint8             // đại vận start age (6,16,26…)
    LifeStage     canon.LifeStage   // vòng Tràng Sinh
    IsBodySeat    bool              // Thân cư here
}

type Placement struct {             // ONE model for natal + flowing + đại vận stars
    ID     canon.StarID
    At     canon.Branch
    Source SourceRef
    Flags  PlacementFlags
    Rule   RuleID                   // audit/explain; 1:1 with docs/algorithm
}

type SourceRef struct {
    Layer  SourceLayer              // Natal | MajorCycle | Annual | Monthly | Daily | Hourly
    Year   int16                    // 0 for natal
    Stem   canon.Stem               // source stem if relevant
    Branch canon.Branch
}

type MarkerSpan struct {            // Tuần / Triệt — boundary effects over two seats
    Kind   MarkerKind               // MarkerTuan | MarkerTriet
    Seats  [2]canon.Branch
    Source SourceRef
    Rule   RuleID
}
func (m MarkerSpan) Affects(b canon.Branch) bool
```

### 6.3 Immutable natal core
```go
type NatalChart struct {
    ID         ChartID
    Convention ConventionID
    Subject    Subject
    Meta       NatalMeta         // âm/dương, Cục, mệnh/thân chủ, year can-chi, đại-hạn direction…
    Seats      [12]Seat          // index = Branch
    Placements []Placement       // natal only, sorted by (branch, order)
    BySeat     [12]Range          // {Off, Len} into Placements — zero per-palace allocation
    Markers    []MarkerSpan
    RoleAt     [12]canon.Branch  // role → branch (O(1) "where is Mệnh?")
    BodyAt     canon.Branch
    BuildHash  [32]byte          // = hash(engineVer, conv.Placement, conv.Tables, subject, calendarDataVer)
}
func (c *NatalChart) NatalAt(b canon.Branch) []Placement   // c.Placements[r.Off : r.Off+r.Len]
```

### 6.4 Relationships — pure arithmetic on `Branch`, never stored
```go
func (b Branch) Add(n int) Branch                 // (b+n) mod 12, normalized
func Opposition(b Branch) Branch                  // xung chiếu  = b.Add(6)
func Triad(b Branch) [3]Branch                    // tam hợp     = {b, b±4}
func ViewingSet(b Branch) [4]Branch               // tam phương tứ chính = {b, b±4, b+6}
func Harmony(b Branch) Branch                      // nhị hợp     = (1-b) mod 12
func Flanking(b Branch) (left, right Branch)      // giáp        = b±1
```
These use the canonical Địa Chi ring order, **never** the visual grid order.

### 6.5 Convention — two facets that behave differently
```go
type Convention struct {
    Placement PlacementRev // an-sao rules → changing this REBUILDS NatalChart (new BuildHash)
    Tables    TableRev     // brightness/order/class → RE-RESOLVES in place, facts untouched
}
```

### 6.6 Resolution & time projection
Brightness/transforms/class/order are **resolved**, never stored on `Placement`:
```go
type ResolvedPlacement struct {
    Placement
    Brightness canon.Brightness
    Transforms TransformBits   // source-layered: bit = 1 << (layer*4 + transform)
    Class      StarClass
    Order      uint16
}

type TimeCoord struct { Year int; Month, Day, Hour uint8 } // v1: Year only; Month+ reserved

type ChartView struct {
    Natal     *NatalChart
    Time      TimeCoord
    Cycles    ActiveCycles      // Major / Minor / Annual CycleOverlay (đại vận stem resolved here)
    Effective []ResolvedPlacement
    BySeat    [12]Range
    Markers   []MarkerSpan      // incl. lưu Tuần/Triệt
}
func (c *NatalChart) Project(t TimeCoord, conv Convention) ChartView
```
`Project` is the single door to all time-travel. Nothing time-specific is ever written back to
`NatalChart`. Cacheable by `(build_hash, year, conv)`.

`TransformBits` lets one star carry natal Lộc + annual Quyền + đại-vận Kỵ simultaneously, each
distinguishable — so the FE renders `Hóa Lộc` / `L.Hóa Quyền` / `Đ.Hóa Kỵ` without inventing fake
star IDs. The `L.`/`Đ.` prefix is presentation derived from `SourceRef.Layer`.

### 6.7 Registry, lexicon, theme (data, not logic)
```go
type StarDef struct {
    ID canon.StarID; Kind StarKind; Family StarFamily; NaturalElement canon.Element
    CanTransform TransformMask; BrightnessByBranch [12]canon.Brightness; DefaultOrder uint16
}
type Lexicon interface { StarName(canon.StarID, Locale) string; RoleName(...); BranchName(...) }
type Theme   interface { StarStyle(StarDef, ResolvedPlacement) VisualStyle }  // server renderers only
```
Registry anchors every star to `HanViet` + `Han`, so the English code handle never costs fidelity and
the agent/knowledge bridge stays exact.

### 6.8 Board DTO (denormalized, for the FE) & Graph (derived, for the agent)
```go
type BoardDTO struct { Center CenterDTO; Cells [12]CellDTO }   // built by internal/board
type CellDTO struct { Branch, Stem, Role, MajorAge, LifeStage string; IsBodySeat bool
                      Grid GridCoord; Stars []StarDTO; Markers []MarkerDTO }
type StarDTO struct { ID, Name, Han, Prefix, Brightness string; Badges []string; Class string; Order uint16 }
```
The API returns a **semantic** BoardDTO; the **web owns visual theme + animation**. `GridCoord`
(branch → visual cell) is a fixed presentation table, not engine logic.

```go
func ToGraph(v ChartView, conv Convention) Graph   // {Nodes, Edges}, generated — never stored as truth
// Edge kinds: Contains, HasRole, BodySeat, Opposes, Triad, Flanks, Harmonizes,
//             Transforms, ActivatedByCycle, AffectedByMarker, FormsPattern
```

---

## 7. Engine (`ansao`) + correctness

The engine is an **ordered pipeline of small pure rules**, each with a stable `RuleID` (1:1 with a
section of `docs/algorithm/an-sao.md`), each emitting facts into a builder that freezes into the
immutable `NatalChart`:
```go
type Rule struct { ID RuleID; Apply func(*builder) }
func Build(s Subject, conv Convention) (*chart.NatalChart, error)  // run pipeline(conv); freeze
```
Because every `Placement` carries its `Rule`, the engine can **explain itself** (`placement.explain`).

**Pipeline order (= the algorithm = the doc ToC):**
1. `calendar.*` — solar → VN-lunar (UTC+7), year can-chi, hour branch
2. `meta.polarity` — âm/dương × gender
3. `menh.locate` · `than.locate` · `roles.assign`
4. `palace.stems` (ngũ hổ độn) · `palace.element` (nạp âm)
5. `cuc.derive`
6. `chinh-tinh.*` — Tử Vi + Thiên Phủ groups (14 main stars)
7. `phu-tinh.{by-stem,by-branch,by-month,by-hour,fire-bell}.*`
8. `tu-hoa.natal`
9. `trang-sinh`
10. `markers.tuan` · `markers.triet`
11. `dai-han.ages`

**Calendar** is the #1 correctness risk: VN lunar ≠ Chinese lunar. Port a vetted deterministic
implementation (existing `lunar_solar` / Hồ Ngọc Đức astronomical algorithm); pin `calendarDataVer`.

**Differential harness** (`scripts/oracle`, `api/test/diff`): sweep a bounded, representative grid
(all 10 year-stems × 12 branches, leap months, giờ-Tý boundary, both calendars; ~thousands of cases),
compare our engine vs cohoc, normalize both to `{StarID, Branch}` + roles + Cục + markers + đại-hạn
ages, diff. A throwaway `cohoc→canon` adapter maps VN names via the registry. Responses cached as
**committed golden fixtures** (offline, reproducible, polite) with a refresh script and an optional
wide live-sweep mode. Divergences triage to **bug** (fix) or **known school difference** (encode as a
`convention` variant + record as expected divergence).

**Algorithm doc** (`docs/algorithm/an-sao.md`): 1:1 with `RuleID`s — inputs, formula, worked example,
edge cases, convention variants, source. Plus machine-readable `rules.yaml` so the agent can cite a
rule.

---

## 8. Agent analysis

### 8.1 The `Analyzer` seam (swap point)
```go
type Analyzer interface { Analyze(ctx, req Request) (<-chan Event, error) }
type Request struct { ChartID ChartID; Scope Scope; Year int; Locale Locale }
type Event   struct { Type EventType; Text string; Tool *ToolEvent } // Thinking·ToolCall·ToolResult·Delta·Section·Done·Error
```
Today: `opencodeAnalyzer`. Later: `nativeAnalyzer` / `codexAnalyzer` drop in unchanged.

### 8.2 MCP chart surface (`cmd/mcp`, thin over `tuvi` + `knowledge` + `lexicon`)
`chart.get` · `palace.get` · `viewing_set.get` (tam phương tứ chính) · relations
(`opposition/trine/harmony/flanking`) · `project(year)` · `stars.find` · `placement.explain` (→ RuleID
+ doc) · `graph.get` · `knowledge.search`. Every tool resolves text to Vietnamese so the agent's
vocabulary matches `data/`. Same domain the HTTP API uses → one source of truth.

### 8.3 opencode adapter
Backend-supervised `opencode serve`; **opencode owns the ChatGPT-account auth** (`opencode auth login`
once; the backend never touches OAuth); our MCP chart server wired into opencode's config; one session
per analysis; opencode's SSE parts (reasoning / tool-calls / text) translated to our `Event`s.
*(Caveat: a coding agent on a subscription as a backend is brittle/ToS-grey — acceptable for a personal
tool; the `Analyzer` seam makes escaping it a one-file change.)*

### 8.4 Analysis modes
| Mode | Scope | Persistence | State | FE surface |
|---|---|---|---|---|
| Palace | `palace:wealth[,year]` | cached | one-shot | palace drawer |
| Overview | `whole[,year]` | cached, **structured sections** (may fold in cached palaces) | one-shot | summary panel |
| Question | freeform text | **conversation** (messages) | multi-turn | chat panel |

### 8.5 Granularity — every graph entity is analysable
The analysable unit is any graph address: `palace:…`, `placement:thai_am@tuat#natal`, `pattern:…`,
`flow:thai_tue@2026`, `cycle:major@tuat`, `year:2026`, `relation:triangle@menh`,
`transform:hoa_ky@vu_khuc#2026`. Detail composes bottom-up; **one structured agent pass per palace**
emits its per-star / per-pattern / per-flow breakdowns (each a claim with `refs`) — not N calls.

### 8.6 Two-tier content
- **Tier 1 — canonical meaning (instant, no agent).** Indexed from `data/` (`sao-*`, `cung-*`,
  `vong-*`, `han-*`) keyed by canonical entity ID.
- **Tier 2 — contextual interpretation (agent, lazy, cached, with `refs`).** "This star, in this seat,
  in this triangle, under this year." Don't ask the model what we can look up.

### 8.7 Cross-chart reuse — content-addressed by strict signature
`Signature(entity, scope) = canonicalHash(resolved in-scope subgraph + convention_rev + locale +
prompt_ver + engine_ver + model)`. Two readings reuse **iff** their in-scope subgraphs serialize to an
identical normal form (sorted, layer-tagged, fully-qualified).

Example contract — a star's contextual reading keys on: `Star, Branch, Role, Brightness,
SelfHoa (layer-tagged), Cohabitants (sorted: each co-located star + brightness + hóa), SeatMarkers,
Flowing (year overlay touching this seat)`. So Thái Âm@Mệnh ≠ Thái Âm@Tài; alone ≠ with companions;
hãm ≠ miếu; under Triệt ≠ not; in 2026 ≠ natal. Pattern keys include exact members + relative layout +
each member's brightness + hóa + markers. Palace-judging keys widen to the whole triangle (mostly
per-chart).

**Discipline (correctness > reuse):**
- **Default-deny widening.** A scope starts at its widest safe boundary; *narrowing* a key (to gain
  reuse) requires a written rationale **and a regression test** proving the dropped field can't change
  meaning.
- **Drift audit.** Periodically re-run the agent on a sample of high-`hits` signatures and diff against
  cached content; a mismatch flags a too-loose key before it spreads.
- A star's **intrinsic** meaning (Tier 1) is role-free and shared; only **contextual** readings key on
  role + local config, so nothing role-dependent leaks across palaces.

---

## 9. API + persistence

### 9.1 Endpoints (versioned `/v1`)
- `POST /v1/charts` — birth input → compute natal, persist inputs, return `BoardDTO`.
  **Idempotent:** dedupe on `(user_id, build_hash)`; repeat returns existing.
- `GET /v1/charts` (list) · `GET/DELETE /v1/charts/{id}`
- `GET /v1/charts/{id}` (natal board) · `…/view?year=` (time-travel) · `…/palace/{role}?year=`
  (hover/focus data) · `…/graph?year=` (DAG). **Pure GETs emit `ETag`/`Cache-Control`** (deterministic
  in `build_hash,year,locale,conv`).
- `GET /v1/charts/{id}/analyze?scope=&year=` — **SSE** lazy analysis.
- `POST /v1/charts/{id}/conversations` · `POST …/conversations/{cid}/messages` (SSE) · `GET …/conversations`.
- `GET /v1/content/{entity}?locale=` — Tier-1 instant meaning.
- `GET /healthz` · `/metrics` · `/swagger`.

**Behavior:** SSE **single-flight** per signature (concurrent miss → one agent run, others attach);
cache-hit replays to final; cancel discards partial (persist only on `Done`). **Input validation +
defined 400 contract** (impossible dates, leap-month mismatch, hour/year-coverage). A written
**scope/entity-address grammar** with rejection of unknown addresses.

### 9.2 Schema
```sql
charts ( id uuid pk, user_id uuid null, label text, subject jsonb, convention jsonb,
         build_hash bytea, created_at timestamptz, unique (user_id, build_hash) )

analysis_content (             -- shared library, content-addressed
  signature bytea pk, entity_kind text, scope text,
  locale text, convention_rev text, engine_ver text, prompt_ver text, model text,
  content text, refs jsonb, trace jsonb, hits int default 0, created_at timestamptz )

chart_analysis (               -- per-chart → shared library
  chart_id uuid, entity_addr text, year int,
  signature bytea references analysis_content,
  primary key (chart_id, entity_addr, year) )

conversations ( id uuid pk, chart_id uuid fk, title text, created_at timestamptz )
messages ( id uuid pk, conversation_id uuid fk, role text, content text,
           trace jsonb, refs jsonb, year_context int, created_at timestamptz )

knowledge_chunks ( id uuid pk, source text, text text,
  tags text[], star_ids int[], palace_roles int[], topics text[],
  tsv tsvector )               -- GIN(tags), GIN(star_ids), GIN(tsv); unaccent+simple; embedding later
```
`refs` = `[{kind: palace|star|placement|rule|knowledge, id}]` — drives FE highlighting.

### 9.3 Storage, caching, observability
- **Store inputs, not derived state.** `NatalChart` recomputed deterministically from
  `subject + convention`; held in a thread-safe **in-memory LRU** keyed by `build_hash`. Optional
  second LRU on projected `BoardDTO` by `(build_hash, year, locale)`. `build_hash` is the
  invalidation spine.
- **Store layer:** repository interfaces over **pgx + sqlc** (typed Go from explicit SQL, no ORM);
  migrations via golang-migrate.
- **Knowledge ingest** is a re-runnable, versioned seed: `data/tag → knowledge_chunks` (VN names →
  `star_ids` via registry; build `tsv`).
- **VN FTS:** `unaccent` + `simple` config; `tags/star_ids/palace_roles` (GIN) are the primary signal;
  FTS secondary until pgvector.
- **Observability:** structured logs + Prometheus `/metrics` — chart-build time, analysis latency,
  cache hit rate (LRU + `analysis_content`), SSE stream counts, oracle-diff stats, **agent token/cost**.
- **Local safety:** bind localhost / a local token; tight CORS.

---

## 10. Frontend

**Stack:** Next.js (App Router) + TS/React 19 · Tailwind v4 + shadcn/ui (Radix) · **Framer Motion** ·
**TanStack Query** (server cache) + **Zustand** (focused palace, year, hover) · react-markdown
(streamed analysis) · native **EventSource** (SSE thinking stream).

**Board = SVG**, not Canvas: declarative, accessible, per-element animation, crisp zoom, easy
hover hit-testing for 12 seats + ~100 stars + triangle lines.

**Authentic square địa bàn** (4×4, center meta block). Interactions:
- Hover a palace → Tier-1 meaning popover; focus → palace drawer (Tier-1 instant → streamed Tier-2).
- The **tam phương tứ chính** triangle + **xung chiếu** line drawn as an SVG overlay on focus.
- **Year scrubber** (đại vận / lưu niên). Every star carries a Framer Motion **`layoutId`** → scrubbing
  the year animates each star from its old seat to its new one; flowing stars (`L.`/`Đ.`) fade in.
- Analysis `refs` light up the exact stars/seats on the board as text streams; sentences link back via
  `placement.explain`.
- Overview panel + chat panel reuse the streamed-thinking timeline (ChatGPT/Claude style).

---

## 11. Decomposition & build order

Risk-first, dependency-respecting; each milestone an independently demoable increment.

- **M1 — Engine correctness** *(first sub-project to plan in detail)*
  `canon` · `calendar` · `convention` · `registry` · `ansao` + `chart` · minimal `project` ·
  `docs/algorithm/an-sao.md` · cohoc differential harness · CLI chart dump.
  **Gate:** harness green vs cohoc golden fixtures.
- **M2 — Structure & read API**
  full `project` · `resolve` · `graph` · `pattern` · `lexicon` · `board` · `store` · `apihttp` reads +
  ETag + metrics. **Gate:** `POST /v1/charts` → board / `view?year` / `graph` in Vietnamese; year
  projection matches cohoc `namHan`.
- **M3 — Frontend board**
  `web` authentic square SVG board, hover/focus, triangle, year scrubber with `layoutId` moving stars.
  **Gate:** render a real chart, scrub years, stars animate.
- **M4 — Agent analysis**
  `knowledge` · `mcpserver` · `analysis` (opencode/ChatGPT, two-tier, content-addressed signatures,
  single-flight, conversations) · `web` analysis UX (drawer/overview/chat + streamed thinking + refs).
  **Gate:** focus a palace → streamed, cached, reused-across-charts analysis; questions answered by
  navigating the chart.

---

## 12. Open questions / deferred

- Multi-tenant auth (the `user_id` seam is in place).
- pgvector semantic retrieval (the `Retriever` seam is in place).
- Monthly/daily/hourly hạn (`SourceLayer` + `TimeCoord` fields reserved).
- `nativeAnalyzer` / `codexAnalyzer` (the `Analyzer` seam is in place).
- Star-name curation pass (English vs romanized Hán-Việt per minor star) — to do together; policy set in D6.
- Convention variants beyond "match cohoc" — added as differential divergences are triaged.

---

## 13. Addendum (2026-06-03) — Brightness model & Convention shape (locked)

**Brightness is a deterministic, table-backed resolver — not a ngũ-hành formula, not runtime-mined.** A universal `f(starElement, branchElement, …)` does not reproduce the classical tables (Thất Sát, Tham Lang, Thiên Cơ, Tử Vi diverge), so we own the tables. It is still "an algorithm" — just table-backed, the correct kind for this domain.

**Base brightness depends on `(convention, starID, branch)` ONLY** — no palace role, birth year, đại vận, lưu niên, text, or FE color. Tuần/Triệt, Hóa Kỵ, day/night, etc. **never mutate** the base M/V/Đ/B/H; they are separate *strength modifiers* in the interpretation layer.

`canon.Brightness` (revises §6.1): `BrightnessInvalid`(0 — table hole, must never resolve), `BrightnessNone`(1 — star has no brightness concept), `BrightnessMieu`, `BrightnessVuong`, `BrightnessDac`, `BrightnessBinh`, `BrightnessHam` (romanized, matching the star convention).

```go
type BrightnessRuleKind uint8 // None, FixedBranchTable, SolarArc (Thái Dương), LunarArc (Thái Âm)
type BrightnessSpec   struct { Kind BrightnessRuleKind; Table [12]canon.Brightness; Rule chart.RuleID }
type BrightnessResult struct { Value canon.Brightness; Rule chart.RuleID }
```
- `SolarArc`/`LunarArc` are **provenance only**: Nhật/Nguyệt have an explainable day/night arc, but the final `[12]Brightness` is still materialized; the kind feeds explanation/audit, never runtime branching.
- A `FixedBrightness(rule, mieu, vuong, dac, binh, ham)` builder panics on a duplicate or missing branch — every seat must be assigned, guarding against table holes.

**Convention shape (refines §6.5)** — concrete, registry-bearing, versioned:
```go
type Convention struct { ID ConventionID; Registry StarRegistry; Tables TableSet }
type TableSet  struct { Brightness map[canon.StarID]BrightnessSpec; Placement PlacementTables; Transform TransformTables }
func (c Convention) Brightness(star canon.StarID, b canon.Branch) BrightnessResult // None if absent; panic on Invalid
```
Brightness lives in `Tables.Brightness` (convention-scoped), **not** on `StarDef` (which stays star-intrinsic: Kind/Element/Family/names). v1 default convention = `cohoc_vn_reference`; its `BrightnessClassicVN` (14 chính tinh, supplied) is validated against cohoc output in M1e — mismatches are our-table bugs or recorded school differences.

**`ResolvedPlacement` gains a strength layer (refines §6.6), shipped in M2 `resolve`:**
```go
type StrengthScore int8
type StrengthModifier struct { Kind ModifierKind; Source chart.SourceRef; Rule chart.RuleID; Delta StrengthScore; Note string }
type EffectiveStrength struct { BaseBrightness canon.Brightness; Modifiers []StrengthModifier }
type ResolvedPlacement struct { chart.Placement; Brightness canon.Brightness; Strength EffectiveStrength; Transforms canon.TransformBits; Class StarClass; Order uint16 }
```
Base label stays `Thái Dương (Đ)`; interpretation may add "at Sửu with Tuần/Triệt → increased effective luminosity" as a modifier — the base table never lies.

**Build placement:** M1c ships revised `canon.Brightness` + the brightness types + the `cohoc_vn_reference` convention with `BrightnessClassicVN` + registry + sentinels. M2 `resolve` ships `ResolveBrightness` + the strength layer. Brightness differential vs cohoc runs in M1e.

---

## 14. Addendum (2026-06-03) — cohoc oracle format & `cohoc→canon` adapter (reverse-engineered)

The repo has **no local an-sao placement formulas** (the old code outsourced placement to cohoc). cohoc is therefore the M1d/M1e correctness oracle. Reachability + format confirmed by capturing two charts. Key conventions (the throwaway test-only adapter must apply these):

- **Endpoint:** `GET https://tuvi.cohoc.net/Core.html?version=20211215&hoten=&isDuong={1 solar|0 lunar}&isNam={1 M|0 F}&gio={hourBranchIdx}&ngay=&thang=&nam=&mau=1&luuthaitue=0&gioDH={hour}&gioDM={min}&kieuls=0&namHan={year}&anTuHoa=1&check4Hoa=1&checkLuuKhac=1` → JSON `{Info, Cac_cung[12]}`.
- **Palace branch (the crux):** `Cac_cung` is ordered by `ChiCung` 0–11, and **`canon.Branch = (ChiCung + 8) mod 12`** (verified: `ChiCung=6` is Trường Sinh for Hỏa cục = Dần; `ChiCung=5`=Mệnh=Sửu, matching the month/hour formula. Matches the old `earthly_branch.go` `+8` offset.) `Info.VTMenh` is Mệnh's `ChiCung` → same `+8` map.
- **Palace role:** map cohoc's Vietnamese `Name` → `canon.PalaceRole` by name. Do NOT infer from array order — cohoc's role order increases with `ChiCung` (Mệnh→Phụ Mẫu→…→Huynh Đệ), the reverse of our enum order.
- **Cục:** `Info.Cuc2 ∈ {2,3,4,5,6}` → `{BureauWater2, Wood3, Metal4, Earth5, Fire6}`; `Info.Cuc` is the display string.
- **Đại-hạn start age:** the **per-palace `SoCuc`** field (NOT `Info.SoCuc`) → `Seat.MajorStartAge` (verified: Mệnh `SoCuc=6` = Hỏa-lục-cục start age, +10 per palace thuận).
- **Vòng Tràng Sinh:** per-palace `TrangSinh` name → `canon.LifeStage`.
- **Tuần/Triệt:** per-palace `Tuan`/`Triet` flags (1 = affected) → `MarkerSpan`; `LuuTuan`/`LuuTriet` are the flowing versions.
- **Year can-chi:** parse `Info.Nam` string (e.g. "Canh Ngọ") → stem/branch by name. cohoc's `CanNam`/`ChiNam` ints use a different internal encoding — do not use them.
- **Polarity/gender:** `Info.AmDuong` ("Dương Nam" / "Âm Nữ" / …).
- **Stars:** per palace `ChinhTinh`/`Saotot`/`Saoxau`, each `{Name, Status, NguHanh}`. `Name` → `StarID` via `registry.ByHanViet`. A **`"L."` name prefix = lưu (flowing)** star for `namHan` → map to `SourceLayer.Annual`, strip the prefix before lookup. `Status` ∈ {M,V,Đ,B,H} → `canon.Brightness` (validates `BrightnessClassicVN`).
- **Catalog gap (important for M1d):** cohoc places ~80+ natal stars; our registry has 69. Missing families to add for full placement parity: **vòng Bác Sĩ** (Bác sĩ, Lực sĩ, Tấu thư, Hỉ thần, Bệnh phù, Quan phủ, …), Thiên Sứ/Thiên Thương, Đẩu Quân, Lưu Hà, Phá Toái, Giải Thần/Thiên Giải/Địa Giải, Thiên La/Địa Võng, Thiên Trù/Thọ/Tài, Văn Tinh, Tử Phù, Thiếu Dương, Đường Phù. The M1d differential surfaces exactly which are missing; extend the registry as it does.
- **Fixtures:** capture once via the endpoint (works from dev), commit under `api/test/fixtures/oracle/`, diff offline. Adapter + capture live in `scripts/oracle` / `api/test/` (test-only, not in the pure core).

---

## 15. Addendum (2026-06-03) — An-sao "frame" formulas (oracle-verified)

Derived and verified against the committed fixtures while building the oracle. These drive **M1d-1** (the chart frame, before any stars). `hourIndex` = `calendar.HourBranch` (Tý=0). All "Add" are mod-12 on `canon.Branch`.

- **Mệnh** = `(BranchDan + (lunarMonth − 1) − hourIndex) mod 12`. **Thân** = `(BranchDan + (lunarMonth − 1) + hourIndex) mod 12`. *Verified:* 1990-08-15 (lunar month 6) → hour 12 (Ngọ, idx 6) gives Mệnh=Sửu; hour 18 (Dậu, idx 9) gives Mệnh=Tuất — both match cohoc `VTMenh` via `(VTMenh+8)%12`.
- **Roles** — forward from Mệnh, +1 branch per step: `[Self, Parents, Fortune, Property, Career, Friends, Travel, Health, Wealth, Children, Spouse, Siblings]` placed at `menhBranch.Add(k)` for k=0..11. *Verified:* Phụ Mẫu = Mệnh+1. **Thân cư** = the role occupying the Thân branch.
- **Palace stems (ngũ hổ độn):** `danStem = (yearStem*2 + 2) mod 10`; `palaceStem(b) = (danStem + ((b − BranchDan + 12) mod 12)) mod 10`. *Verified:* Canh year → Sửu palace = Kỷ. (Not extractable from cohoc's opaque `CanCung`; validated indirectly via Cục.)
- **Đại-hạn start ages:** Mệnh's = the Cục number; ±10 per palace; **thuận** (forward) if Dương Nam or Âm Nữ, **nghịch** if Âm Nam or Dương Nữ. cohoc gives per-palace `SoCuc`; *verified* Mệnh = Cục, forward for Dương Nam.
- **Cục** = nạp-âm element of `(Mệnh palace stem, Mệnh branch)` → `{Thủy 2, Mộc 3, Kim 4, Thổ 5, Hỏa 6}`. Implement nạp âm (Hà-Đồ number method or a 60-jiazi table) and **validate via the Cục differential** (cohoc `Cuc2`). ⚠️ 16 fixtures give only partial nạp-âm coverage — **expand the fixture sweep** (more subjects in `scripts/oracle/capture.py`) before trusting full Cục/placement parity.

**M1e result:** the brightness differential matched **224/224** chính-tinh placements vs cohoc across 16 charts → `BrightnessClassicVN` validated.

**Catalog gap — add in M1d for full placement parity** (the 4 Tứ Hóa are excluded; they're `Transform`s, not stars): *vòng Bác Sĩ* — Bác sĩ, Lực sĩ, Tấu thư, Hỉ thần, Bệnh phù, Quan phủ, Phi liêm; plus Thiên Sứ, Thiên Thương, Thiên Thọ, Thiên Trù, Thiên Tài, Thiên La, Địa Võng, Thiên Giải, Địa Giải, Giải Thần, Lưu Hà, Phá Toái, Đẩu Quân, Tử Phù, Thiếu Dương, Đường Phù, Văn Tinh (~24 stars).
```
