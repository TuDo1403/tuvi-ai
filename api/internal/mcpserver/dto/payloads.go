package dto

import (
	"tuvi/internal/board"
	"tuvi/internal/store"
)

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

// PatternKnowledgePayload is returned by knowledge.card.get/update.
type PatternKnowledgePayload struct {
	Cards []store.PatternKnowledgeCard `json:"cards"`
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

type CalendarProjectionDTO struct {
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

type CalendarResolvePayload struct {
	Solar          CalendarDateDTO       `json:"solar"`
	Lunar          CalendarDateDTO       `json:"lunar"`
	CanChi         CalendarCanChiDTO     `json:"can_chi"`
	ProjectionTime CalendarProjectionDTO `json:"projection_time"`
	Granularity    string                `json:"granularity"`
	Source         string                `json:"source"`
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
