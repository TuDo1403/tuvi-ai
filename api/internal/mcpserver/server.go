// Package mcpserver exposes the chart engine as MCP-style JSON-RPC tools.
package mcpserver

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"

	"tuvi/internal/analysis"
	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/core/timeline"
	"tuvi/internal/knowledge"
	"tuvi/internal/store"
	"tuvi/internal/tracelog"
)

// Server owns the convention used by all MCP tools.
type Server struct {
	conv                  convention.Convention
	chartRepo             store.ChartRepository
	analysisRepo          store.AnalysisRepository
	analysisWritesEnabled bool
	knowledgeRoot         string
	knowledgeSearcher     knowledge.Searcher
	cache                 *store.NatalCache
}

// Options configures optional MCP integrations.
type Options struct {
	ChartRepository       store.ChartRepository
	AnalysisRepository    store.AnalysisRepository
	AnalysisWritesEnabled bool
	KnowledgeRoot         string
	KnowledgeSearcher     knowledge.Searcher
	Cache                 *store.NatalCache
}

// Tool is the tools/list description shape used by MCP clients.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Content is one MCP content part.
type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// CallResult is a tools/call result.
type CallResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

// ChartPayload is returned by chart.get.
type ChartPayload struct {
	ID    string    `json:"id"`
	Board board.DTO `json:"board"`
}

// PalacePayload is returned by palace.get.
type PalacePayload struct {
	ID       string        `json:"id"`
	RoleID   string        `json:"role_id"`
	Role     string        `json:"role"`
	BranchID string        `json:"branch_id"`
	Branch   string        `json:"branch"`
	Cell     board.CellDTO `json:"cell"`
}

// ViewingSetPayload is returned by viewing_set.get.
type ViewingMemberDTO struct {
	Relation string        `json:"relation"`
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
	Branches []string           `json:"branches,omitempty"`
	Cells    []board.CellDTO    `json:"cells,omitempty"`
}

type BranchRefDTO struct {
	BranchID string `json:"branch_id"`
	Branch   string `json:"branch"`
}

// RelationsPayload is returned by relations.get.
type RelationsPayload struct {
	ID         string         `json:"id"`
	BranchID   string         `json:"branch_id"`
	Branch     string         `json:"branch"`
	Opposition BranchRefDTO   `json:"opposition"`
	Triad      []BranchRefDTO `json:"triad"`
	Harmony    BranchRefDTO   `json:"harmony"`
	Flanking   []BranchRefDTO `json:"flanking"`
}

// ViewPayload is returned by view.get.
type ViewPayload struct {
	ID    string    `json:"id"`
	Board board.DTO `json:"board"`
}

// GraphPayload is returned by graph.get.
type GraphPayload struct {
	ID    string         `json:"id"`
	Graph board.GraphDTO `json:"graph"`
}

// NodePayload is returned by node.get.
type NodePayload struct {
	ID    string               `json:"id"`
	Node  board.GraphNodeDTO   `json:"node"`
	Edges []board.GraphEdgeDTO `json:"edges"`
}

// EntitySearchPayload is returned by entity.search.
type EntitySearchPayload struct {
	Query   string               `json:"query"`
	Results []EntitySearchResult `json:"results"`
}

// EntitySearchResult describes one graph entity match.
type EntitySearchResult struct {
	NodeID string `json:"node_id"`
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Reason string `json:"reason"`
}

// PlacementExplainPayload is returned by placement.explain.
type PlacementExplainPayload struct {
	ID   string             `json:"id"`
	Node board.GraphNodeDTO `json:"node"`
	Text string             `json:"text"`
}

// KnowledgeSearchPayload is returned by knowledge.search.
type KnowledgeSearchPayload struct {
	Query   string            `json:"query"`
	Results []KnowledgeResult `json:"results"`
}

// KnowledgeResult is one deterministic local knowledge hit.
type KnowledgeResult struct {
	Source   string         `json:"source"`
	Title    string         `json:"title,omitempty"`
	Snippet  string         `json:"snippet"`
	Score    float64        `json:"score,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type PalaceRefDTO struct {
	RoleID   string `json:"role_id"`
	Role     string `json:"role"`
	BranchID string `json:"branch_id"`
	Branch   string `json:"branch"`
}

type EvidenceDTO struct {
	EvidenceID string `json:"evidence_id"`
	Layer      string `json:"layer"`
	RoleID     string `json:"role_id,omitempty"`
	BranchID   string `json:"branch_id,omitempty"`
	Kind       string `json:"kind"`
}

type OverviewCenterDTO struct {
	BuildHash      string `json:"build_hash"`
	SubjectSummary string `json:"subject_summary"`
	AmDuong        string `json:"am_duong"`
	Cuc            string `json:"cuc"`
	MenhChu        string `json:"menh_chu"`
	ThanChu        string `json:"than_chu"`
	YearCanChi     string `json:"year_can_chi"`
}

type OverviewCoreSetsDTO struct {
	MenhTaiQuanDi map[string]PalaceRefDTO `json:"menh_tai_quan_di"`
	Than          PalaceRefDTO            `json:"than"`
	Fortune       PalaceRefDTO            `json:"fortune"`
}

type PalaceCountDTO struct {
	PalaceRefDTO
	Count int `json:"count"`
}

type OverviewGlobalFlagsDTO struct {
	TuanTriet             []PalaceRefDTO   `json:"tuan_triet"`
	MajorStarDistribution []PalaceCountDTO `json:"major_star_distribution"`
	BeneficConcentration  []PalaceCountDTO `json:"benefic_concentration"`
	MaleficConcentration  []PalaceCountDTO `json:"malefic_concentration"`
	TransformDistribution []PalaceCountDTO `json:"transform_distribution"`
	EmptyMajorStarPalaces []PalaceRefDTO   `json:"empty_major_star_palaces"`
	NotableMarkers        []string         `json:"notable_markers"`
}

type OverviewPayload struct {
	ID            string                  `json:"id"`
	Convention    string                  `json:"convention"`
	EngineVersion string                  `json:"engine_version"`
	Center        OverviewCenterDTO       `json:"center"`
	BodySeat      PalaceRefDTO            `json:"body_seat"`
	RoleIndex     map[string]PalaceRefDTO `json:"role_index"`
	CoreSets      OverviewCoreSetsDTO     `json:"core_sets"`
	GlobalFlags   OverviewGlobalFlagsDTO  `json:"global_flags"`
	Evidence      []EvidenceDTO           `json:"evidence"`
}

type PalaceFocusDTO struct {
	Cell       board.CellDTO     `json:"cell"`
	Placements []board.StarDTO   `json:"placements"`
	Markers    []board.MarkerDTO `json:"markers"`
}

type ViewingSetContextDTO struct {
	Members []ViewingMemberDTO `json:"members"`
}

type TransformBundleDTO struct {
	Status   string             `json:"status"`
	Source   string             `json:"source"`
	Expected int                `json:"expected"`
	Returned int                `json:"returned"`
	Lines    []TransformLineDTO `json:"lines"`
}

type PalaceContextPayload struct {
	ID                   string                        `json:"id"`
	Selector             PalaceRefDTO                  `json:"selector"`
	Focus                PalaceFocusDTO                `json:"focus"`
	ViewingSet           ViewingSetContextDTO          `json:"viewing_set"`
	Flanking             []ViewingMemberDTO            `json:"flanking"`
	Harmony              ViewingMemberDTO              `json:"harmony"`
	Transforms           map[string][]TransformLineDTO `json:"transforms"`
	PalaceStemTransforms TransformBundleDTO            `json:"palace_stem_transforms"`
	Patterns             []any                         `json:"patterns"`
	Evidence             []EvidenceDTO                 `json:"evidence"`
}

type FullChartContextDTO struct {
	Palaces []PalaceContextPayload `json:"palaces"`
}

type LunarYearDTO struct {
	Stem     string `json:"stem"`
	Branch   string `json:"branch"`
	StemID   string `json:"stem_id"`
	BranchID string `json:"branch_id"`
}

type TimeInfoDTO struct {
	Year         int          `json:"year"`
	Month        int          `json:"month,omitempty"`
	Day          int          `json:"day,omitempty"`
	Hour         int          `json:"hour,omitempty"`
	Age          int          `json:"age"`
	Calendar     string       `json:"calendar"`
	Timezone     string       `json:"timezone,omitempty"`
	LunarYear    LunarYearDTO `json:"lunar_year"`
	HourlyStatus string       `json:"hourly_status,omitempty"`
}

type AgeRangeDTO struct {
	From int `json:"from"`
	To   int `json:"to"`
}

type CyclePalaceDTO struct {
	Kind     string        `json:"kind"`
	AgeRange AgeRangeDTO   `json:"age_range,omitempty"`
	RoleID   string        `json:"role_id"`
	Role     string        `json:"role"`
	BranchID string        `json:"branch_id"`
	Branch   string        `json:"branch"`
	StemID   string        `json:"stem_id,omitempty"`
	Stem     string        `json:"stem,omitempty"`
	Cell     board.CellDTO `json:"cell"`
}

type AnnualLayerDTO struct {
	Kind                string           `json:"kind"`
	YearMenh            CyclePalaceDTO   `json:"year_menh"`
	ThaiTue             CyclePalaceDTO   `json:"thai_tue"`
	FlowingStarsSummary []map[string]any `json:"flowing_stars_summary"`
}

type TimeLayersPayload struct {
	ID         string          `json:"id"`
	Time       TimeInfoDTO     `json:"time"`
	MajorCycle CyclePalaceDTO  `json:"major_cycle"`
	Annual     AnnualLayerDTO  `json:"annual"`
	Minor      CyclePalaceDTO  `json:"minor"`
	Monthly    *CyclePalaceDTO `json:"monthly,omitempty"`
	Daily      *CyclePalaceDTO `json:"daily,omitempty"`
	Hourly     *CyclePalaceDTO `json:"hourly,omitempty"`
	Evidence   []EvidenceDTO   `json:"evidence"`
}

type CalendarDateDTO struct {
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Day       int    `json:"day"`
	Hour      int    `json:"hour,omitempty"`
	Minute    int    `json:"minute,omitempty"`
	Timezone  string `json:"timezone,omitempty"`
	LeapMonth bool   `json:"leap_month,omitempty"`
}

type CalendarCanChiDTO struct {
	Year         string `json:"year"`
	YearStemID   string `json:"year_stem_id"`
	YearBranchID string `json:"year_branch_id"`
	HourBranch   string `json:"hour_branch,omitempty"`
	HourBranchID string `json:"hour_branch_id,omitempty"`
}

type CalendarResolvePayload struct {
	Solar          CalendarDateDTO   `json:"solar"`
	Lunar          CalendarDateDTO   `json:"lunar"`
	CanChi         CalendarCanChiDTO `json:"can_chi"`
	ProjectionTime timeArgs          `json:"projection_time"`
	Granularity    string            `json:"granularity"`
	Source         string            `json:"source"`
}

type TransformLineDTO struct {
	EvidenceID      string       `json:"evidence_id"`
	SourceLayer     string       `json:"source_layer"`
	SourceStemID    string       `json:"source_stem_id"`
	SourceStem      string       `json:"source_stem"`
	TransformID     string       `json:"transform_id"`
	Transform       string       `json:"transform"`
	StarID          string       `json:"star_id"`
	Star            string       `json:"star"`
	From            PalaceRefDTO `json:"from"`
	To              PalaceRefDTO `json:"to"`
	RelationToTopic string       `json:"relation_to_topic"`
	EffectClass     string       `json:"effect_class"`
	StrengthHint    string       `json:"strength_hint"`
	Nodes           []string     `json:"nodes"`
}

type TransformSummaryDTO struct {
	IncomingToTopic     []TransformLineDTO `json:"incoming_to_topic"`
	OutgoingFromTopic   []TransformLineDTO `json:"outgoing_from_topic"`
	HitsTopicViewingSet []TransformLineDTO `json:"hits_topic_viewing_set"`
	MajorBlockers       []TransformLineDTO `json:"major_blockers"`
	MajorSupporters     []TransformLineDTO `json:"major_supporters"`
}

type TransformsPayload struct {
	ID      string              `json:"id"`
	Time    map[string]any      `json:"time,omitempty"`
	Topic   PalaceRefDTO        `json:"topic"`
	Lines   []TransformLineDTO  `json:"lines"`
	Summary TransformSummaryDTO `json:"summary"`
}

type TimelineRangeDTO struct {
	Mode      string `json:"mode"`
	FromAge   int    `json:"from_age,omitempty"`
	ToAge     int    `json:"to_age,omitempty"`
	FromYear  int    `json:"from_year,omitempty"`
	ToYear    int    `json:"to_year,omitempty"`
	FromMonth int    `json:"from_month,omitempty"`
	ToMonth   int    `json:"to_month,omitempty"`
	FromDay   int    `json:"from_day,omitempty"`
	ToDay     int    `json:"to_day,omitempty"`
	FromHour  int    `json:"from_hour,omitempty"`
	ToHour    int    `json:"to_hour,omitempty"`
}

type TimelineMajorCycleDTO struct {
	FromAge  int    `json:"from_age"`
	ToAge    int    `json:"to_age"`
	RoleID   string `json:"role_id"`
	Role     string `json:"role"`
	BranchID string `json:"branch_id"`
	Branch   string `json:"branch"`
}

type TimelinePeriodDTO struct {
	Kind       string                `json:"kind"`
	Year       int                   `json:"year,omitempty"`
	Month      int                   `json:"month,omitempty"`
	Day        int                   `json:"day,omitempty"`
	Hour       int                   `json:"hour,omitempty"`
	Age        int                   `json:"age,omitempty"`
	MajorCycle TimelineMajorCycleDTO `json:"major_cycle"`
}

type TimelineCriterionDTO struct {
	CriterionID string   `json:"criterion_id"`
	Status      string   `json:"status"`
	Score       int      `json:"score"`
	EvidenceIDs []string `json:"evidence_ids"`
}

type TimelineEvidenceDTO struct {
	EvidenceID      string       `json:"evidence_id"`
	Kind            string       `json:"kind"`
	Layer           string       `json:"layer,omitempty"`
	Cycle           string       `json:"cycle,omitempty"`
	RoleID          string       `json:"role_id,omitempty"`
	Role            string       `json:"role,omitempty"`
	BranchID        string       `json:"branch_id,omitempty"`
	Branch          string       `json:"branch,omitempty"`
	StarID          string       `json:"star_id,omitempty"`
	Star            string       `json:"star,omitempty"`
	StarClass       string       `json:"star_class,omitempty"`
	TransformID     string       `json:"transform_id,omitempty"`
	Transform       string       `json:"transform,omitempty"`
	From            PalaceRefDTO `json:"from,omitempty"`
	To              PalaceRefDTO `json:"to,omitempty"`
	RelationToTopic string       `json:"relation_to_topic,omitempty"`
	EffectClass     string       `json:"effect_class,omitempty"`
	Weight          int          `json:"weight,omitempty"`
}

type TimelineMatchDTO struct {
	MatchID    string                 `json:"match_id"`
	Period     TimelinePeriodDTO      `json:"period"`
	Score      int                    `json:"score"`
	Confidence string                 `json:"confidence"`
	Polarity   string                 `json:"polarity"`
	Criteria   []TimelineCriterionDTO `json:"criteria"`
	Evidence   []TimelineEvidenceDTO  `json:"evidence"`
	Warnings   []string               `json:"warnings,omitempty"`
}

type TimelineFacetDTO struct {
	ByMajorCycle []TimelineMajorCycleFacetDTO `json:"by_major_cycle"`
}

type TimelineMajorCycleFacetDTO struct {
	FromAge    int    `json:"from_age"`
	ToAge      int    `json:"to_age"`
	RoleID     string `json:"role_id"`
	Role       string `json:"role"`
	BranchID   string `json:"branch_id"`
	Branch     string `json:"branch"`
	MatchCount int    `json:"match_count"`
	MaxScore   int    `json:"max_score"`
}

type TimelineSearchPayload struct {
	ID       string             `json:"id"`
	SearchID string             `json:"search_id"`
	Grain    string             `json:"grain"`
	Range    TimelineRangeDTO   `json:"range"`
	Topic    PalaceRefDTO       `json:"topic"`
	Matches  []TimelineMatchDTO `json:"matches"`
	Facets   TimelineFacetDTO   `json:"facets"`
}

type ReadingRequestDTO struct {
	Question      string `json:"question"`
	Topic         string `json:"topic"`
	RequestType   string `json:"request_type"`
	Mode          string `json:"mode"`
	MethodProfile string `json:"method_profile"`
}

type ReadingMemoryDTO struct {
	BaselineFound  bool     `json:"baseline_found"`
	TopicFound     bool     `json:"topic_found"`
	TimeFound      bool     `json:"time_found"`
	MissingContext []string `json:"missing_context"`
	ReusedScopes   []string `json:"reused_scopes"`
}

type ReadingContextPayload struct {
	ID                   string               `json:"id"`
	Request              ReadingRequestDTO    `json:"request"`
	Memory               ReadingMemoryDTO     `json:"memory"`
	Overview             map[string]any       `json:"overview"`
	RootContext          map[string]any       `json:"root_context"`
	TopicContext         map[string]any       `json:"topic_context"`
	FullChartContext     *FullChartContextDTO `json:"full_chart_context,omitempty"`
	TimeContext          map[string]any       `json:"time_context"`
	PhiTinh              map[string]any       `json:"phi_tinh"`
	Patterns             []any                `json:"patterns"`
	KnowledgeSuggestions []string             `json:"knowledge_suggestions"`
	Evidence             []EvidenceDTO        `json:"evidence"`
}

type ValidationIssueDTO struct {
	Claim   string `json:"claim,omitempty"`
	Text    string `json:"text,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Problem string `json:"problem,omitempty"`
}

type AnalysisValidatePayload struct {
	Status               string               `json:"status"`
	MissingChecks        []string             `json:"missing_checks"`
	UnsupportedClaims    []ValidationIssueDTO `json:"unsupported_claims"`
	LayerMixing          []ValidationIssueDTO `json:"layer_mixing"`
	Overclaims           []ValidationIssueDTO `json:"overclaims"`
	MissingSections      []string             `json:"missing_sections"`
	SuggestedCorrections []string             `json:"suggested_corrections"`
}

type PatternEvidenceDTO struct {
	EvidenceID string `json:"evidence_id"`
	RoleID     string `json:"role_id,omitempty"`
	BranchID   string `json:"branch_id,omitempty"`
	StarID     string `json:"star_id,omitempty"`
	Layer      string `json:"layer,omitempty"`
	Relation   string `json:"relation,omitempty"`
	Kind       string `json:"kind,omitempty"`
}

type PatternMatchDTO struct {
	PatternID          string               `json:"pattern_id"`
	Name               string               `json:"name"`
	Method             string               `json:"method"`
	Layer              string               `json:"layer"`
	Topic              string               `json:"topic"`
	Classification     string               `json:"classification"`
	FocusRole          string               `json:"focus_role,omitempty"`
	FocusBranch        string               `json:"focus_branch,omitempty"`
	RelationLens       string               `json:"relation_lens"`
	Strength           string               `json:"strength"`
	Evidence           []PatternEvidenceDTO `json:"evidence"`
	SupportingEvidence []PatternEvidenceDTO `json:"supporting_evidence"`
	BreakingEvidence   []PatternEvidenceDTO `json:"breaking_evidence"`
	Cautions           []string             `json:"cautions"`
}

type PatternMatchPayload struct {
	ID      string            `json:"id"`
	Matches []PatternMatchDTO `json:"matches"`
}

// AnalysisPayload is returned by analysis.get and analysis.update.
type AnalysisPayload struct {
	Sections []store.AnalysisSection `json:"sections"`
}

// Request is a JSON-RPC request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response is a JSON-RPC response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError is a JSON-RPC error object.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type messageFrame int

const (
	messageFrameLine messageFrame = iota
	messageFrameContentLength
)

type chartArgs struct {
	Calendar         string          `json:"calendar"`
	Day              int             `json:"day"`
	Month            int             `json:"month"`
	Year             int             `json:"year"`
	Hour             int             `json:"hour"`
	Minute           int             `json:"minute"`
	Male             bool            `json:"male"`
	LeapMonth        bool            `json:"leap_month"`
	BirthDateIsSolar *bool           `json:"birth_date_solar,omitempty"`
	ChartID          string          `json:"chart_id"`
	Role             string          `json:"role"`
	Branch           string          `json:"branch"`
	StarID           uint16          `json:"star_id"`
	NodeID           string          `json:"node_id"`
	Query            json.RawMessage `json:"query"`
	Limit            int             `json:"limit"`
	Source           string          `json:"source"`
	Scope            string          `json:"scope"`
	Question         string          `json:"question"`
	Topic            json.RawMessage `json:"topic"`
	MethodProfile    string          `json:"method_profile"`
	Mode             string          `json:"mode"`
	ReuseMemory      bool            `json:"reuse_memory"`
	IncludePhiHoa    bool            `json:"include_phi_hoa"`
	Draft            string          `json:"draft"`
	RequiredChecks   []string        `json:"required_checks"`
	EvidenceRefs     []string        `json:"evidence_refs"`
	Time             *timeArgs       `json:"time"`
}

type timeArgs struct {
	Mode      string `json:"mode,omitempty"`
	Calendar  string `json:"calendar,omitempty"`
	Timezone  string `json:"timezone,omitempty"`
	Relative  string `json:"relative,omitempty"`
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Day       int    `json:"day"`
	Hour      int    `json:"hour"`
	Minute    int    `json:"minute,omitempty"`
	LeapMonth bool   `json:"leap_month,omitempty"`
}

type timelineSearchArgs struct {
	Range  timelineRangeArgs  `json:"range"`
	Grain  string             `json:"grain"`
	Topic  json.RawMessage    `json:"topic"`
	Query  timelineQueryArgs  `json:"query"`
	Return timelineReturnArgs `json:"return"`
}

type timelineRangeArgs struct {
	Mode       string `json:"mode"`
	FromAge    int    `json:"from_age"`
	ToAge      int    `json:"to_age"`
	FromYear   int    `json:"from_year"`
	ToYear     int    `json:"to_year"`
	FromMonth  int    `json:"from_month"`
	ToMonth    int    `json:"to_month"`
	FromDay    int    `json:"from_day"`
	ToDay      int    `json:"to_day"`
	FromHour   int    `json:"from_hour"`
	ToHour     int    `json:"to_hour"`
	AnchorYear int    `json:"anchor_year"`
	Direction  string `json:"direction"`
	Years      int    `json:"years"`
}

type timelineReturnArgs struct {
	Limit           int    `json:"limit"`
	IncludeEvidence bool   `json:"include_evidence"`
	IncludeScores   bool   `json:"include_scores"`
	GroupBy         string `json:"group_by"`
}

type timelineQueryArgs struct {
	Must               []timelineCriterionArgs `json:"must"`
	Should             []timelineCriterionArgs `json:"should"`
	MustNot            []timelineCriterionArgs `json:"must_not"`
	MinimumShouldMatch int                     `json:"minimum_should_match"`
}

type timelineCriterionArgs struct {
	ID          string               `json:"id"`
	Kind        string               `json:"kind"`
	Layer       string               `json:"layer"`
	SourceLayer string               `json:"source_layer"`
	TransformID string               `json:"transform_id"`
	StarID      string               `json:"star_id"`
	Stars       []string             `json:"stars"`
	Class       string               `json:"class"`
	MinCount    int                  `json:"min_count"`
	Cycle       string               `json:"cycle"`
	Mode        string               `json:"mode"`
	Where       timelineSelectorArgs `json:"where"`
	From        timelineSelectorArgs `json:"from"`
	To          timelineSelectorArgs `json:"to"`
	Target      timelineSelectorArgs `json:"target"`
	By          []string             `json:"by"`
	MinStrength string               `json:"min_strength"`
	Weight      int                  `json:"weight"`
}

type timelineSelectorArgs struct {
	Scope     timelineScopeArgs `json:"scope"`
	Relations []string          `json:"relations"`
	Role      string            `json:"role"`
	Branch    string            `json:"branch"`
}

type timelineScopeArgs struct {
	Role   string `json:"role"`
	Branch string `json:"branch"`
}

type analysisArgs struct {
	ChartID    string              `json:"chart_id"`
	EntityAddr string              `json:"entity_addr"`
	Scope      string              `json:"scope"`
	Time       *timeArgs           `json:"time"`
	Title      string              `json:"title"`
	Markdown   string              `json:"markdown"`
	Status     string              `json:"status"`
	Locale     string              `json:"locale"`
	Model      string              `json:"model"`
	Refs       []store.AnalysisRef `json:"refs"`
	Trace      json.RawMessage     `json:"trace"`
}

// New creates an MCP server.
func New(conv convention.Convention) *Server { return NewWithOptions(conv, Options{}) }

// NewWithOptions creates an MCP server with explicit dependencies.
func NewWithOptions(conv convention.Convention, opts Options) *Server {
	analysisRepo := opts.AnalysisRepository
	if analysisRepo == nil {
		analysisRepo = store.NewMemoryAnalysisRepository()
	}
	cache := opts.Cache
	if cache == nil {
		cache = store.NewNatalCache(64)
	}
	knowledgeRoot := resolveKnowledgeRoot(opts.KnowledgeRoot)
	knowledgeSearcher := opts.KnowledgeSearcher
	if knowledgeSearcher == nil {
		if index, err := knowledge.NewDirectoryMemoryIndex(context.Background(), knowledgeRoot, knowledge.LocalEmbedder{}); err == nil {
			knowledgeSearcher = index
		}
	}
	writesEnabled := opts.AnalysisWritesEnabled || os.Getenv("TUVI_MCP_ANALYSIS_WRITES") == "1"
	return &Server{
		conv:                  conv,
		chartRepo:             opts.ChartRepository,
		analysisRepo:          analysisRepo,
		analysisWritesEnabled: writesEnabled,
		knowledgeRoot:         knowledgeRoot,
		knowledgeSearcher:     knowledgeSearcher,
		cache:                 cache,
	}
}

func resolveKnowledgeRoot(requested string) string {
	requested = strings.TrimSpace(requested)
	if requested != "" {
		if candidate := normalizeKnowledgeRoot(requested); candidate != "" {
			return candidate
		}
	}
	if candidate := strings.TrimSpace(os.Getenv("TUVI_KNOWLEDGE_ROOT")); candidate != "" {
		if existing := normalizeKnowledgeRoot(candidate); existing != "" {
			return existing
		}
	}
	for _, candidate := range []string{
		filepath.Join("..", "data", "preprocessed", "1"),
		filepath.Join("data", "preprocessed", "1"),
		filepath.Join(".", "data", "preprocessed", "1"),
		filepath.Join("..", "..", "data", "preprocessed", "1"),
		filepath.Join(string(filepath.Separator), "data", "preprocessed", "1"),
		filepath.Join("..", "data", "preprocessed"),
		filepath.Join("data", "preprocessed"),
		filepath.Join(".", "data", "preprocessed"),
		filepath.Join("..", "..", "data", "preprocessed"),
		filepath.Join(string(filepath.Separator), "data", "preprocessed"),
	} {
		if existing := normalizeKnowledgeRoot(candidate); existing != "" {
			return existing
		}
	}
	return filepath.Join("..", "data", "preprocessed", "1")
}

func normalizeKnowledgeRoot(raw string) string {
	candidate := filepath.Clean(raw)
	info, err := os.Stat(candidate)
	if err != nil || !info.IsDir() {
		return ""
	}
	return candidate
}

// Tools returns the chart tools exposed to MCP clients.
func (s *Server) Tools() []Tool {
	roleEnum := []string{"self", "siblings", "spouse", "children", "wealth", "health", "travel", "friends", "career", "property", "fortune", "parents"}
	branchEnum := []string{"ty", "suu", "dan", "mao", "thin", "ti", "ngo", "mui", "than", "dau", "tuat", "hoi"}
	birthSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"calendar":         map[string]any{"type": "string", "enum": []string{"solar", "lunar"}},
			"day":              map[string]any{"type": "integer"},
			"month":            map[string]any{"type": "integer"},
			"year":             map[string]any{"type": "integer"},
			"hour":             map[string]any{"type": "integer"},
			"minute":           map[string]any{"type": "integer"},
			"male":             map[string]any{"type": "boolean"},
			"leap_month":       map[string]any{"type": "boolean"},
			"birth_date_solar": map[string]any{"type": "boolean"},
			"chart_id":         map[string]any{"type": "string"},
		},
	}
	roleSchema := cloneSchema(birthSchema)
	roleProps := roleSchema["properties"].(map[string]any)
	roleProps["role"] = map[string]any{"type": "string", "enum": roleEnum}
	roleProps["branch"] = map[string]any{"type": "string", "enum": branchEnum}
	roleProps["include_phi_hoa"] = map[string]any{"type": "boolean"}
	timeSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"mode":       map[string]any{"type": "string", "enum": []string{"current", "solar", "lunar", "engine_coord", "relative"}},
			"calendar":   map[string]any{"type": "string", "enum": []string{"solar", "lunar", "engine_coord"}},
			"timezone":   map[string]any{"type": "string"},
			"relative":   map[string]any{"type": "string"},
			"year":       map[string]any{"type": "integer"},
			"month":      map[string]any{"type": "integer"},
			"day":        map[string]any{"type": "integer"},
			"hour":       map[string]any{"type": "integer"},
			"minute":     map[string]any{"type": "integer"},
			"leap_month": map[string]any{"type": "boolean"},
		},
	}
	calendarResolveSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"mode":       map[string]any{"type": "string", "enum": []string{"current", "solar", "lunar", "engine_coord", "relative"}},
			"calendar":   map[string]any{"type": "string", "enum": []string{"solar", "lunar", "engine_coord"}},
			"timezone":   map[string]any{"type": "string"},
			"relative":   map[string]any{"type": "string"},
			"year":       map[string]any{"type": "integer"},
			"month":      map[string]any{"type": "integer"},
			"day":        map[string]any{"type": "integer"},
			"hour":       map[string]any{"type": "integer"},
			"minute":     map[string]any{"type": "integer"},
			"leap_month": map[string]any{"type": "boolean"},
		},
	}
	roleProps["time"] = timeSchema
	graphSchema := cloneSchema(birthSchema)
	graphSchema["properties"].(map[string]any)["time"] = timeSchema
	transformSchema := cloneSchema(roleSchema)
	transformSchema["properties"].(map[string]any)["source"] = map[string]any{"type": "string", "enum": []string{"all", "natal", "major_cycle", "annual", "palace_stem"}}
	timelineRangeSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"mode":        map[string]any{"type": "string", "enum": []string{"age", "year", "relative", "lifetime"}},
			"from_age":    map[string]any{"type": "integer"},
			"to_age":      map[string]any{"type": "integer"},
			"from_year":   map[string]any{"type": "integer"},
			"to_year":     map[string]any{"type": "integer"},
			"from_month":  map[string]any{"type": "integer"},
			"to_month":    map[string]any{"type": "integer"},
			"from_day":    map[string]any{"type": "integer"},
			"to_day":      map[string]any{"type": "integer"},
			"from_hour":   map[string]any{"type": "integer"},
			"to_hour":     map[string]any{"type": "integer"},
			"anchor_year": map[string]any{"type": "integer"},
			"direction":   map[string]any{"type": "string", "enum": []string{"future", "past"}},
			"years":       map[string]any{"type": "integer"},
		},
	}
	timelineSelectorSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"scope": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"role":   map[string]any{"type": "string", "enum": roleEnum},
					"branch": map[string]any{"type": "string", "enum": branchEnum},
				},
			},
			"relations": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"role":      map[string]any{"type": "string", "enum": roleEnum},
			"branch":    map[string]any{"type": "string", "enum": branchEnum},
		},
	}
	timelineCriterionSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id":           map[string]any{"type": "string"},
			"kind":         map[string]any{"type": "string"},
			"layer":        map[string]any{"type": "string"},
			"source_layer": map[string]any{"type": "string"},
			"transform_id": map[string]any{"type": "string"},
			"star_id":      map[string]any{"type": "string"},
			"stars":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"class":        map[string]any{"type": "string"},
			"min_count":    map[string]any{"type": "integer"},
			"cycle":        map[string]any{"type": "string"},
			"mode":         map[string]any{"type": "string"},
			"where":        timelineSelectorSchema,
			"from":         timelineSelectorSchema,
			"to":           timelineSelectorSchema,
			"target":       timelineSelectorSchema,
			"by":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"min_strength": map[string]any{"type": "string"},
			"weight":       map[string]any{"type": "integer"},
		},
	}
	timelineQuerySchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"must":                 map[string]any{"type": "array", "items": timelineCriterionSchema},
			"should":               map[string]any{"type": "array", "items": timelineCriterionSchema},
			"must_not":             map[string]any{"type": "array", "items": timelineCriterionSchema},
			"minimum_should_match": map[string]any{"type": "integer"},
		},
	}
	timelineSearchSchema := cloneSchema(birthSchema)
	timelineProps := timelineSearchSchema["properties"].(map[string]any)
	timelineProps["range"] = timelineRangeSchema
	timelineProps["grain"] = map[string]any{"type": "string", "enum": []string{"major_cycle", "year", "month", "day", "hour"}}
	timelineProps["topic"] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"role":   map[string]any{"type": "string", "enum": roleEnum},
			"branch": map[string]any{"type": "string", "enum": branchEnum},
		},
	}
	timelineProps["query"] = timelineQuerySchema
	timelineProps["return"] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"limit":            map[string]any{"type": "integer"},
			"include_evidence": map[string]any{"type": "boolean"},
			"include_scores":   map[string]any{"type": "boolean"},
			"group_by":         map[string]any{"type": "string"},
		},
	}
	patternSchema := cloneSchema(roleSchema)
	patternSchema["properties"].(map[string]any)["scope"] = map[string]any{"type": "string", "enum": []string{"natal", "time", "natal_and_time"}}
	patternSchema["properties"].(map[string]any)["topic"] = map[string]any{"type": "string"}
	patternSchema["properties"].(map[string]any)["limit"] = map[string]any{"type": "integer"}
	readingSchema := cloneSchema(transformSchema)
	readingSchema["properties"].(map[string]any)["question"] = map[string]any{"type": "string"}
	readingSchema["properties"].(map[string]any)["topic"] = map[string]any{"type": "string", "enum": []string{"general", "personality", "career", "wealth", "relationship", "family", "health", "children", "property", "friends", "travel", "education", "timing", "custom"}}
	readingSchema["properties"].(map[string]any)["mode"] = map[string]any{"type": "string", "enum": []string{"general_overview", "full_chart_reading", "palace_reading", "topic_reading", "timed_reading", "reverse_timing_search", "pattern_reading", "phi_hoa_reading", "knowledge_question", "follow_up", "challenge_or_correction"}}
	readingSchema["properties"].(map[string]any)["method_profile"] = map[string]any{"type": "string", "enum": []string{"tam_hop_80_phi_tinh_20"}}
	readingSchema["properties"].(map[string]any)["reuse_memory"] = map[string]any{"type": "boolean"}
	validateSchema := cloneSchema(graphSchema)
	validateSchema["properties"].(map[string]any)["draft"] = map[string]any{"type": "string"}
	validateSchema["properties"].(map[string]any)["method_profile"] = map[string]any{"type": "string", "enum": []string{"tam_hop_80_phi_tinh_20"}}
	validateSchema["properties"].(map[string]any)["required_checks"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	validateSchema["properties"].(map[string]any)["evidence_refs"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	nodeSchema := cloneSchema(graphSchema)
	nodeSchema["properties"].(map[string]any)["node_id"] = map[string]any{"type": "string"}
	searchSchema := cloneSchema(graphSchema)
	searchSchema["properties"].(map[string]any)["query"] = map[string]any{"type": "string"}
	knowledgeSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string"},
			"limit": map[string]any{"type": "integer"},
		},
	}
	analysisSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"chart_id":    map[string]any{"type": "string"},
			"entity_addr": map[string]any{"type": "string"},
			"scope":       map[string]any{"type": "string"},
			"time":        timeSchema,
			"title":       map[string]any{"type": "string"},
			"markdown":    map[string]any{"type": "string"},
			"status":      map[string]any{"type": "string", "enum": []string{"draft", "final"}},
			"locale":      map[string]any{"type": "string"},
			"model":       map[string]any{"type": "string"},
			"refs":        map[string]any{"type": "array"},
			"trace":       map[string]any{"type": "object"},
		},
	}

	tools := []Tool{
		{Name: "chart.get", Description: "Build a natal Tử Vi board from birth data.", InputSchema: birthSchema},
		{Name: "palace.get", Description: "Build a chart and return one palace by role or branch.", InputSchema: roleSchema},
		{Name: "viewing_set.get", Description: "Return tam phương tứ chính cells for a role or branch.", InputSchema: roleSchema},
		{Name: "relations.get", Description: "Return opposition, triad, harmony, and flanking branches.", InputSchema: roleSchema},
		{Name: "view.get", Description: "Return a projected board for a chart and time coordinate.", InputSchema: graphSchema},
		{Name: "graph.get", Description: "Return the localized chart graph for a natal or projected chart.", InputSchema: graphSchema},
		{Name: "node.get", Description: "Return one graph node and adjacent edges.", InputSchema: nodeSchema},
		{Name: "entity.search", Description: "Search graph entities by Vietnamese or ASCII labels.", InputSchema: searchSchema},
		{Name: "placement.explain", Description: "Return a concise explanation for a placement graph node.", InputSchema: nodeSchema},
		{Name: "knowledge.search", Description: "Search local deterministic Tu Vi knowledge snippets.", InputSchema: knowledgeSchema},
		{Name: "calendar.resolve", Description: "Resolve current, solar, lunar, or relative dates into deterministic lunar projection coordinates.", InputSchema: calendarResolveSchema},
		{Name: "overview.get", Description: "Return deterministic whole-chart structural anchors.", InputSchema: birthSchema},
		{Name: "palace_context.get", Description: "Return one palace with viewing-set, flank, harmony, marker, transform, and pattern context.", InputSchema: roleSchema},
		{Name: "time_layers.get", Description: "Return active Dai Van, Luu Nien, Tieu Han, Luu Nguyet, and Nhat Han stack for a projection time.", InputSchema: graphSchema},
		{Name: "timeline.search", Description: "Reverse-search major-cycle, yearly, monthly, daily, or hourly periods matching structured timing criteria.", InputSchema: timelineSearchSchema},
		{Name: "transforms.get", Description: "Return layered Tu Hoa transform lines and relation to a selected topic.", InputSchema: transformSchema},
		{Name: "reading_context.get", Description: "Return the deterministic context bundle needed for a disciplined reading.", InputSchema: readingSchema},
		{Name: "analysis.validate", Description: "Validate a draft reading against method and evidence requirements.", InputSchema: validateSchema},
		{Name: "pattern.match", Description: "Return deterministic cach cuc / pha cach pattern candidates.", InputSchema: patternSchema},
		{Name: "analysis.get", Description: "Return persisted entity-scoped analysis sections.", InputSchema: analysisSchema},
	}
	if s.analysisWritesEnabled {
		tools = append(tools, Tool{Name: "analysis.update", Description: "Persist one entity-scoped analysis section.", InputSchema: analysisSchema})
	}
	return tools
}

// CallTool executes one named tool.
func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (CallResult, error) {
	select {
	case <-ctx.Done():
		return CallResult{}, ctx.Err()
	default:
	}

	switch name {
	case "chart.get":
		_, dto, err := s.buildBoard(args)
		if err != nil {
			return errorResult(err), nil
		}
		return jsonResult(ChartPayload{ID: dto.Center.BuildHash, Board: dto})
	case "palace.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		if t, err := timeCoordFromArgs(parsed, false); err != nil {
			return errorResult(err), nil
		} else if t.Year > 0 {
			dto, err = board.BuildView(nc, t, s.conv)
			if err != nil {
				return errorResult(err), nil
			}
		}
		branch, err := branchFromArgs(nc, parsed)
		if err != nil {
			return errorResult(err), nil
		}
		cell := dto.Cells[branch]
		return jsonResult(PalacePayload{
			ID:       dto.Center.BuildHash,
			RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
			Role:     cell.Role,
			BranchID: branchID(branch),
			Branch:   cell.Branch,
			Cell:     cell,
		})
	case "viewing_set.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		if t, err := timeCoordFromArgs(parsed, false); err != nil {
			return errorResult(err), nil
		} else if t.Year > 0 {
			dto, err = board.BuildView(nc, t, s.conv)
			if err != nil {
				return errorResult(err), nil
			}
		}
		branch, err := branchFromArgs(nc, parsed)
		if err != nil {
			return errorResult(err), nil
		}
		set := chart.ViewingSet(branch)
		cells := make([]board.CellDTO, 0, len(set))
		branches := make([]string, 0, len(set))
		members := make([]ViewingMemberDTO, 0, len(set))
		relations := []string{"focus", "triad_forward", "triad_backward", "opposition"}
		lex := lexicon.Vietnamese
		for i, b := range set {
			cell := dto.Cells[b]
			branches = append(branches, lex.Branch(b))
			cells = append(cells, cell)
			members = append(members, ViewingMemberDTO{
				Relation: relations[i],
				RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
				Role:     cell.Role,
				BranchID: branchID(b),
				Branch:   cell.Branch,
				Cell:     cell,
			})
		}
		focus := dto.Cells[branch]
		return jsonResult(ViewingSetPayload{
			ID:       dto.Center.BuildHash,
			RoleID:   roleID(canon.PalaceRole(focus.RoleID)),
			Role:     focus.Role,
			BranchID: branchID(branch),
			Branch:   focus.Branch,
			Members:  members,
			Branches: branches,
			Cells:    cells,
		})
	case "relations.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		branch, err := branchFromArgs(nc, parsed)
		if err != nil {
			return errorResult(err), nil
		}
		triad := chart.Triad(branch)
		left, right := chart.Flanking(branch)
		lex := lexicon.Vietnamese
		branchRef := func(b canon.Branch) BranchRefDTO {
			return BranchRefDTO{BranchID: branchID(b), Branch: lex.Branch(b)}
		}
		return jsonResult(RelationsPayload{
			ID:         dto.Center.BuildHash,
			BranchID:   branchID(branch),
			Branch:     lex.Branch(branch),
			Opposition: branchRef(chart.Opposition(branch)),
			Triad:      []BranchRefDTO{branchRef(triad[0]), branchRef(triad[1]), branchRef(triad[2])},
			Harmony:    branchRef(chart.Harmony(branch)),
			Flanking:   []BranchRefDTO{branchRef(left), branchRef(right)},
		})
	case "view.get":
		id, _, dto, err := s.buildProjectedBoard(args)
		if err != nil {
			return errorResult(err), nil
		}
		return jsonResult(ViewPayload{ID: id, Board: dto})
	case "graph.get":
		id, graph, err := s.buildGraph(args)
		if err != nil {
			return errorResult(err), nil
		}
		return jsonResult(GraphPayload{ID: id, Graph: graph})
	case "node.get":
		return s.callNodeGet(args)
	case "entity.search":
		return s.callEntitySearch(args)
	case "placement.explain":
		return s.callPlacementExplain(args)
	case "knowledge.search":
		return s.callKnowledgeSearch(args)
	case "calendar.resolve":
		return s.callCalendarResolve(args)
	case "overview.get":
		return s.callOverviewGet(args)
	case "palace_context.get":
		return s.callPalaceContextGet(args)
	case "time_layers.get":
		return s.callTimeLayersGet(args)
	case "timeline.search":
		return s.callTimelineSearch(args)
	case "transforms.get":
		return s.callTransformsGet(args)
	case "reading_context.get":
		return s.callReadingContextGet(ctx, args)
	case "analysis.validate":
		return s.callAnalysisValidate(args)
	case "pattern.match":
		return s.callPatternMatch(args)
	case "analysis.get":
		return s.callAnalysisGet(ctx, args)
	case "analysis.update":
		return s.callAnalysisUpdate(ctx, args)
	default:
		return CallResult{}, fmt.Errorf("unknown tool %q", name)
	}
}

// Handle processes one JSON-RPC request.
func (s *Server) Handle(ctx context.Context, req Request) Response {
	res := Response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		protocolVersion := "2024-11-05"
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 && json.Unmarshal(req.Params, &params) == nil && strings.TrimSpace(params.ProtocolVersion) != "" {
			protocolVersion = strings.TrimSpace(params.ProtocolVersion)
		}
		res.Result = map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "tuvi-ai", "version": "m1"},
		}
	case "tools/list":
		res.Result = map[string]any{"tools": s.Tools()}
	case "tools/call":
		var params toolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			logMCPTrace("tool_call_invalid", req.ID, "", map[string]any{"error": err.Error()})
			res.Error = &RPCError{Code: -32602, Message: "invalid tools/call params"}
			return res
		}
		started := time.Now()
		logMCPTrace("tool_call", req.ID, params.Name, map[string]any{"args": params.Arguments})
		result, err := s.CallTool(ctx, params.Name, params.Arguments)
		if err != nil {
			logMCPTrace("tool_result", req.ID, params.Name, map[string]any{"duration_ms": durationMillis(started), "error": err.Error()})
			res.Error = &RPCError{Code: -32603, Message: err.Error()}
			return res
		}
		logMCPTrace("tool_result", req.ID, params.Name, mcpResultLogFields(result, started))
		res.Result = result
	default:
		res.Error = &RPCError{Code: -32601, Message: "method not found"}
	}
	return res
}

func logMCPTrace(event string, id json.RawMessage, tool string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	if len(id) > 0 {
		fields["rpc_id"] = strings.TrimSpace(string(id))
	}
	if tool != "" {
		fields["tool"] = tool
	}
	tracelog.JSON("mcp", event, fields)
}

func mcpResultLogFields(result CallResult, started time.Time) map[string]any {
	fields := map[string]any{
		"duration_ms":   durationMillis(started),
		"is_error":      result.IsError,
		"content_count": len(result.Content),
	}
	if len(result.Content) == 0 {
		return fields
	}
	first := result.Content[0]
	fields["content_type"] = first.Type
	fields["content_bytes"] = len([]byte(first.Text))
	fields["content_preview"] = first.Text
	return fields
}

func durationMillis(started time.Time) int64 {
	return time.Since(started).Milliseconds()
}

// Serve reads and writes Content-Length-framed JSON-RPC messages.
func (s *Server) Serve(ctx context.Context, r io.Reader, w io.Writer) error {
	br := bufio.NewReader(r)
	for {
		msg, frame, err := readMessage(br)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		var req Request
		if err := json.Unmarshal(msg, &req); err != nil {
			return err
		}
		if len(req.ID) == 0 {
			continue
		}
		res := s.Handle(ctx, req)
		encoded, err := json.Marshal(res)
		if err != nil {
			return err
		}
		if err := writeMessage(w, encoded, frame); err != nil {
			return err
		}
	}
}

func (s *Server) buildBoard(args map[string]any) (*chart.NatalChart, board.DTO, error) {
	nc, dto, _, err := s.buildBoardWithArgs(args)
	return nc, dto, err
}

func (s *Server) buildBoardWithArgs(args map[string]any) (*chart.NatalChart, board.DTO, chartArgs, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	if strings.TrimSpace(parsed.ChartID) != "" {
		nc, err := s.natalForChartID(context.Background(), parsed.ChartID)
		if err != nil && !hasBirthArgs(parsed) {
			return nil, board.DTO{}, chartArgs{}, err
		} else if err == nil {
			dto, err := board.Build(nc, s.conv)
			if err != nil {
				return nil, board.DTO{}, chartArgs{}, err
			}
			return nc, dto, parsed, nil
		}
	}
	subject, err := subjectFromArgs(parsed)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	nc, err := ansao.Build(subject, s.conv)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	dto, err := board.Build(nc, s.conv)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	if s.cache != nil {
		_ = s.cache.Put(dto.Center.BuildHash, nc)
	}
	return nc, dto, parsed, nil
}

func hasBirthArgs(args chartArgs) bool {
	return strings.TrimSpace(args.Calendar) != "" && args.Day > 0 && args.Month > 0 && args.Year > 0 && args.Hour >= 0
}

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

func (s *Server) buildProjectedBoard(args map[string]any) (string, *chart.NatalChart, board.DTO, error) {
	nc, _, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return "", nil, board.DTO{}, err
	}
	t, err := timeCoordFromArgs(parsed, true)
	if err != nil {
		return "", nil, board.DTO{}, err
	}
	dto, err := board.BuildView(nc, t, s.conv)
	if err != nil {
		return "", nil, board.DTO{}, err
	}
	id := parsed.ChartID
	if strings.TrimSpace(id) == "" {
		id = dto.Center.BuildHash
	}
	return id, nc, dto, nil
}

func (s *Server) buildGraph(args map[string]any) (string, board.GraphDTO, error) {
	nc, _, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return "", board.GraphDTO{}, err
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		return "", board.GraphDTO{}, err
	}
	var view project.ChartView
	if t.Year > 0 {
		view, err = project.Project(nc, t, s.conv)
	} else {
		view, err = project.NatalView(nc, s.conv)
	}
	if err != nil {
		return "", board.GraphDTO{}, err
	}
	id := parsed.ChartID
	if strings.TrimSpace(id) == "" {
		base, err := board.Build(nc, s.conv)
		if err != nil {
			return "", board.GraphDTO{}, err
		}
		id = base.Center.BuildHash
	}
	return id, board.BuildGraph(view, s.conv), nil
}

func (s *Server) callOverviewGet(args map[string]any) (CallResult, error) {
	nc, dto, _, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	roleIndex := make(map[string]PalaceRefDTO, canon.RoleCount)
	evidence := make([]EvidenceDTO, 0, canon.RoleCount)
	for i := 0; i < canon.RoleCount; i++ {
		role := canon.PalaceRole(i)
		ref := palaceRefForRole(nc, dto, role)
		roleIndex[ref.RoleID] = ref
		evidence = append(evidence, EvidenceDTO{
			EvidenceID: "overview." + ref.RoleID,
			Layer:      "natal",
			RoleID:     ref.RoleID,
			BranchID:   ref.BranchID,
			Kind:       "palace",
		})
	}

	var bodySeat PalaceRefDTO
	for i, cell := range dto.Cells {
		if cell.IsBodySeat {
			bodySeat = palaceRefFromCell(cell, canon.Branch(i))
			break
		}
	}

	globalFlags := OverviewGlobalFlagsDTO{
		TuanTriet:             make([]PalaceRefDTO, 0),
		MajorStarDistribution: make([]PalaceCountDTO, 0),
		BeneficConcentration:  make([]PalaceCountDTO, 0),
		MaleficConcentration:  make([]PalaceCountDTO, 0),
		TransformDistribution: make([]PalaceCountDTO, 0),
		EmptyMajorStarPalaces: make([]PalaceRefDTO, 0),
		NotableMarkers:        make([]string, 0),
	}
	for i, cell := range dto.Cells {
		branch := canon.Branch(i)
		ref := palaceRefFromCell(cell, branch)
		majorCount := 0
		beneficCount := 0
		maleficCount := 0
		transformCount := 0
		for _, star := range cell.Stars {
			switch star.Class {
			case "major":
				majorCount++
			case "benefic":
				beneficCount++
			case "malefic":
				maleficCount++
			}
			if len(star.Transforms) > 0 {
				transformCount += len(star.Transforms)
			}
		}
		globalFlags.MajorStarDistribution = append(globalFlags.MajorStarDistribution, PalaceCountDTO{PalaceRefDTO: ref, Count: majorCount})
		if majorCount == 0 {
			globalFlags.EmptyMajorStarPalaces = append(globalFlags.EmptyMajorStarPalaces, ref)
		}
		if beneficCount > 0 {
			globalFlags.BeneficConcentration = append(globalFlags.BeneficConcentration, PalaceCountDTO{PalaceRefDTO: ref, Count: beneficCount})
		}
		if maleficCount > 0 {
			globalFlags.MaleficConcentration = append(globalFlags.MaleficConcentration, PalaceCountDTO{PalaceRefDTO: ref, Count: maleficCount})
		}
		if transformCount > 0 {
			globalFlags.TransformDistribution = append(globalFlags.TransformDistribution, PalaceCountDTO{PalaceRefDTO: ref, Count: transformCount})
		}
		for _, marker := range cell.Markers {
			if marker.Kind == "tuan" || marker.Kind == "triet" || marker.Kind == "Tuần" || marker.Kind == "Triệt" {
				globalFlags.TuanTriet = append(globalFlags.TuanTriet, ref)
			}
			globalFlags.NotableMarkers = append(globalFlags.NotableMarkers, ref.RoleID+":"+marker.Kind)
		}
	}

	center := dto.Center
	payload := OverviewPayload{
		ID:            center.BuildHash,
		Convention:    center.Convention,
		EngineVersion: "m4",
		Center: OverviewCenterDTO{
			BuildHash:      center.BuildHash,
			SubjectSummary: fmt.Sprintf("%s lunar %02d/%02d/%04d hour %s", center.Gender, center.LunarDay, center.LunarMonth, nc.Subject.Year, center.HourBranch),
			AmDuong:        center.Polarity,
			Cuc:            center.Bureau,
			YearCanChi:     strings.TrimSpace(center.YearStem + " " + center.YearBranch),
		},
		BodySeat:  bodySeat,
		RoleIndex: roleIndex,
		CoreSets: OverviewCoreSetsDTO{
			MenhTaiQuanDi: map[string]PalaceRefDTO{
				"self":   roleIndex["self"],
				"wealth": roleIndex["wealth"],
				"career": roleIndex["career"],
				"travel": roleIndex["travel"],
			},
			Than:    bodySeat,
			Fortune: roleIndex["fortune"],
		},
		GlobalFlags: globalFlags,
		Evidence:    evidence,
	}
	return jsonResult(payload)
}

func (s *Server) callPalaceContextGet(args map[string]any) (CallResult, error) {
	nc, dto, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	var view project.ChartView
	hasTime := false
	if t, err := timeCoordFromArgs(parsed, false); err != nil {
		return errorResult(err), nil
	} else if t.Year > 0 {
		hasTime = true
		view, err = project.Project(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		dto, err = board.BuildChartView(view, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	} else {
		view, err = project.NatalView(nc, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	}
	branch, err := branchFromArgs(nc, parsed)
	if err != nil {
		return errorResult(err), nil
	}
	focusCell := dto.Cells[branch]
	selector := palaceRefFromCell(focusCell, branch)
	set := chart.ViewingSet(branch)
	members := viewingSetMembers(dto, set)
	left, right := chart.Flanking(branch)
	harmony := chart.Harmony(branch)
	evidence := []EvidenceDTO{
		{EvidenceID: "palace_context.focus", Layer: "natal", RoleID: selector.RoleID, BranchID: selector.BranchID, Kind: "palace"},
	}
	for _, member := range members {
		evidence = append(evidence, EvidenceDTO{
			EvidenceID: "palace_context.viewing_set." + member.Relation,
			Layer:      "natal",
			RoleID:     member.RoleID,
			BranchID:   member.BranchID,
			Kind:       "palace",
		})
	}
	outgoing := s.palaceStemTransformLinesForSource(nc, dto, branch, branch)
	incoming := s.palaceStemTransformLinesIncoming(nc, dto, branch)
	patternLayer := "natal"
	if hasTime {
		patternLayer = "natal_and_time"
	}
	patterns := s.patternMatchesForBranch(dto, view, branch, selector.RoleID, patternLayer, 20)
	payload := PalaceContextPayload{
		ID:       dto.Center.BuildHash,
		Selector: selector,
		Focus: PalaceFocusDTO{
			Cell:       focusCell,
			Placements: focusCell.Stars,
			Markers:    focusCell.Markers,
		},
		ViewingSet: ViewingSetContextDTO{Members: members},
		Flanking: []ViewingMemberDTO{
			viewingMemberFromCell("left_flank", dto.Cells[left], left),
			viewingMemberFromCell("right_flank", dto.Cells[right], right),
		},
		Harmony: viewingMemberFromCell("harmony", dto.Cells[harmony], harmony),
		Transforms: map[string][]TransformLineDTO{
			"incoming": incoming,
			"outgoing": outgoing,
		},
		PalaceStemTransforms: transformBundle(outgoing, "board.phi_hoa"),
		Patterns:             patternMatchesToAny(patterns),
		Evidence:             evidence,
	}
	return jsonResult(payload)
}

func (s *Server) callTimeLayersGet(args map[string]any) (CallResult, error) {
	nc, _, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, true)
	if err != nil {
		return errorResult(err), nil
	}
	view, err := project.Project(nc, t, s.conv)
	if err != nil {
		return errorResult(err), nil
	}
	dto, err := board.BuildView(nc, t, s.conv)
	if err != nil {
		return errorResult(err), nil
	}
	yearStem, yearBranch := calendar.YearStemBranch(t.Year)
	age := t.Year - nc.Subject.Year + 1
	annual := cyclePalaceDTO("luu_nien", dto, view.Cycles.Annual)
	thaiTue := cyclePalaceDTO("thai_tue", dto, project.CycleOverlay{Layer: canon.LayerAnnual, Palace: yearBranch, Stem: nc.Seats[yearBranch].Stem, Branch: yearBranch})
	flowing := make([]map[string]any, 0)
	for _, cell := range dto.Cells {
		for _, star := range cell.Stars {
			if star.Prefix == "" {
				continue
			}
			flowing = append(flowing, map[string]any{
				"star_id":   star.ID,
				"star":      star.Name,
				"prefix":    star.Prefix,
				"role_id":   roleID(canon.PalaceRole(cell.RoleID)),
				"branch_id": branchID(canon.Branch(cell.BranchID)),
			})
		}
	}
	var monthly *CyclePalaceDTO
	var daily *CyclePalaceDTO
	var hourly *CyclePalaceDTO
	hourlyStatus := "unsupported"
	evidence := []EvidenceDTO{
		{EvidenceID: "time.major_cycle", Layer: "major_cycle", RoleID: roleID(canon.PalaceRole(dto.Cells[view.Cycles.Major.Palace].RoleID)), BranchID: branchID(view.Cycles.Major.Palace), Kind: "cycle"},
		{EvidenceID: "time.annual", Layer: "annual", RoleID: annual.RoleID, BranchID: annual.BranchID, Kind: "cycle"},
		{EvidenceID: "time.minor", Layer: "minor", RoleID: roleID(canon.PalaceRole(dto.Cells[view.Cycles.Minor.Palace].RoleID)), BranchID: branchID(view.Cycles.Minor.Palace), Kind: "cycle"},
	}
	if t.Month != 0 {
		monthlyValue := cyclePalaceDTO("nguyet_han", dto, view.Cycles.Monthly)
		monthly = &monthlyValue
		evidence = append(evidence, EvidenceDTO{EvidenceID: "time.monthly", Layer: "monthly", RoleID: monthlyValue.RoleID, BranchID: monthlyValue.BranchID, Kind: "cycle"})
	}
	if t.Day != 0 {
		dailyValue := cyclePalaceDTO("nhat_han", dto, view.Cycles.Daily)
		daily = &dailyValue
		evidence = append(evidence, EvidenceDTO{EvidenceID: "time.daily", Layer: "daily", RoleID: dailyValue.RoleID, BranchID: dailyValue.BranchID, Kind: "cycle"})
	}
	if t.Hour != 0 {
		hourlyStatus = "unsupported: hourly projection layer is not implemented by the chart engine"
	}
	payload := TimeLayersPayload{
		ID: dto.Center.BuildHash,
		Time: TimeInfoDTO{
			Year:         t.Year,
			Month:        int(t.Month),
			Day:          int(t.Day),
			Hour:         int(t.Hour),
			Age:          age,
			Calendar:     "engine_coord",
			HourlyStatus: hourlyStatus,
			LunarYear: LunarYearDTO{
				Stem:     lexicon.Vietnamese.Stem(yearStem),
				Branch:   lexicon.Vietnamese.Branch(yearBranch),
				StemID:   stemID(yearStem),
				BranchID: branchID(yearBranch),
			},
		},
		MajorCycle: cyclePalaceDTO("dai_van", dto, view.Cycles.Major),
		Annual: AnnualLayerDTO{
			Kind:                "luu_nien",
			YearMenh:            annual,
			ThaiTue:             thaiTue,
			FlowingStarsSummary: flowing,
		},
		Minor:    cyclePalaceDTO("tieu_han", dto, view.Cycles.Minor),
		Monthly:  monthly,
		Daily:    daily,
		Hourly:   hourly,
		Evidence: evidence,
	}
	return jsonResult(payload)
}

func (s *Server) callTimelineSearch(args map[string]any) (CallResult, error) {
	nc, dto, _, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	parsed, err := decodeTimelineSearchArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	req, err := timelineSearchRequest(nc, parsed, s.conv)
	if err != nil {
		return errorResult(err), nil
	}
	result, err := timeline.Search(req)
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(timelineSearchPayload(dto, result, s.conv))
}

func timelineSearchPayload(dto board.DTO, result timeline.SearchResult, conv convention.Convention) TimelineSearchPayload {
	matches := make([]TimelineMatchDTO, 0, len(result.Matches))
	for _, match := range result.Matches {
		criteria := make([]TimelineCriterionDTO, 0, len(match.Criteria))
		for _, criterion := range match.Criteria {
			criteria = append(criteria, TimelineCriterionDTO{
				CriterionID: criterion.CriterionID,
				Status:      string(criterion.Status),
				Score:       criterion.Score,
				EvidenceIDs: criterion.EvidenceIDs,
			})
		}
		evidence := make([]TimelineEvidenceDTO, 0, len(match.Evidence))
		for _, item := range match.Evidence {
			evidence = append(evidence, timelineEvidenceDTO(dto, item, conv))
		}
		matches = append(matches, TimelineMatchDTO{
			MatchID:    match.MatchID,
			Period:     timelinePeriodDTO(dto, match.Period),
			Score:      match.Score,
			Confidence: match.Confidence,
			Polarity:   match.Polarity,
			Criteria:   criteria,
			Evidence:   evidence,
			Warnings:   match.Warnings,
		})
	}
	facets := make([]TimelineMajorCycleFacetDTO, 0, len(result.Facets.ByMajorCycle))
	for _, facet := range result.Facets.ByMajorCycle {
		facets = append(facets, TimelineMajorCycleFacetDTO{
			FromAge:    facet.FromAge,
			ToAge:      facet.ToAge,
			RoleID:     roleID(facet.Role),
			Role:       lexicon.Vietnamese.Role(facet.Role),
			BranchID:   branchID(facet.Branch),
			Branch:     lexicon.Vietnamese.Branch(facet.Branch),
			MatchCount: facet.MatchCount,
			MaxScore:   facet.MaxScore,
		})
	}
	return TimelineSearchPayload{
		ID:       result.ID,
		SearchID: result.SearchID,
		Grain:    string(result.Grain),
		Range: TimelineRangeDTO{
			Mode:      string(result.Range.Mode),
			FromAge:   result.Range.FromAge,
			ToAge:     result.Range.ToAge,
			FromYear:  result.Range.FromYear,
			ToYear:    result.Range.ToYear,
			FromMonth: result.Range.FromMonth,
			ToMonth:   result.Range.ToMonth,
			FromDay:   result.Range.FromDay,
			ToDay:     result.Range.ToDay,
			FromHour:  result.Range.FromHour,
			ToHour:    result.Range.ToHour,
		},
		Topic:   timelinePalaceRef(dto, result.TopicRole, result.TopicBranch),
		Matches: matches,
		Facets:  TimelineFacetDTO{ByMajorCycle: facets},
	}
}

func timelinePeriodDTO(dto board.DTO, period timeline.PeriodKey) TimelinePeriodDTO {
	return TimelinePeriodDTO{
		Kind:  string(period.Kind),
		Year:  period.Year,
		Month: period.Month,
		Day:   period.Day,
		Hour:  period.Hour,
		Age:   period.Age,
		MajorCycle: TimelineMajorCycleDTO{
			FromAge:  period.MajorFromAge,
			ToAge:    period.MajorToAge,
			RoleID:   roleID(period.MajorRole),
			Role:     lexicon.Vietnamese.Role(period.MajorRole),
			BranchID: branchID(period.MajorBranch),
			Branch:   lexicon.Vietnamese.Branch(period.MajorBranch),
		},
	}
}

func timelineEvidenceDTO(dto board.DTO, item timeline.Evidence, conv convention.Convention) TimelineEvidenceDTO {
	out := TimelineEvidenceDTO{
		EvidenceID:      item.EvidenceID,
		Kind:            string(item.Kind),
		Layer:           sourceLayerID(item.Layer),
		Cycle:           string(item.Cycle),
		RoleID:          roleID(item.Role),
		Role:            lexicon.Vietnamese.Role(item.Role),
		BranchID:        branchID(item.Branch),
		Branch:          lexicon.Vietnamese.Branch(item.Branch),
		RelationToTopic: string(item.RelationToTopic),
		EffectClass:     item.Effect,
		Weight:          item.Weight,
	}
	if item.Star != canon.StarNone {
		out.StarID = starIDString(item.Star)
		out.Star = lexicon.Vietnamese.Star(conv.Registry, item.Star)
		out.StarClass = starClassID(item.StarClass)
	}
	if item.Kind == timeline.FactTransform {
		out.TransformID = transformID(item.Transform)
		out.Transform = lexicon.Vietnamese.Transform(item.Transform)
		out.EffectClass = transformEffectClass(item.Transform)
		out.From = timelinePalaceRef(dto, item.FromRole, item.FromBranch)
		out.To = timelinePalaceRef(dto, item.ToRole, item.ToBranch)
	}
	return out
}

func timelinePalaceRef(dto board.DTO, role canon.PalaceRole, branch canon.Branch) PalaceRefDTO {
	if int(branch) >= 0 && int(branch) < len(dto.Cells) {
		return palaceRefFromCell(dto.Cells[branch], branch)
	}
	return PalaceRefDTO{
		RoleID:   roleID(role),
		Role:     lexicon.Vietnamese.Role(role),
		BranchID: branchID(branch),
		Branch:   lexicon.Vietnamese.Branch(branch),
	}
}

func (s *Server) callTransformsGet(args map[string]any) (CallResult, error) {
	nc, dto, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		return errorResult(err), nil
	}
	var view project.ChartView
	if t.Year > 0 {
		view, err = project.Project(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		dto, err = board.BuildView(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	}
	topicBranch, hasTopic, err := selectedBranch(nc, parsed)
	if err != nil {
		return errorResult(err), nil
	}
	if !hasTopic {
		topicBranch = nc.RoleAt[canon.RoleSelf]
	}
	topic := palaceRefFromCell(dto.Cells[topicBranch], topicBranch)
	source := strings.TrimSpace(parsed.Source)
	if source == "" {
		source = "all"
	}
	allow := func(layer string) bool {
		switch source {
		case "all":
			return true
		case "natal", "major_cycle", "annual", "palace_stem":
			return source == layer
		default:
			return false
		}
	}
	if source != "all" && source != "natal" && source != "major_cycle" && source != "annual" && source != "palace_stem" {
		return errorResult(fmt.Errorf("unknown transform source %q", parsed.Source)), nil
	}

	lines := make([]TransformLineDTO, 0, 12)
	if allow("natal") {
		lines = append(lines, s.transformLinesForGroup(dto, canon.LayerNatal, nc.Subject.YearStem, nc.Subject.YearBranch, ansao.NatalTuHoa(nc.Subject.YearStem), topicBranch)...)
	}
	if allow("palace_stem") {
		lines = append(lines, s.palaceStemTransformLinesForSource(nc, dto, topicBranch, topicBranch)...)
	}
	if t.Year > 0 && allow("major_cycle") {
		lines = append(lines, s.transformLinesForGroup(dto, canon.LayerMajorCycle, view.Cycles.Major.Stem, view.Cycles.Major.Palace, ansao.MajorCycleTuHoa(view.Cycles.Major.Stem), topicBranch)...)
	}
	if t.Year > 0 && allow("annual") {
		yearStem, yearBranch := calendar.YearStemBranch(t.Year)
		lines = append(lines, s.transformLinesForGroup(dto, canon.LayerAnnual, yearStem, yearBranch, ansao.AnnualTuHoa(t.Year), topicBranch)...)
	}

	summary := TransformSummaryDTO{
		IncomingToTopic:     []TransformLineDTO{},
		OutgoingFromTopic:   []TransformLineDTO{},
		HitsTopicViewingSet: []TransformLineDTO{},
		MajorBlockers:       []TransformLineDTO{},
		MajorSupporters:     []TransformLineDTO{},
	}
	for _, line := range lines {
		if line.RelationToTopic == "focus" {
			summary.IncomingToTopic = append(summary.IncomingToTopic, line)
		}
		if line.From.BranchID == topic.BranchID {
			summary.OutgoingFromTopic = append(summary.OutgoingFromTopic, line)
		}
		if line.RelationToTopic == "focus" || line.RelationToTopic == "triad" || line.RelationToTopic == "opposition" {
			summary.HitsTopicViewingSet = append(summary.HitsTopicViewingSet, line)
		}
		if line.TransformID == "ky" {
			summary.MajorBlockers = append(summary.MajorBlockers, line)
		} else {
			summary.MajorSupporters = append(summary.MajorSupporters, line)
		}
	}
	payload := TransformsPayload{
		ID:      dto.Center.BuildHash,
		Topic:   topic,
		Lines:   lines,
		Summary: summary,
	}
	if t.Year > 0 {
		payload.Time = map[string]any{"year": t.Year}
	}
	return jsonResult(payload)
}

func (s *Server) callReadingContextGet(ctx context.Context, args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		return errorResult(err), nil
	}
	methodProfile := strings.TrimSpace(parsed.MethodProfile)
	if methodProfile == "" {
		methodProfile = "tam_hop_80_phi_tinh_20"
	}
	topic := strings.TrimSpace(rawTopicString(parsed.Topic))
	if topic == "" {
		topic = "general"
	}
	mode := strings.TrimSpace(parsed.Mode)
	if mode == "" {
		mode = classifyReadingRequest(topic, t, parsed.Question)
	}

	overviewResult, err := s.callOverviewGet(args)
	if err != nil {
		return CallResult{}, err
	}
	var overview OverviewPayload
	if err := decodeResultPayload(overviewResult, &overview); err != nil {
		return errorResult(err), nil
	}
	overviewMap := map[string]any{}
	if err := decodeResultPayload(overviewResult, &overviewMap); err != nil {
		return errorResult(err), nil
	}
	chartID := strings.TrimSpace(parsed.ChartID)
	if chartID == "" {
		chartID = overview.ID
	}

	reusedScopes := []string{}
	if parsed.ReuseMemory && s.analysisRepo != nil && chartID != "" {
		sections, err := s.analysisRepo.GetAnalysis(ctx, store.AnalysisQuery{ChartID: chartID})
		if err != nil {
			return errorResult(err), nil
		}
		for _, section := range sections {
			reusedScopes = append(reusedScopes, section.Scope)
		}
	}
	hasScope := func(scope string) bool {
		for _, got := range reusedScopes {
			if got == scope {
				return true
			}
		}
		return false
	}
	memory := ReadingMemoryDTO{
		BaselineFound:  hasScope("baseline.overview"),
		TopicFound:     topic != "general" && hasScope("topic."+topic+".natal"),
		TimeFound:      t.Year > 0 && (hasScope(fmt.Sprintf("time.%d.stack", t.Year)) || hasScope(fmt.Sprintf("time.%d", t.Year))),
		MissingContext: []string{},
		ReusedScopes:   reusedScopes,
	}
	if !memory.BaselineFound {
		memory.MissingContext = append(memory.MissingContext, "baseline.overview")
	}
	if topic != "general" && !memory.TopicFound {
		memory.MissingContext = append(memory.MissingContext, "topic."+topic+".natal")
	}
	if t.Year > 0 && !memory.TimeFound {
		memory.MissingContext = append(memory.MissingContext, fmt.Sprintf("time.%d.stack", t.Year))
		memory.MissingContext = append(memory.MissingContext, fmt.Sprintf("phi_tinh.%d.%s", t.Year, topic))
	}

	rootContext := map[string]any{
		"menh_tai_quan_di": overview.CoreSets.MenhTaiQuanDi,
		"than":             overview.CoreSets.Than,
		"phuc_duc":         overview.CoreSets.Fortune,
	}
	rootPalaceContext := func(role string) (map[string]any, error) {
		palaceArgs := cloneArgs(args)
		palaceArgs["role"] = role
		palaceArgs["include_phi_hoa"] = true
		delete(palaceArgs, "branch")
		delete(palaceArgs, "time")
		result, err := s.callPalaceContextGet(palaceArgs)
		if err != nil {
			return nil, err
		}
		context := map[string]any{}
		if err := decodeResultPayload(result, &context); err != nil {
			return nil, err
		}
		return context, nil
	}
	selfContext, err := rootPalaceContext("self")
	if err != nil {
		return errorResult(err), nil
	}
	healthContext, err := rootPalaceContext("health")
	if err != nil {
		return errorResult(err), nil
	}
	rootContext["self_context"] = selfContext
	rootContext["health_context"] = healthContext
	rootContext["tat_ach"] = healthContext
	rootContext["self"] = selfContext
	natalPatterns := []PatternMatchDTO{}
	if nc, dto, _, err := s.buildBoardWithArgs(args); err == nil {
		if natalView, err := project.NatalView(nc, s.conv); err == nil {
			for _, match := range pattern.Detect(natalView) {
				if len(natalPatterns) >= 20 {
					break
				}
				dtoMatch := s.patternMatchDTO(dto, natalView, match, topic, "natal")
				if len(dtoMatch.Evidence) == 0 {
					continue
				}
				natalPatterns = append(natalPatterns, dtoMatch)
			}
		}
	}
	topicContext := map[string]any{}
	contextArgs := cloneArgs(args)
	if role, ok := roleForTopic(topic); ok {
		contextArgs["role"] = roleID(role)
	}
	if topic != "general" {
		palaceResult, err := s.callPalaceContextGet(contextArgs)
		if err != nil {
			return CallResult{}, err
		}
		if err := decodeResultPayload(palaceResult, &topicContext); err != nil {
			return errorResult(err), nil
		}
	}
	var fullChartContext *FullChartContextDTO
	if mode == "full_chart_reading" {
		fullChartContext, err = s.fullChartContext(args)
		if err != nil {
			return errorResult(err), nil
		}
	}
	timeContext := map[string]any{}
	if t.Year > 0 {
		timeResult, err := s.callTimeLayersGet(contextArgs)
		if err != nil {
			return CallResult{}, err
		}
		if err := decodeResultPayload(timeResult, &timeContext); err != nil {
			return errorResult(err), nil
		}
	}
	phiTinh := map[string]any{"natal": []any{}, "major_cycle": []any{}, "annual": []any{}}
	transformResult, err := s.callTransformsGet(contextArgs)
	if err != nil {
		return CallResult{}, err
	}
	var transforms TransformsPayload
	if err := decodeResultPayload(transformResult, &transforms); err != nil {
		return errorResult(err), nil
	}
	for _, line := range transforms.Lines {
		switch line.SourceLayer {
		case "natal":
			phiTinh["natal"] = append(phiTinh["natal"].([]any), line)
		case "major_cycle":
			phiTinh["major_cycle"] = append(phiTinh["major_cycle"].([]any), line)
		case "annual":
			phiTinh["annual"] = append(phiTinh["annual"].([]any), line)
		}
	}
	knowledgeSuggestions := []string{"Tam Hợp Mệnh Tài Quan"}
	if topic != "general" {
		knowledgeSuggestions = append(knowledgeSuggestions, topic+" palace context")
	}
	if t.Year > 0 {
		knowledgeSuggestions = append(knowledgeSuggestions, fmt.Sprintf("annual %d Tứ Hóa", t.Year))
	}
	payload := ReadingContextPayload{
		ID: chartID,
		Request: ReadingRequestDTO{
			Question:      parsed.Question,
			Topic:         topic,
			RequestType:   mode,
			Mode:          mode,
			MethodProfile: methodProfile,
		},
		Memory:               memory,
		Overview:             overviewMap,
		RootContext:          rootContext,
		TopicContext:         topicContext,
		FullChartContext:     fullChartContext,
		TimeContext:          timeContext,
		PhiTinh:              phiTinh,
		Patterns:             patternMatchesToAny(natalPatterns),
		KnowledgeSuggestions: knowledgeSuggestions,
		Evidence:             append([]EvidenceDTO{{EvidenceID: "reading_context", Layer: "natal", Kind: "bundle"}}, overview.Evidence...),
	}
	return jsonResult(payload)
}

func (s *Server) fullChartContext(args map[string]any) (*FullChartContextDTO, error) {
	palaces := make([]PalaceContextPayload, 0, canon.RoleCount)
	for i := 0; i < canon.RoleCount; i++ {
		role := canon.PalaceRole(i)
		palaceArgs := cloneArgs(args)
		palaceArgs["role"] = roleID(role)
		palaceArgs["include_phi_hoa"] = true
		delete(palaceArgs, "branch")
		// Full-chart core context is natal. Time layers are returned separately.
		delete(palaceArgs, "time")
		result, err := s.callPalaceContextGet(palaceArgs)
		if err != nil {
			return nil, err
		}
		var palace PalaceContextPayload
		if err := decodeResultPayload(result, &palace); err != nil {
			return nil, err
		}
		palaces = append(palaces, palace)
	}
	return &FullChartContextDTO{Palaces: palaces}, nil
}

func (s *Server) callAnalysisValidate(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	evidence := map[string]bool{}
	for _, ref := range parsed.EvidenceRefs {
		evidence[strings.TrimSpace(ref)] = true
	}
	missing := []string{}
	for _, check := range parsed.RequiredChecks {
		check = strings.TrimSpace(check)
		if check == "" {
			continue
		}
		if !evidence[check] {
			missing = append(missing, check)
		}
	}
	draft := strings.TrimSpace(parsed.Draft)
	lower := strings.ToLower(draft)
	normalizedDraft := normalizeSearch(draft)
	question := normalizeSearch(parsed.Question)
	topic := strings.ToLower(strings.TrimSpace(rawTopicString(parsed.Topic)))
	t, _ := timeCoordFromArgs(parsed, false)
	mode := strings.ToLower(strings.TrimSpace(parsed.Mode))
	if mode == "" {
		mode = classifyReadingRequest(topic, t, parsed.Question)
	}
	hasText := func(tokens ...string) bool {
		for _, token := range tokens {
			if strings.Contains(normalizedDraft, normalizeSearch(token)) {
				return true
			}
		}
		return false
	}
	hasEvidence := func(tokens ...string) bool {
		for _, token := range tokens {
			if evidence[strings.TrimSpace(token)] {
				return true
			}
		}
		return false
	}
	missingSections := []string{}
	addMissingSection := func(section string) {
		for _, got := range missingSections {
			if got == section {
				return
			}
		}
		missingSections = append(missingSections, section)
	}
	layerMixing := []ValidationIssueDTO{}
	if strings.Contains(lower, "natal") && (strings.Contains(lower, "lưu niên") || strings.Contains(lower, "luu nien") || strings.Contains(lower, "annual")) {
		layerMixing = append(layerMixing, ValidationIssueDTO{Text: draft, Problem: "Time-layer term described as natal."})
	}
	if hasText("nguyên cục lưu niên", "nguyen cuc luu nien", "nguyên cục lưu nguyệt", "nguyen cuc luu nguyet", "nguyên cục nhật hạn", "nguyen cuc nhat han") {
		layerMixing = append(layerMixing, ValidationIssueDTO{Text: draft, Problem: "Temporary timing layer is merged into the natal/core label."})
	}
	overclaims := []ValidationIssueDTO{}
	for _, token := range []string{"guarantee", "guarantees", "definitely", "certainly", "disaster", "fatal", "will happen", "chắc chắn", "chac chan", "nhất định", "nhat dinh", "đảm bảo", "dam bao", "100%", "tai họa", "tai hoa"} {
		if strings.Contains(lower, token) {
			overclaims = append(overclaims, ValidationIssueDTO{Text: draft, Problem: "Absolute or fatalistic wording."})
			break
		}
	}
	unsupported := []ValidationIssueDTO{}
	if len(parsed.EvidenceRefs) == 0 && draft != "" {
		unsupported = append(unsupported, ValidationIssueDTO{Claim: draft, Reason: "No evidence references were provided."})
	}
	for _, token := range []string{"tool", "mcp", "chart_id", "build_hash", "engine", "validation", "validate", "baseline", "bộ nhớ", "bo nho"} {
		if strings.Contains(lower, token) {
			unsupported = append(unsupported, ValidationIssueDTO{Claim: token, Reason: "Internal workflow or implementation detail leaked into draft."})
			break
		}
	}

	characterRequest := topic == "personality" || topic == "character" || topic == "health" || hasText("tính cách", "tinh cach", "nội tâm", "noi tam", "cảm xúc", "cam xuc")
	if mode == "full_chart_reading" || characterRequest {
		if !hasText("Mệnh", "Menh") {
			addMissingSection("root.menh")
		}
		if !hasText("Tật Ách", "Tat Ach") {
			addMissingSection("root.tat_ach")
		}
	}
	if mode == "full_chart_reading" {
		if !hasText("Thân", "Than") {
			addMissingSection("root.than")
		}
		if !hasText("Phúc Đức", "Phuc Duc") {
			addMissingSection("root.phuc")
		}
		if !hasText("Mệnh Tài Quan Di", "Menh Tai Quan Di", "Tài Quan Di", "Tai Quan Di") {
			addMissingSection("root.menh_tai_quan_di")
		}
		if !hasText("12 cung", "mười hai cung", "muoi hai cung") && !hasEvidence("palaces.12") {
			addMissingSection("palaces.12")
		}
		if !hasText("khuyến nghị", "khuyen nghi", "lời khuyên", "loi khuyen") {
			addMissingSection("recommendation")
		}
	}
	if mode == "palace_reading" || mode == "topic_reading" {
		if !hasText("Mệnh", "Menh") && !hasText("Tật Ách", "Tat Ach") && !hasText("Thân", "Than") && !hasText("Phúc Đức", "Phuc Duc") && !hasEvidence("root.person_model") {
			addMissingSection("root.person_model")
		}
		if !hasText("khuyến nghị", "khuyen nghi", "lời khuyên", "loi khuyen") {
			addMissingSection("recommendation")
		}
	}
	if mode == "palace_reading" {
		if !hasText("cung tọa thủ", "cung toa thu", "cung được hỏi", "cung duoc hoi") && !hasEvidence("topic.target_palace") {
			addMissingSection("topic.target_palace")
		}
		if !hasText("tam phương", "tam phuong") && !hasEvidence("topic.viewing_set") {
			addMissingSection("topic.viewing_set")
		}
		if !hasText("đối cung", "doi cung") && !hasEvidence("topic.opposition") {
			addMissingSection("topic.opposition")
		}
	}
	if mode == "topic_reading" {
		if !hasText("cung trọng tâm", "cung trong tam", "cung chính", "cung chinh", "primary", "phụ", "phu") && !hasEvidence("topic.mapping") {
			addMissingSection("topic.mapping")
		}
		if !hasText("tam phương", "tam phuong", "đối cung", "doi cung") && !hasEvidence("topic.relations") {
			addMissingSection("topic.relations")
		}
	}

	timeRequested := mode == "timed_reading" || t.Year > 0 || strings.Contains(question, "nam") || strings.Contains(question, "thang") || strings.Contains(question, "hom nay") || strings.Contains(question, "today") || strings.Contains(question, "now")
	if timeRequested {
		if !hasText("Đại vận", "Dai van") && !hasEvidence("time.major_cycle") {
			addMissingSection("time.major_cycle")
		}
		if !hasText("Lưu niên", "Luu nien") && !hasEvidence("time.annual") {
			addMissingSection("time.annual")
		}
		if !hasText("Tiểu hạn", "Tieu han") && !hasEvidence("time.minor") {
			addMissingSection("time.minor")
		}
	}
	monthRequested := t.Month > 0 || strings.Contains(question, "thang") || strings.Contains(question, "luu nguyet") || strings.Contains(question, "this month")
	if monthRequested && !hasText("Lưu Nguyệt", "Luu Nguyet") && !hasEvidence("time.monthly") {
		addMissingSection("time.monthly")
	}
	dayRequested := t.Day > 0 || strings.Contains(question, "ngay") || strings.Contains(question, "hom nay") || strings.Contains(question, "today")
	if dayRequested && !hasText("Nhật Hạn", "Nhat Han") && !hasEvidence("time.daily") {
		addMissingSection("time.daily")
	}
	hourRequested := t.Hour > 0 || strings.Contains(question, "gio") || strings.Contains(question, "hour") || strings.Contains(question, "now")
	if hourRequested && !hasText("lưu thời", "luu thoi", "thời hạn", "thoi han", "hourly", "không hỗ trợ", "khong ho tro", "unsupported") {
		addMissingSection("time.hourly")
	}
	if (strings.Contains(question, "hom nay") || strings.Contains(question, "today") || strings.Contains(question, "now") || strings.Contains(question, "current")) && !hasEvidence("calendar.resolve") && !hasText("âm lịch", "am lich", "dương lịch", "duong lich") {
		addMissingSection("time.calendar_resolution")
	}

	if mode == "pattern_reading" {
		if !hasText("định nghĩa", "dinh nghia", "nghĩa là", "nghia la") && !hasEvidence("pattern.definition") {
			addMissingSection("pattern.definition")
		}
		if !hasText("chứng cứ", "chung cu", "vì", "vi") && !hasEvidence("pattern.evidence") {
			addMissingSection("pattern.evidence")
		}
		if !hasText("tác động", "tac dong", "biểu hiện", "bieu hien") && !hasEvidence("pattern.effect") {
			addMissingSection("pattern.effect")
		}
		if !hasText("phá cách", "pha cach", "làm yếu", "lam yeu", "modifier", "điều chỉnh", "dieu chinh") && !hasEvidence("pattern.modifiers") {
			addMissingSection("pattern.modifiers")
		}
	}
	if mode == "phi_hoa_reading" {
		if !hasText("nguồn", "nguon", "hóa", "hoa", "nhập cung", "nhap cung", "cơ chế", "co che") {
			addMissingSection("phi_hoa.mechanism")
		}
	}
	suggestions := []string{}
	if len(missing) > 0 {
		suggestions = append(suggestions, "Add evidence for required checks before finalizing.")
	}
	if len(missingSections) > 0 {
		suggestions = append(suggestions, "Add the missing mode-required sections before finalizing.")
	}
	if len(layerMixing) > 0 {
		suggestions = append(suggestions, "Separate natal structure from time activation labels.")
	}
	if len(overclaims) > 0 {
		suggestions = append(suggestions, "Use probabilistic language and avoid deterministic claims.")
	}
	status := "pass"
	if len(missing) > 0 || len(missingSections) > 0 || len(layerMixing) > 0 || len(overclaims) > 0 || len(unsupported) > 0 {
		status = "fail"
	}
	return jsonResult(AnalysisValidatePayload{
		Status:               status,
		MissingChecks:        missing,
		UnsupportedClaims:    unsupported,
		LayerMixing:          layerMixing,
		Overclaims:           overclaims,
		MissingSections:      missingSections,
		SuggestedCorrections: suggestions,
	})
}

func (s *Server) callPatternMatch(args map[string]any) (CallResult, error) {
	nc, dto, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		return errorResult(err), nil
	}
	scope := strings.TrimSpace(parsed.Scope)
	if scope == "" {
		scope = "natal"
	}
	if scope != "natal" && scope != "time" && scope != "natal_and_time" {
		return errorResult(fmt.Errorf("unknown pattern scope %q", parsed.Scope)), nil
	}
	var view project.ChartView
	layer := "natal"
	if t.Year > 0 && scope != "natal" {
		view, err = project.Project(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		dto, err = board.BuildView(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		layer = scope
	} else {
		view, err = project.NatalView(nc, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	}
	limit := parsed.Limit
	if limit <= 0 {
		limit = 20
	}
	topic := strings.TrimSpace(rawTopicString(parsed.Topic))
	if topic == "" {
		topic = "general"
	}
	matches := pattern.Detect(view)
	out := make([]PatternMatchDTO, 0, len(matches))
	for _, match := range matches {
		if len(out) >= limit {
			break
		}
		dtoMatch := s.patternMatchDTO(dto, view, match, topic, layer)
		if len(dtoMatch.Evidence) == 0 {
			continue
		}
		out = append(out, dtoMatch)
	}
	id := strings.TrimSpace(parsed.ChartID)
	if id == "" {
		id = dto.Center.BuildHash
	}
	return jsonResult(PatternMatchPayload{ID: id, Matches: out})
}

func transformBundle(lines []TransformLineDTO, source string) TransformBundleDTO {
	status := "incomplete"
	if len(lines) == canon.TransformCount {
		status = "complete"
	}
	return TransformBundleDTO{
		Status:   status,
		Source:   source,
		Expected: canon.TransformCount,
		Returned: len(lines),
		Lines:    lines,
	}
}

func (s *Server) patternMatchesForBranch(dto board.DTO, view project.ChartView, focus canon.Branch, topic string, layer string, limit int) []PatternMatchDTO {
	if limit <= 0 {
		limit = 20
	}
	matches := pattern.Detect(view)
	out := make([]PatternMatchDTO, 0, limit)
	seen := map[string]bool{}
	for _, match := range matches {
		if len(out) >= limit {
			break
		}
		if !patternTouchesBranch(match, focus) {
			continue
		}
		dtoMatch := s.patternMatchDTO(dto, view, match, topic, layer)
		if len(dtoMatch.Evidence) == 0 {
			continue
		}
		key := dtoMatch.PatternID + "|" + dtoMatch.FocusBranch + "|" + dtoMatch.RelationLens
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, dtoMatch)
	}
	return out
}

func patternTouchesBranch(match pattern.Match, focus canon.Branch) bool {
	if match.Focus == focus {
		return true
	}
	for _, branch := range match.Branches {
		if branch == focus {
			return true
		}
	}
	return false
}

func (s *Server) patternMatchDTO(dto board.DTO, view project.ChartView, match pattern.Match, topic string, layer string) PatternMatchDTO {
	relation := pattern.RelationKey(match.Relation)
	support := make([]PatternEvidenceDTO, 0, len(match.Branches)+len(match.Placements))
	for _, branch := range match.Branches {
		cell := dto.Cells[branch]
		support = append(support, PatternEvidenceDTO{
			EvidenceID: "pattern." + string(match.ID) + ".branch." + branchID(branch),
			RoleID:     roleID(canon.PalaceRole(cell.RoleID)),
			BranchID:   branchID(branch),
			Relation:   relation,
			Kind:       "palace",
		})
	}
	for _, placementIndex := range match.Placements {
		if placementIndex < 0 || placementIndex >= len(view.Effective) {
			continue
		}
		placement := view.Effective[placementIndex]
		cell := dto.Cells[placement.At]
		starID := starIDString(placement.ID)
		support = append(support, PatternEvidenceDTO{
			EvidenceID: "pattern." + string(match.ID) + ".placement." + strconv.Itoa(placementIndex),
			RoleID:     roleID(canon.PalaceRole(cell.RoleID)),
			BranchID:   branchID(placement.At),
			StarID:     starID,
			Layer:      sourceLayerID(placement.Source.Layer),
			Relation:   relation,
			Kind:       "star",
		})
	}
	focusBranch := match.Focus
	if int(focusBranch) < 0 || int(focusBranch) >= len(dto.Cells) {
		focusBranch = firstPatternBranch(match)
	}
	focusCell := dto.Cells[focusBranch]
	strength := "medium"
	if len(support) >= 4 {
		strength = "strong"
	} else if len(support) <= 1 {
		strength = "weak"
	}
	return PatternMatchDTO{
		PatternID:          string(match.ID),
		Name:               match.Name,
		Method:             "tam_hop",
		Layer:              layer,
		Topic:              topic,
		Classification:     patternClassification(match),
		FocusRole:          roleID(canon.PalaceRole(focusCell.RoleID)),
		FocusBranch:        branchID(focusBranch),
		RelationLens:       relation,
		Strength:           strength,
		Evidence:           support,
		SupportingEvidence: support,
		BreakingEvidence:   []PatternEvidenceDTO{},
		Cautions:           []string{"Check Mệnh, tam phương, Tuần/Triệt, and Phi Hóa before applying this pattern as a major claim."},
	}
}

func firstPatternBranch(match pattern.Match) canon.Branch {
	if len(match.Branches) > 0 {
		return match.Branches[0]
	}
	return canon.BranchTy
}

func patternClassification(match pattern.Match) string {
	key := normalizeSearch(string(match.ID) + " " + match.Name)
	for _, token := range []string{"pha", "khong", "kiep", "ky", "triet", "tuan", "co than", "qua tu", "hao", "tang mon", "bach ho", "da la", "kinh duong"} {
		if strings.Contains(key, token) {
			return "blockage"
		}
	}
	for _, token := range []string{"thai tue", "loc ton circle", "sinh vuong mo", "moc suy tuyet", "thai doi benh", "lam duong tu"} {
		if strings.Contains(key, token) {
			return "modifier"
		}
	}
	return "support"
}

func patternMatchesToAny(matches []PatternMatchDTO) []any {
	out := make([]any, 0, len(matches))
	for _, match := range matches {
		out = append(out, match)
	}
	return out
}

func (s *Server) palaceStemTransformLinesForSource(nc *chart.NatalChart, dto board.DTO, sourceBranch canon.Branch, topicBranch canon.Branch) []TransformLineDTO {
	lines := make([]TransformLineDTO, 0, canon.TransformCount)
	for _, flight := range dto.PhiHoa {
		if canon.Branch(flight.FromBranchID) != sourceBranch {
			continue
		}
		line, ok := s.palaceStemTransformLine(nc, dto, flight, topicBranch)
		if ok {
			lines = append(lines, line)
		}
	}
	sort.SliceStable(lines, func(i, j int) bool {
		return transformOrder(lines[i].TransformID) < transformOrder(lines[j].TransformID)
	})
	return lines
}

func (s *Server) palaceStemTransformLinesIncoming(nc *chart.NatalChart, dto board.DTO, targetBranch canon.Branch) []TransformLineDTO {
	lines := make([]TransformLineDTO, 0, canon.BranchCount)
	for _, flight := range dto.PhiHoa {
		if canon.Branch(flight.ToBranchID) != targetBranch {
			continue
		}
		line, ok := s.palaceStemTransformLine(nc, dto, flight, targetBranch)
		if ok {
			lines = append(lines, line)
		}
	}
	sort.SliceStable(lines, func(i, j int) bool {
		if lines[i].From.BranchID == lines[j].From.BranchID {
			return transformOrder(lines[i].TransformID) < transformOrder(lines[j].TransformID)
		}
		return lines[i].From.BranchID < lines[j].From.BranchID
	})
	return lines
}

func (s *Server) palaceStemTransformLine(nc *chart.NatalChart, dto board.DTO, flight board.PhiHoaDTO, topicBranch canon.Branch) (TransformLineDTO, bool) {
	fromBranch := canon.Branch(flight.FromBranchID)
	toBranch := canon.Branch(flight.ToBranchID)
	if int(fromBranch) < 0 || int(fromBranch) >= len(dto.Cells) || int(toBranch) < 0 || int(toBranch) >= len(dto.Cells) {
		return TransformLineDTO{}, false
	}
	transform := canon.Transform(flight.TransformID)
	relation := relationToTopic(toBranch, topicBranch)
	strength := "weak"
	if relation == "focus" || relation == "triad" || relation == "opposition" {
		strength = "strong"
	} else if relation == "flanking" || relation == "harmony" {
		strength = "medium"
	}
	starRef := strconv.Itoa(int(flight.StarID))
	nodes := []string{}
	if star, _, ok := starDTOForID(dto, canon.StarID(flight.StarID)); ok {
		if star.ID != "" {
			starRef = star.ID
			nodes = append(nodes, star.ID)
		}
	}
	sourceStem := nc.Seats[fromBranch].Stem
	transformKey := transformID(transform)
	return TransformLineDTO{
		EvidenceID:      "transform.palace_stem." + branchID(fromBranch) + "." + stemID(sourceStem) + "." + starRef + "." + transformKey,
		SourceLayer:     "palace_stem",
		SourceStemID:    stemID(sourceStem),
		SourceStem:      lexicon.Vietnamese.Stem(sourceStem),
		TransformID:     transformKey,
		Transform:       flight.Transform,
		StarID:          starRef,
		Star:            flight.Star,
		From:            palaceRefFromCell(dto.Cells[fromBranch], fromBranch),
		To:              palaceRefFromCell(dto.Cells[toBranch], toBranch),
		RelationToTopic: relation,
		EffectClass:     transformEffectClass(transform),
		StrengthHint:    strength,
		Nodes:           nodes,
	}, true
}

func (s *Server) transformLinesForGroup(dto board.DTO, layer canon.SourceLayer, sourceStem canon.Stem, sourceBranch canon.Branch, transforms []chart.StarTransform, topicBranch canon.Branch) []TransformLineDTO {
	layerID := sourceLayerID(layer)
	from := palaceRefFromCell(dto.Cells[sourceBranch], sourceBranch)
	lines := make([]TransformLineDTO, 0, len(transforms))
	for _, starTransform := range transforms {
		star, targetBranch, ok := starDTOForID(dto, starTransform.Star)
		if !ok {
			continue
		}
		for transform := canon.TransformLoc; transform < canon.TransformCount; transform++ {
			if !starTransform.Bits.Has(layer, transform) {
				continue
			}
			relation := relationToTopic(targetBranch, topicBranch)
			strength := "weak"
			if relation == "focus" || relation == "triad" || relation == "opposition" {
				strength = "strong"
			} else if relation == "flanking" || relation == "harmony" {
				strength = "medium"
			}
			starID := star.ID
			if starID == "" {
				starID = strconv.Itoa(int(starTransform.Star))
			}
			starName := star.Name
			if starName == "" {
				starName = lexicon.Vietnamese.Star(s.conv.Registry, starTransform.Star)
			}
			line := TransformLineDTO{
				EvidenceID:      "transform." + layerID + "." + stemID(sourceStem) + "." + starID + "." + transformID(transform),
				SourceLayer:     layerID,
				SourceStemID:    stemID(sourceStem),
				SourceStem:      lexicon.Vietnamese.Stem(sourceStem),
				TransformID:     transformID(transform),
				Transform:       lexicon.Vietnamese.Transform(transform),
				StarID:          starID,
				Star:            starName,
				From:            from,
				To:              palaceRefFromCell(dto.Cells[targetBranch], targetBranch),
				RelationToTopic: relation,
				EffectClass:     transformEffectClass(transform),
				StrengthHint:    strength,
				Nodes:           []string{star.ID},
			}
			lines = append(lines, line)
		}
	}
	return lines
}

func timeCoordFromArgs(args chartArgs, required bool) (project.TimeCoord, error) {
	if args.Time == nil {
		if required {
			return project.TimeCoord{}, fmt.Errorf("time.year is required")
		}
		return project.TimeCoord{}, nil
	}
	return projectTimeCoordFromTimeArgs(*args.Time, required)
}

func projectTimeCoordFromTimeArgs(input timeArgs, required bool) (project.TimeCoord, error) {
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	calendarMode := strings.ToLower(strings.TrimSpace(input.Calendar))
	if mode == "" {
		mode = calendarMode
	}
	if mode == "" {
		mode = "engine_coord"
	}
	if mode == "relative" {
		relative := normalizeSearch(input.Relative)
		if relative == "" || relative == "today" || relative == "hom nay" || relative == "now" || relative == "bay gio" || relative == "current" || relative == "this month" || relative == "thang nay" {
			mode = "current"
		}
	}

	if mode == "current" {
		tz := strings.TrimSpace(input.Timezone)
		if tz == "" {
			tz = "Asia/Ho_Chi_Minh"
		}
		loc, err := time.LoadLocation(tz)
		if err != nil {
			return project.TimeCoord{}, fmt.Errorf("time.timezone %q is unknown", tz)
		}
		now := time.Now().In(loc)
		lunar := calendar.SolarToLunar(now.Day(), int(now.Month()), now.Year())
		input.Year = lunar.Year
		input.Month = lunar.Month
		input.Day = lunar.Day
		input.Hour = now.Hour()
		mode = "engine_coord"
	}

	if mode == "solar" {
		if input.Year <= 0 {
			return project.TimeCoord{}, fmt.Errorf("time.year is required for solar projection")
		}
		if input.Month != 0 || input.Day != 0 {
			if input.Month == 0 || input.Day == 0 {
				return project.TimeCoord{}, fmt.Errorf("time.month and time.day are both required for solar projection conversion")
			}
			if !validSolarDate(input.Day, input.Month, input.Year) {
				return project.TimeCoord{}, fmt.Errorf("time solar date is invalid")
			}
			lunar := calendar.SolarToLunar(input.Day, input.Month, input.Year)
			input.Year = lunar.Year
			input.Month = lunar.Month
			input.Day = lunar.Day
		}
		mode = "engine_coord"
	}

	if mode != "engine_coord" && mode != "lunar" {
		return project.TimeCoord{}, fmt.Errorf("time.calendar must be solar, lunar, or engine_coord")
	}
	t := project.TimeCoord{Year: input.Year}
	if required && t.Year <= 0 {
		return project.TimeCoord{}, fmt.Errorf("time.year is required")
	}
	if t.Year < 0 {
		return project.TimeCoord{}, fmt.Errorf("time.year must be positive")
	}
	if input.Month < 0 || input.Month > 12 {
		return project.TimeCoord{}, fmt.Errorf("time.month must be between 1 and 12")
	}
	if input.Day < 0 || input.Day > 30 {
		return project.TimeCoord{}, fmt.Errorf("time.day must be between 1 and 30")
	}
	if input.Day > 0 && input.Month == 0 {
		return project.TimeCoord{}, fmt.Errorf("time.day requires time.month")
	}
	if input.Hour < 0 || input.Hour > 23 {
		return project.TimeCoord{}, fmt.Errorf("time.hour must be between 0 and 23")
	}
	t.Month = uint8(input.Month)
	t.Day = uint8(input.Day)
	t.Hour = uint8(input.Hour)
	return t, nil
}

func (s *Server) callNodeGet(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	nodeID := strings.TrimSpace(parsed.NodeID)
	if nodeID == "" {
		return errorResult(fmt.Errorf("node_id is required")), nil
	}
	id, graph, err := s.buildGraph(args)
	if err != nil {
		return errorResult(err), nil
	}
	for _, node := range graph.Nodes {
		if node.ID != nodeID {
			continue
		}
		edges := make([]board.GraphEdgeDTO, 0)
		for _, edge := range graph.Edges {
			if edge.From == nodeID || edge.To == nodeID {
				edges = append(edges, edge)
			}
		}
		return jsonResult(NodePayload{ID: id, Node: node, Edges: edges})
	}
	return errorResult(fmt.Errorf("node %q not found", nodeID)), nil
}

func (s *Server) callEntitySearch(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	queryText := rawQueryString(parsed.Query)
	query := normalizeSearch(queryText)
	if query == "" {
		return errorResult(fmt.Errorf("query is required")), nil
	}
	_, graph, err := s.buildGraph(args)
	if err != nil {
		return errorResult(err), nil
	}
	limit := parsed.Limit
	if limit <= 0 {
		limit = 10
	}
	results := []EntitySearchResult{}
	for _, node := range graph.Nodes {
		haystack := normalizeSearch(strings.Join([]string{
			node.ID,
			node.Kind,
			node.Label,
			node.Branch,
			node.Role,
			node.Star,
			node.Pattern,
			node.PatternNarrative,
		}, " "))
		if !strings.Contains(haystack, query) {
			continue
		}
		results = append(results, EntitySearchResult{NodeID: node.ID, Kind: node.Kind, Label: node.Label, Reason: "label"})
		if len(results) >= limit {
			break
		}
	}
	return jsonResult(EntitySearchPayload{Query: queryText, Results: results})
}

func (s *Server) callPlacementExplain(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	nodeID := strings.TrimSpace(parsed.NodeID)
	if nodeID == "" {
		return errorResult(fmt.Errorf("node_id is required")), nil
	}
	_, graph, err := s.buildGraph(args)
	if err != nil {
		return errorResult(err), nil
	}
	for _, node := range graph.Nodes {
		if node.ID != nodeID {
			continue
		}
		if node.Kind != "placement" {
			return errorResult(fmt.Errorf("node %q is not a placement", nodeID)), nil
		}
		parts := []string{node.Star}
		if node.Branch != "" {
			parts = append(parts, "an tại cung "+node.Branch)
		}
		if node.Layer != "" {
			parts = append(parts, "thuộc lớp "+node.Layer)
		}
		if node.Transform != "" {
			parts = append(parts, "mang "+node.Transform)
		}
		return jsonResult(PlacementExplainPayload{ID: nodeID, Node: node, Text: strings.Join(parts, ", ") + "."})
	}
	return errorResult(fmt.Errorf("node %q not found", nodeID)), nil
}

func (s *Server) callKnowledgeSearch(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	queryText := rawQueryString(parsed.Query)
	if strings.TrimSpace(queryText) == "" {
		return errorResult(fmt.Errorf("query is required")), nil
	}
	limit := parsed.Limit
	if limit <= 0 {
		limit = 5
	}
	if s.knowledgeSearcher == nil {
		return jsonResult(KnowledgeSearchPayload{Query: queryText})
	}
	results, err := s.knowledgeSearcher.Search(context.Background(), queryText, limit)
	if err != nil {
		return errorResult(err), nil
	}
	out := make([]KnowledgeResult, 0, len(results))
	for _, result := range results {
		out = append(out, KnowledgeResult{
			Source:   result.Source,
			Title:    result.Title,
			Snippet:  result.Snippet,
			Score:    result.Score,
			Metadata: result.Metadata,
		})
	}
	return jsonResult(KnowledgeSearchPayload{Query: queryText, Results: out})
}

func (s *Server) callCalendarResolve(args map[string]any) (CallResult, error) {
	parsed, err := decodeTimeArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	mode := strings.ToLower(strings.TrimSpace(parsed.Mode))
	if mode == "" {
		mode = strings.ToLower(strings.TrimSpace(parsed.Calendar))
	}
	if mode == "" {
		mode = "solar"
	}
	tz := strings.TrimSpace(parsed.Timezone)
	if tz == "" {
		tz = "Asia/Ho_Chi_Minh"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return errorResult(fmt.Errorf("calendar.resolve: unknown timezone %q", tz)), nil
	}

	solarDay, solarMonth, solarYear := parsed.Day, parsed.Month, parsed.Year
	hour, minute := parsed.Hour, parsed.Minute
	lunar := calendar.LunarDate{Day: parsed.Day, Month: parsed.Month, Year: parsed.Year, Leap: parsed.LeapMonth}
	source := mode
	relative := normalizeSearch(parsed.Relative)
	relativeGranularity := ""
	if mode == "relative" {
		relativeGranularity = calendarRelativeGranularity(relative)
	}
	if mode == "relative" && relativeGranularity != "" {
		mode = "current"
	}

	switch mode {
	case "current":
		now := time.Now().In(loc)
		solarDay, solarMonth, solarYear = now.Day(), int(now.Month()), now.Year()
		hour, minute = now.Hour(), now.Minute()
		lunar = calendar.SolarToLunar(solarDay, solarMonth, solarYear)
	case "solar":
		if !validSolarDate(solarDay, solarMonth, solarYear) {
			return errorResult(fmt.Errorf("calendar.resolve: invalid solar date")), nil
		}
		if hour < 0 || hour > 23 {
			return errorResult(fmt.Errorf("calendar.resolve: hour must be between 0 and 23")), nil
		}
		if minute < 0 || minute > 59 {
			return errorResult(fmt.Errorf("calendar.resolve: minute must be between 0 and 59")), nil
		}
		lunar = calendar.SolarToLunar(solarDay, solarMonth, solarYear)
	case "lunar", "engine_coord":
		if lunar.Year <= 0 {
			return errorResult(fmt.Errorf("calendar.resolve: lunar year must be positive")), nil
		}
		if lunar.Month < 1 || lunar.Month > 12 {
			return errorResult(fmt.Errorf("calendar.resolve: lunar month must be between 1 and 12")), nil
		}
		if lunar.Day < 1 || lunar.Day > 30 {
			return errorResult(fmt.Errorf("calendar.resolve: lunar day must be between 1 and 30")), nil
		}
		solarDay, solarMonth, solarYear = lunar.ToSolar()
	default:
		return errorResult(fmt.Errorf("calendar.resolve: mode must be current, solar, lunar, engine_coord, or relative")), nil
	}

	yearStem, yearBranch := calendar.YearStemBranch(lunar.Year)
	hourBranch := calendar.HourBranch(hour)
	projection := timeArgs{
		Calendar:  "engine_coord",
		Timezone:  tz,
		Year:      lunar.Year,
		Month:     lunar.Month,
		Day:       lunar.Day,
		Hour:      hour,
		Minute:    minute,
		LeapMonth: lunar.Leap,
	}
	if relativeGranularity == "year" {
		projection.Month = 0
		projection.Day = 0
		projection.Hour = 0
		projection.Minute = 0
	} else if relativeGranularity == "month" {
		projection.Day = 0
		projection.Hour = 0
		projection.Minute = 0
	} else if relativeGranularity == "day" {
		projection.Hour = 0
		projection.Minute = 0
	}
	granularity := calendarGranularity(parsed, mode)
	if relativeGranularity != "" {
		granularity = relativeGranularity
	}
	payload := CalendarResolvePayload{
		Solar: CalendarDateDTO{
			Year:     solarYear,
			Month:    solarMonth,
			Day:      solarDay,
			Hour:     hour,
			Minute:   minute,
			Timezone: tz,
		},
		Lunar: CalendarDateDTO{
			Year:      lunar.Year,
			Month:     lunar.Month,
			Day:       lunar.Day,
			Hour:      hour,
			Minute:    minute,
			Timezone:  tz,
			LeapMonth: lunar.Leap,
		},
		CanChi: CalendarCanChiDTO{
			Year:         lexicon.Vietnamese.Stem(yearStem) + " " + lexicon.Vietnamese.Branch(yearBranch),
			YearStemID:   stemID(yearStem),
			YearBranchID: branchID(yearBranch),
			HourBranch:   lexicon.Vietnamese.Branch(hourBranch),
			HourBranchID: branchID(hourBranch),
		},
		ProjectionTime: projection,
		Granularity:    granularity,
		Source:         source,
	}
	return jsonResult(payload)
}

func decodeTimeArgs(args map[string]any) (timeArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return timeArgs{}, err
	}
	var parsed timeArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return timeArgs{}, err
	}
	return parsed, nil
}

func calendarGranularity(t timeArgs, mode string) string {
	relative := normalizeSearch(t.Relative)
	if strings.Contains(relative, "now") || strings.Contains(relative, "bay gio") || strings.Contains(relative, "gio nay") {
		return "hour"
	}
	if mode == "current" || t.Day > 0 {
		return "day"
	}
	if t.Month > 0 {
		return "month"
	}
	if t.Year > 0 {
		return "year"
	}
	return "none"
}

func calendarRelativeGranularity(relative string) string {
	switch relative {
	case "", "today", "hom nay", "current":
		return "day"
	case "now", "bay gio", "gio nay", "this hour", "hour":
		return "hour"
	case "this month", "thang nay", "current month", "month":
		return "month"
	case "this year", "nam nay", "current year", "year":
		return "year"
	default:
		return ""
	}
}

func (s *Server) callAnalysisGet(ctx context.Context, args map[string]any) (CallResult, error) {
	parsed, err := decodeAnalysisArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	sections, err := s.analysisRepo.GetAnalysis(ctx, store.AnalysisQuery{
		ChartID:    parsed.ChartID,
		EntityAddr: parsed.EntityAddr,
		Scope:      parsed.Scope,
		Time:       timeCoordFromAnalysisArgs(parsed),
	})
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(AnalysisPayload{Sections: sections})
}

func (s *Server) callAnalysisUpdate(ctx context.Context, args map[string]any) (CallResult, error) {
	if !s.analysisWritesEnabled {
		return errorResult(fmt.Errorf("analysis.update is disabled")), nil
	}
	parsed, err := decodeAnalysisArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	input := store.AnalysisInput{
		ChartID:    parsed.ChartID,
		EntityAddr: parsed.EntityAddr,
		Scope:      parsed.Scope,
		Time:       timeCoordFromAnalysisArgs(parsed),
		Locale:     parsed.Locale,
		Model:      parsed.Model,
		Title:      parsed.Title,
		Markdown:   parsed.Markdown,
		Refs:       parsed.Refs,
		Trace:      parsed.Trace,
		Status:     parsed.Status,
	}
	input.Signature = analysisSignature(input, s.conv.ID)
	section, err := s.analysisRepo.UpsertAnalysis(ctx, input)
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(AnalysisPayload{Sections: []store.AnalysisSection{section}})
}

func decodeAnalysisArgs(args map[string]any) (analysisArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return analysisArgs{}, err
	}
	var parsed analysisArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return analysisArgs{}, err
	}
	return parsed, nil
}

func timeCoordFromAnalysisArgs(args analysisArgs) project.TimeCoord {
	if args.Time == nil {
		return project.TimeCoord{}
	}
	return project.TimeCoord{
		Year:  args.Time.Year,
		Month: uint8(args.Time.Month),
		Day:   uint8(args.Time.Day),
		Hour:  uint8(args.Time.Hour),
	}
}

func analysisSignature(input store.AnalysisInput, convention canon.ConventionID) string {
	return store.AnalysisSignature(store.AnalysisSignatureInput{
		ChartID:       input.ChartID,
		EntityAddr:    input.EntityAddr,
		Scope:         input.Scope,
		Time:          input.Time,
		Locale:        input.Locale,
		ConventionRev: string(convention),
		EngineVersion: "m4",
		PromptVersion: analysis.SystemPromptVersion,
		Model:         input.Model,
	})
}

func normalizeSearch(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range value {
		switch r {
		case 'à', 'á', 'ạ', 'ả', 'ã', 'â', 'ầ', 'ấ', 'ậ', 'ẩ', 'ẫ', 'ă', 'ằ', 'ắ', 'ặ', 'ẳ', 'ẵ':
			r = 'a'
		case 'è', 'é', 'ẹ', 'ẻ', 'ẽ', 'ê', 'ề', 'ế', 'ệ', 'ể', 'ễ':
			r = 'e'
		case 'ì', 'í', 'ị', 'ỉ', 'ĩ':
			r = 'i'
		case 'ò', 'ó', 'ọ', 'ỏ', 'õ', 'ô', 'ồ', 'ố', 'ộ', 'ổ', 'ỗ', 'ơ', 'ờ', 'ớ', 'ợ', 'ở', 'ỡ':
			r = 'o'
		case 'ù', 'ú', 'ụ', 'ủ', 'ũ', 'ư', 'ừ', 'ứ', 'ự', 'ử', 'ữ':
			r = 'u'
		case 'ỳ', 'ý', 'ỵ', 'ỷ', 'ỹ':
			r = 'y'
		case 'đ':
			r = 'd'
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		b.WriteByte(' ')
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func snippet(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= 220 {
		return text
	}
	return text[:220]
}

func decodeChartArgs(args map[string]any) (chartArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return chartArgs{}, err
	}
	var parsed chartArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return chartArgs{}, err
	}
	return parsed, nil
}

func decodeTimelineSearchArgs(args map[string]any) (timelineSearchArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return timelineSearchArgs{}, err
	}
	var parsed timelineSearchArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return timelineSearchArgs{}, err
	}
	return parsed, nil
}

func timelineSearchRequest(nc *chart.NatalChart, args timelineSearchArgs, conv convention.Convention) (timeline.SearchRequest, error) {
	topicRole, err := timelineTopicRole(nc, args.Topic)
	if err != nil {
		return timeline.SearchRequest{}, err
	}
	query, err := timelineQuery(args.Query)
	if err != nil {
		return timeline.SearchRequest{}, err
	}
	return timeline.SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range: timeline.Range{
			Mode:       timeline.RangeMode(args.Range.Mode),
			FromAge:    args.Range.FromAge,
			ToAge:      args.Range.ToAge,
			FromYear:   args.Range.FromYear,
			ToYear:     args.Range.ToYear,
			FromMonth:  args.Range.FromMonth,
			ToMonth:    args.Range.ToMonth,
			FromDay:    args.Range.FromDay,
			ToDay:      args.Range.ToDay,
			FromHour:   args.Range.FromHour,
			ToHour:     args.Range.ToHour,
			AnchorYear: args.Range.AnchorYear,
			Direction:  args.Range.Direction,
			Years:      args.Range.Years,
		},
		Grain: timeline.Grain(args.Grain),
		Topic: timeline.Topic{Role: topicRole},
		Query: query,
		Return: timeline.ReturnOptions{
			Limit:           args.Return.Limit,
			IncludeEvidence: args.Return.IncludeEvidence,
			IncludeScores:   args.Return.IncludeScores,
			GroupBy:         args.Return.GroupBy,
		},
	}, nil
}

func timelineTopicRole(nc *chart.NatalChart, raw json.RawMessage) (canon.PalaceRole, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return canon.RoleSelf, nil
	}
	if value := strings.TrimSpace(rawTopicString(raw)); value != "" {
		return parseRole(value)
	}
	var topic struct {
		Role   string `json:"role"`
		Branch string `json:"branch"`
	}
	if err := json.Unmarshal(raw, &topic); err != nil {
		return 0, err
	}
	if strings.TrimSpace(topic.Role) != "" {
		return parseRole(topic.Role)
	}
	if strings.TrimSpace(topic.Branch) != "" {
		branch, err := parseBranch(topic.Branch)
		if err != nil {
			return 0, err
		}
		return nc.Seats[branch].Role, nil
	}
	return canon.RoleSelf, nil
}

func rawTopicString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return value
	}
	var topic struct {
		Role string `json:"role"`
	}
	if err := json.Unmarshal(raw, &topic); err == nil {
		return topic.Role
	}
	return ""
}

func rawQueryString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return value
	}
	return ""
}

func timelineQuery(args timelineQueryArgs) (timeline.Query, error) {
	must, err := timelineCriteria(args.Must)
	if err != nil {
		return timeline.Query{}, err
	}
	should, err := timelineCriteria(args.Should)
	if err != nil {
		return timeline.Query{}, err
	}
	mustNot, err := timelineCriteria(args.MustNot)
	if err != nil {
		return timeline.Query{}, err
	}
	return timeline.Query{
		Must:               must,
		Should:             should,
		MustNot:            mustNot,
		MinimumShouldMatch: args.MinimumShouldMatch,
	}, nil
}

func timelineCriteria(args []timelineCriterionArgs) ([]timeline.Criterion, error) {
	out := make([]timeline.Criterion, 0, len(args))
	for _, arg := range args {
		criterion, err := timelineCriterion(arg)
		if err != nil {
			return nil, err
		}
		out = append(out, criterion)
	}
	return out, nil
}

func timelineCriterion(arg timelineCriterionArgs) (timeline.Criterion, error) {
	criterion := timeline.Criterion{
		ID:          strings.TrimSpace(arg.ID),
		Kind:        timeline.CriterionKind(strings.TrimSpace(arg.Kind)),
		Weight:      arg.Weight,
		Cycle:       timeline.Cycle(strings.TrimSpace(arg.Cycle)),
		Mode:        timeline.ComboMode(strings.TrimSpace(arg.Mode)),
		By:          arg.By,
		MinStrength: strings.TrimSpace(arg.MinStrength),
		MinCount:    arg.MinCount,
	}
	if criterion.Kind == "" {
		return timeline.Criterion{}, fmt.Errorf("timeline: criterion kind is required")
	}
	if arg.Layer != "" {
		layer, err := parseTimelineLayer(arg.Layer)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.Layer = layer
		criterion.LayerSet = true
	}
	if arg.SourceLayer != "" {
		layer, err := parseTimelineLayer(arg.SourceLayer)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.SourceLayer = layer
		criterion.SourceLayerSet = true
	}
	if arg.TransformID != "" {
		transform, err := parseTimelineTransform(arg.TransformID)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.Transform = transform
		criterion.TransformSet = true
	}
	if arg.StarID != "" {
		star, err := parseTimelineStar(arg.StarID)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.Star = star
		criterion.StarSet = true
	}
	if len(arg.Stars) > 0 {
		criterion.Stars = make([]canon.StarID, 0, len(arg.Stars))
		for _, value := range arg.Stars {
			star, err := parseTimelineStar(value)
			if err != nil {
				return timeline.Criterion{}, err
			}
			criterion.Stars = append(criterion.Stars, star)
		}
	}
	if arg.Class != "" {
		class, err := parseTimelineStarClass(arg.Class)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.StarClass = class
		criterion.StarClassSet = true
	}
	var err error
	if criterion.Where, err = timelineSelector(arg.Where); err != nil {
		return timeline.Criterion{}, err
	}
	if criterion.From, err = timelineSelector(arg.From); err != nil {
		return timeline.Criterion{}, err
	}
	if criterion.To, err = timelineSelector(arg.To); err != nil {
		return timeline.Criterion{}, err
	}
	if criterion.Target, err = timelineSelector(arg.Target); err != nil {
		return timeline.Criterion{}, err
	}
	return criterion, nil
}

func timelineSelector(arg timelineSelectorArgs) (timeline.Selector, error) {
	roleValue := strings.TrimSpace(arg.Scope.Role)
	if roleValue == "" {
		roleValue = strings.TrimSpace(arg.Role)
	}
	branchValue := strings.TrimSpace(arg.Scope.Branch)
	if branchValue == "" {
		branchValue = strings.TrimSpace(arg.Branch)
	}
	selector := timeline.Selector{Relations: make([]timeline.Relation, 0, len(arg.Relations))}
	if roleValue != "" {
		role, err := parseRole(roleValue)
		if err != nil {
			return timeline.Selector{}, err
		}
		selector.Role = role
		selector.RoleSet = true
	}
	if branchValue != "" {
		branch, err := parseBranch(branchValue)
		if err != nil {
			return timeline.Selector{}, err
		}
		selector.Branch = branch
		selector.BranchSet = true
	}
	for _, value := range arg.Relations {
		relation, err := parseTimelineRelation(value)
		if err != nil {
			return timeline.Selector{}, err
		}
		selector.Relations = append(selector.Relations, relation)
	}
	return selector, nil
}

func parseTimelineLayer(value string) (canon.SourceLayer, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "natal":
		return canon.LayerNatal, nil
	case "major_cycle":
		return canon.LayerMajorCycle, nil
	case "annual":
		return canon.LayerAnnual, nil
	case "monthly":
		return canon.LayerMonthly, nil
	case "daily":
		return canon.LayerDaily, nil
	case "hourly":
		return canon.LayerHourly, nil
	case "minor_cycle":
		return canon.LayerMinorCycle, nil
	default:
		return 0, fmt.Errorf("timeline: unsupported source layer %q", value)
	}
}

func parseTimelineTransform(value string) (canon.Transform, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "loc", "hoa_loc", "hóa lộc":
		return canon.TransformLoc, nil
	case "quyen", "hoa_quyen", "hóa quyền":
		return canon.TransformQuyen, nil
	case "khoa", "hoa_khoa", "hóa khoa":
		return canon.TransformKhoa, nil
	case "ky", "hoa_ky", "hóa kỵ":
		return canon.TransformKy, nil
	default:
		return 0, fmt.Errorf("timeline: unknown transform_id %q", value)
	}
}

func parseTimelineRelation(value string) (timeline.Relation, error) {
	switch relation := timeline.Relation(strings.ToLower(strings.TrimSpace(value))); relation {
	case timeline.RelationFocus,
		timeline.RelationTriadForward,
		timeline.RelationTriadBackward,
		timeline.RelationTriad,
		timeline.RelationOpposition,
		timeline.RelationViewingSet,
		timeline.RelationLeftFlank,
		timeline.RelationRightFlank,
		timeline.RelationFlanking,
		timeline.RelationHarmony,
		timeline.RelationSameBranch,
		timeline.RelationSameRole,
		timeline.RelationAny:
		return relation, nil
	default:
		return "", fmt.Errorf("timeline: unknown relation %q", value)
	}
}

func parseTimelineStarClass(value string) (canon.StarKind, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "major":
		return canon.StarMajor, nil
	case "assist", "support":
		return canon.StarAssist, nil
	case "benefic":
		return canon.StarBenefic, nil
	case "malefic":
		return canon.StarMalefic, nil
	case "misc":
		return canon.StarMisc, nil
	default:
		return 0, fmt.Errorf("timeline: unknown star class %q", value)
	}
}

func parseTimelineStar(value string) (canon.StarID, error) {
	key := strings.ToLower(strings.TrimSpace(value))
	key = strings.TrimPrefix(key, "star:")
	if id, err := strconv.Atoi(key); err == nil {
		return canon.StarID(id), nil
	}
	if star, ok := timelineStarIDs()[key]; ok {
		return star, nil
	}
	return 0, fmt.Errorf("timeline: unknown star_id %q", value)
}

func timelineStarIDs() map[string]canon.StarID {
	return map[string]canon.StarID{
		"tu_vi":       canon.StarTuVi,
		"tuvi":        canon.StarTuVi,
		"thien_co":    canon.StarThienCo,
		"thai_duong":  canon.StarThaiDuong,
		"vu_khuc":     canon.StarVuKhuc,
		"thien_dong":  canon.StarThienDong,
		"liem_trinh":  canon.StarLiemTrinh,
		"thien_phu":   canon.StarThienPhu,
		"thai_am":     canon.StarThaiAm,
		"tham_lang":   canon.StarThamLang,
		"cu_mon":      canon.StarCuMon,
		"thien_tuong": canon.StarThienTuong,
		"thien_luong": canon.StarThienLuong,
		"that_sat":    canon.StarThatSat,
		"pha_quan":    canon.StarPhaQuan,
		"loc_ton":     canon.StarLocTon,
		"thai_tue":    canon.StarThaiTue,
		"tang_mon":    canon.StarTangMon,
		"bach_ho":     canon.StarBachHo,
		"kinh_duong":  canon.StarKinhDuong,
		"da_la":       canon.StarDaLa,
		"dia_khong":   canon.StarDiaKhong,
		"dia_kiep":    canon.StarDiaKiep,
		"hoa_tinh":    canon.StarHoaTinh,
		"linh_tinh":   canon.StarLinhTinh,
	}
}

func starIDString(star canon.StarID) string {
	switch star {
	case canon.StarTuVi:
		return "tu_vi"
	case canon.StarThienCo:
		return "thien_co"
	case canon.StarThaiDuong:
		return "thai_duong"
	case canon.StarVuKhuc:
		return "vu_khuc"
	case canon.StarThienDong:
		return "thien_dong"
	case canon.StarLiemTrinh:
		return "liem_trinh"
	case canon.StarThienPhu:
		return "thien_phu"
	case canon.StarThaiAm:
		return "thai_am"
	case canon.StarThamLang:
		return "tham_lang"
	case canon.StarCuMon:
		return "cu_mon"
	case canon.StarThienTuong:
		return "thien_tuong"
	case canon.StarThienLuong:
		return "thien_luong"
	case canon.StarThatSat:
		return "that_sat"
	case canon.StarPhaQuan:
		return "pha_quan"
	case canon.StarLocTon:
		return "loc_ton"
	case canon.StarThaiTue:
		return "thai_tue"
	case canon.StarTangMon:
		return "tang_mon"
	case canon.StarBachHo:
		return "bach_ho"
	case canon.StarKinhDuong:
		return "kinh_duong"
	case canon.StarDaLa:
		return "da_la"
	case canon.StarDiaKhong:
		return "dia_khong"
	case canon.StarDiaKiep:
		return "dia_kiep"
	case canon.StarHoaTinh:
		return "hoa_tinh"
	case canon.StarLinhTinh:
		return "linh_tinh"
	default:
		return fmt.Sprintf("star:%d", star)
	}
}

func starClassID(kind canon.StarKind) string {
	switch kind {
	case canon.StarMajor:
		return "major"
	case canon.StarAssist:
		return "assist"
	case canon.StarBenefic:
		return "benefic"
	case canon.StarMalefic:
		return "malefic"
	case canon.StarMisc:
		return "misc"
	default:
		return "unknown"
	}
}

func subjectFromArgs(args chartArgs) (chart.Subject, error) {
	if args.Hour < 0 || args.Hour > 23 {
		return chart.Subject{}, fmt.Errorf("hour must be between 0 and 23")
	}
	if args.Minute < 0 || args.Minute > 59 {
		return chart.Subject{}, fmt.Errorf("minute must be between 0 and 59")
	}
	mode := strings.ToLower(strings.TrimSpace(args.Calendar))
	if mode == "" {
		mode = "solar"
		if args.BirthDateIsSolar != nil && !*args.BirthDateIsSolar {
			mode = "lunar"
		}
	}
	switch mode {
	case "solar":
		if !validSolarDate(args.Day, args.Month, args.Year) {
			return chart.Subject{}, fmt.Errorf("invalid solar date")
		}
		return ansao.SubjectFromSolar(args.Day, args.Month, args.Year, args.Hour, args.Minute, args.Male), nil
	case "lunar":
		if args.Year <= 0 {
			return chart.Subject{}, fmt.Errorf("lunar year must be positive")
		}
		if args.Month < 1 || args.Month > 12 {
			return chart.Subject{}, fmt.Errorf("lunar month must be between 1 and 12")
		}
		if args.Day < 1 || args.Day > 30 {
			return chart.Subject{}, fmt.Errorf("lunar day must be between 1 and 30")
		}
		return ansao.SubjectFromLunar(args.Day, args.Month, args.Year, args.LeapMonth, args.Hour, args.Male), nil
	default:
		return chart.Subject{}, fmt.Errorf("calendar must be solar or lunar")
	}
}

func validSolarDate(day, month, year int) bool {
	if year <= 0 || month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Year() == year && int(t.Month()) == month && t.Day() == day
}

func roleID(role canon.PalaceRole) string {
	ids := [...]string{"self", "siblings", "spouse", "children", "wealth", "health", "travel", "friends", "career", "property", "fortune", "parents"}
	if int(role) < 0 || int(role) >= len(ids) {
		return ""
	}
	return ids[role]
}

func branchID(branch canon.Branch) string {
	ids := [...]string{"ty", "suu", "dan", "mao", "thin", "ti", "ngo", "mui", "than", "dau", "tuat", "hoi"}
	if int(branch) < 0 || int(branch) >= len(ids) {
		return ""
	}
	return ids[branch]
}

func stemID(stem canon.Stem) string {
	ids := [...]string{"giap", "at", "binh", "dinh", "mau", "ky", "canh", "tan", "nham", "quy"}
	if int(stem) < 0 || int(stem) >= len(ids) {
		return ""
	}
	return ids[stem]
}

func palaceRefFromCell(cell board.CellDTO, branch canon.Branch) PalaceRefDTO {
	return PalaceRefDTO{
		RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
		Role:     cell.Role,
		BranchID: branchID(branch),
		Branch:   cell.Branch,
	}
}

func palaceRefForRole(nc *chart.NatalChart, dto board.DTO, role canon.PalaceRole) PalaceRefDTO {
	branch := nc.RoleAt[role]
	return palaceRefFromCell(dto.Cells[branch], branch)
}

func viewingMemberFromCell(relation string, cell board.CellDTO, branch canon.Branch) ViewingMemberDTO {
	return ViewingMemberDTO{
		Relation: relation,
		RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
		Role:     cell.Role,
		BranchID: branchID(branch),
		Branch:   cell.Branch,
		Cell:     cell,
	}
}

func viewingSetMembers(dto board.DTO, set [4]canon.Branch) []ViewingMemberDTO {
	relations := []string{"focus", "triad_forward", "triad_backward", "opposition"}
	members := make([]ViewingMemberDTO, 0, len(set))
	for i, branch := range set {
		members = append(members, viewingMemberFromCell(relations[i], dto.Cells[branch], branch))
	}
	return members
}

func cyclePalaceDTO(kind string, dto board.DTO, cycle project.CycleOverlay) CyclePalaceDTO {
	cell := dto.Cells[cycle.Palace]
	start := int(cell.MajorAge)
	out := CyclePalaceDTO{
		Kind:     kind,
		RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
		Role:     cell.Role,
		BranchID: branchID(cycle.Palace),
		Branch:   cell.Branch,
		StemID:   stemID(cycle.Stem),
		Stem:     lexicon.Vietnamese.Stem(cycle.Stem),
		Cell:     cell,
	}
	if kind == "dai_van" && start > 0 {
		out.AgeRange = AgeRangeDTO{From: start, To: start + 9}
	}
	return out
}

func sourceLayerID(layer canon.SourceLayer) string {
	switch layer {
	case canon.LayerNatal:
		return "natal"
	case canon.LayerMajorCycle:
		return "major_cycle"
	case canon.LayerAnnual:
		return "annual"
	case canon.LayerMonthly:
		return "monthly"
	case canon.LayerDaily:
		return "daily"
	case canon.LayerHourly:
		return "hourly"
	case canon.LayerMinorCycle:
		return "minor_cycle"
	default:
		return "unknown"
	}
}

func transformID(transform canon.Transform) string {
	switch transform {
	case canon.TransformLoc:
		return "loc"
	case canon.TransformQuyen:
		return "quyen"
	case canon.TransformKhoa:
		return "khoa"
	case canon.TransformKy:
		return "ky"
	default:
		return "unknown"
	}
}

func transformOrder(id string) int {
	switch id {
	case "loc":
		return 0
	case "quyen":
		return 1
	case "khoa":
		return 2
	case "ky":
		return 3
	default:
		return 99
	}
}

func transformEffectClass(transform canon.Transform) string {
	switch transform {
	case canon.TransformLoc:
		return "opportunity"
	case canon.TransformQuyen:
		return "authority"
	case canon.TransformKhoa:
		return "reputation"
	case canon.TransformKy:
		return "blockage"
	default:
		return "mixed"
	}
}

func relationToTopic(target canon.Branch, topic canon.Branch) string {
	if target == topic {
		return "focus"
	}
	triad := chart.Triad(topic)
	if target == triad[1] || target == triad[2] {
		return "triad"
	}
	if target == chart.Opposition(topic) {
		return "opposition"
	}
	left, right := chart.Flanking(topic)
	if target == left || target == right {
		return "flanking"
	}
	if target == chart.Harmony(topic) {
		return "harmony"
	}
	return "unrelated"
}

func starDTOForID(dto board.DTO, starID canon.StarID) (board.StarDTO, canon.Branch, bool) {
	for i, cell := range dto.Cells {
		for _, star := range cell.Stars {
			if canon.StarID(star.StarID) == starID {
				return star, canon.Branch(i), true
			}
		}
	}
	return board.StarDTO{}, 0, false
}

func parseRole(value string) (canon.PalaceRole, error) {
	key := strings.ToLower(strings.TrimSpace(value))
	if key == "" {
		return canon.RoleSelf, nil
	}
	switch key {
	case "mệnh", "menh", "self":
		return canon.RoleSelf, nil
	case "huynh đệ", "huynhde", "siblings":
		return canon.RoleSiblings, nil
	case "phu thê", "phuthe", "spouse":
		return canon.RoleSpouse, nil
	case "tử tức", "tutuc", "children":
		return canon.RoleChildren, nil
	case "tài bạch", "taibach", "wealth":
		return canon.RoleWealth, nil
	case "tật ách", "tatach", "health":
		return canon.RoleHealth, nil
	case "thiên di", "thiendi", "travel":
		return canon.RoleTravel, nil
	case "nô bộc", "noboc", "friends":
		return canon.RoleFriends, nil
	case "quan lộc", "quanloc", "career":
		return canon.RoleCareer, nil
	case "điền trạch", "dientrach", "property":
		return canon.RoleProperty, nil
	case "phúc đức", "phucduc", "fortune":
		return canon.RoleFortune, nil
	case "phụ mẫu", "phumau", "parents":
		return canon.RoleParents, nil
	default:
		return 0, fmt.Errorf("unknown role %q", value)
	}
}

func parseRoleStrict(value string) (canon.PalaceRole, error) {
	if strings.TrimSpace(value) == "" {
		return 0, fmt.Errorf("role is required")
	}
	return parseRole(value)
}

func selectedBranch(nc *chart.NatalChart, args chartArgs) (canon.Branch, bool, error) {
	if strings.TrimSpace(args.Branch) != "" {
		branch, err := parseBranch(args.Branch)
		return branch, true, err
	}
	if strings.TrimSpace(args.Role) != "" {
		role, err := parseRoleStrict(args.Role)
		if err != nil {
			return 0, true, err
		}
		return nc.RoleAt[role], true, nil
	}
	return 0, false, nil
}

func roleForTopic(topic string) (canon.PalaceRole, bool) {
	switch strings.ToLower(strings.TrimSpace(topic)) {
	case "personality", "general", "self":
		return canon.RoleSelf, true
	case "career":
		return canon.RoleCareer, true
	case "wealth":
		return canon.RoleWealth, true
	case "relationship":
		return canon.RoleSpouse, true
	case "family":
		return canon.RoleParents, true
	case "health":
		return canon.RoleHealth, true
	case "children":
		return canon.RoleChildren, true
	case "property":
		return canon.RoleProperty, true
	case "friends":
		return canon.RoleFriends, true
	case "travel":
		return canon.RoleTravel, true
	case "education":
		return canon.RoleCareer, true
	case "timing":
		return canon.RoleSelf, true
	default:
		return 0, false
	}
}

func classifyReadingRequest(topic string, t project.TimeCoord, question string) string {
	topic = strings.ToLower(strings.TrimSpace(topic))
	normalized := normalizeSearch(question)
	for _, token := range []string{"correct", "wrong", "sai", "chinh sua", "sua lai", "phan bien", "kiem tra lai"} {
		if strings.Contains(normalized, token) {
			return "challenge_or_correction"
		}
	}
	for _, token := range []string{"khi nao", "bao gio", "nam nao", "dai van nao", "giai doan nao", "thoi diem", "tuong lai khi nao", "qua khu nam nao", "when"} {
		if strings.Contains(normalized, token) {
			return "reverse_timing_search"
		}
	}
	if questionRequestsKnowledgeMode(normalized) {
		return "knowledge_question"
	}
	for _, token := range []string{"phi hoa", "tu hoa phi tinh", "hoa ky bay", "hoa loc bay", "cung nao phi"} {
		if strings.Contains(normalized, token) {
			return "phi_hoa_reading"
		}
	}
	for _, token := range []string{"cach cuc", "pha cach", "pattern", "bo sao"} {
		if strings.Contains(normalized, token) {
			return "pattern_reading"
		}
	}
	for _, token := range []string{"luan toan bo", "toan bo la so", "tong quan day du", "luan 12 cung", "doc full chart", "full chart", "full la so", "tong luan"} {
		if strings.Contains(normalized, token) {
			return "full_chart_reading"
		}
	}
	if topic != "" && topic != "general" && t.Year > 0 {
		return "timed_reading"
	}
	if t.Year > 0 {
		return "timed_reading"
	}
	if questionMentionsPalace(normalized) {
		return "palace_reading"
	}
	if topic != "" && topic != "general" {
		return "topic_reading"
	}
	return "general_overview"
}

func questionRequestsKnowledgeMode(normalized string) bool {
	for _, token := range []string{"la gi", "y nghia", "giai thich", "meaning", "what is", "how to interpret", "anh huong sao"} {
		if strings.Contains(normalized, token) {
			return true
		}
	}
	return false
}

func questionMentionsPalace(normalized string) bool {
	for _, token := range []string{
		"cung menh", "cung phu mau", "cung phuc duc", "cung dien trach", "cung quan loc", "cung no boc", "cung thien di", "cung tat ach", "cung tai bach", "cung tu tuc", "cung phu the", "cung huynh de",
		"self palace", "career palace", "wealth palace", "spouse palace", "health palace", "parents palace", "property palace", "friends palace", "travel palace", "children palace", "siblings palace", "fortune palace",
	} {
		if strings.Contains(normalized, token) {
			return true
		}
	}
	return false
}

func branchFromArgs(nc *chart.NatalChart, args chartArgs) (canon.Branch, error) {
	branch, ok, err := selectedBranch(nc, args)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fmt.Errorf("role or branch is required")
	}
	return branch, nil
}

func parseBranch(value string) (canon.Branch, error) {
	key := strings.ToLower(strings.TrimSpace(value))
	switch key {
	case "tý", "ty":
		return canon.BranchTy, nil
	case "sửu", "suu":
		return canon.BranchSuu, nil
	case "dần", "dan":
		return canon.BranchDan, nil
	case "mão", "mao":
		return canon.BranchMao, nil
	case "thìn", "thin":
		return canon.BranchThin, nil
	case "tỵ", "ti":
		return canon.BranchTi, nil
	case "ngọ", "ngo":
		return canon.BranchNgo, nil
	case "mùi", "mui":
		return canon.BranchMui, nil
	case "thân", "than":
		return canon.BranchThan, nil
	case "dậu", "dau":
		return canon.BranchDau, nil
	case "tuất", "tuat":
		return canon.BranchTuat, nil
	case "hợi", "hoi":
		return canon.BranchHoi, nil
	default:
		return 0, fmt.Errorf("unknown branch %q", value)
	}
}

func jsonResult(v any) (CallResult, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return CallResult{}, err
	}
	return CallResult{Content: []Content{{Type: "text", Text: string(data)}}}, nil
}

func decodeResultPayload(result CallResult, out any) error {
	if result.IsError {
		if len(result.Content) > 0 {
			return fmt.Errorf("%s", result.Content[0].Text)
		}
		return fmt.Errorf("tool returned an error")
	}
	if len(result.Content) == 0 {
		return fmt.Errorf("tool returned no content")
	}
	return json.Unmarshal([]byte(result.Content[0].Text), out)
}

func errorResult(err error) CallResult {
	return CallResult{IsError: true, Content: []Content{{Type: "text", Text: err.Error()}}}
}

func cloneSchema(src map[string]any) map[string]any {
	clone := map[string]any{}
	for k, v := range src {
		clone[k] = v
	}
	props := map[string]any{}
	for k, v := range src["properties"].(map[string]any) {
		props[k] = v
	}
	clone["properties"] = props
	return clone
}

func cloneArgs(src map[string]any) map[string]any {
	clone := make(map[string]any, len(src))
	for k, v := range src {
		clone[k] = v
	}
	return clone
}

func readMessage(r *bufio.Reader) ([]byte, messageFrame, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return nil, messageFrameLine, err
	}
	if !bytes.HasPrefix(line, []byte("Content-Length:")) {
		return bytes.TrimSpace(line), messageFrameLine, nil
	}
	lengthText := strings.TrimSpace(strings.TrimPrefix(string(line), "Content-Length:"))
	length, err := strconv.Atoi(lengthText)
	if err != nil {
		return nil, messageFrameContentLength, err
	}
	for {
		line, err = r.ReadBytes('\n')
		if err != nil {
			return nil, messageFrameContentLength, err
		}
		if string(line) == "\r\n" || string(line) == "\n" {
			break
		}
	}
	msg := make([]byte, length)
	_, err = io.ReadFull(r, msg)
	return msg, messageFrameContentLength, err
}

func writeMessage(w io.Writer, msg []byte, frame messageFrame) error {
	if frame == messageFrameContentLength {
		if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(msg)); err != nil {
			return err
		}
		_, err := w.Write(msg)
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	_, err := w.Write([]byte("\n"))
	return err
}
