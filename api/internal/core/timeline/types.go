package timeline

import (
	"time"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

const EngineVersion = "timeline-m1"

type Grain string

const (
	GrainMajorCycle Grain = "major_cycle"
	GrainYear       Grain = "year"
	GrainMonth      Grain = "month"
	GrainDay        Grain = "day"
	GrainHour       Grain = "hour"
)

type RangeMode string

const (
	RangeAge      RangeMode = "age"
	RangeYear     RangeMode = "year"
	RangeRelative RangeMode = "relative"
	RangeLifetime RangeMode = "lifetime"
)

type Range struct {
	Mode       RangeMode
	FromAge    int
	ToAge      int
	FromYear   int
	ToYear     int
	FromMonth  int
	ToMonth    int
	FromDay    int
	ToDay      int
	FromHour   int
	ToHour     int
	AnchorYear int
	Direction  string
	Years      int
}

type Topic struct {
	Role canon.PalaceRole
}

type ReturnOptions struct {
	Limit           int
	IncludeEvidence bool
	IncludeScores   bool
	GroupBy         string
}

type SearchRequest struct {
	Chart      *chart.NatalChart
	Convention convention.Convention
	Range      Range
	Grain      Grain
	Topic      Topic
	Query      Query
	Return     ReturnOptions
	NowYear    int
}

type Query struct {
	Must               []Criterion
	Should             []Criterion
	MustNot            []Criterion
	MinimumShouldMatch int
}

type CriterionKind string

const (
	CriterionPlacement      CriterionKind = "placement"
	CriterionCombo          CriterionKind = "combo"
	CriterionStarClassCount CriterionKind = "star_class_count"
	CriterionTransform      CriterionKind = "transform"
	CriterionCycle          CriterionKind = "cycle"
	CriterionActivation     CriterionKind = "activation"
)

type Cycle string

const (
	CycleMajor   Cycle = "major_cycle"
	CycleAnnual  Cycle = "annual"
	CycleMinor   Cycle = "minor_cycle"
	CycleMonthly Cycle = "monthly"
	CycleDaily   Cycle = "daily"
)

type ComboMode string

const (
	ComboSamePalace         ComboMode = "same_palace"
	ComboSameBranch         ComboMode = "same_branch"
	ComboSameViewingSet     ComboMode = "same_viewing_set"
	ComboSameTriad          ComboMode = "same_triad"
	ComboSameOppositionAxis ComboMode = "same_opposition_axis"
)

type Criterion struct {
	ID     string
	Kind   CriterionKind
	Weight int

	Layer    canon.SourceLayer
	LayerSet bool

	SourceLayer    canon.SourceLayer
	SourceLayerSet bool

	Star    canon.StarID
	StarSet bool
	Stars   []canon.StarID

	StarClass    canon.StarKind
	StarClassSet bool
	MinCount     int

	Transform    canon.Transform
	TransformSet bool

	Cycle Cycle
	Mode  ComboMode

	Where  Selector
	From   Selector
	To     Selector
	Target Selector
	By     []string

	MinStrength string
}

type Selector struct {
	Role      canon.PalaceRole
	RoleSet   bool
	Branch    canon.Branch
	BranchSet bool
	Relations []Relation
}

type Relation string

const (
	RelationFocus         Relation = "focus"
	RelationTriadForward  Relation = "triad_forward"
	RelationTriadBackward Relation = "triad_backward"
	RelationTriad         Relation = "triad"
	RelationOpposition    Relation = "opposition"
	RelationViewingSet    Relation = "viewing_set"
	RelationLeftFlank     Relation = "left_flank"
	RelationRightFlank    Relation = "right_flank"
	RelationFlanking      Relation = "flanking"
	RelationHarmony       Relation = "harmony"
	RelationSameBranch    Relation = "same_branch"
	RelationSameRole      Relation = "same_role"
	RelationAny           Relation = "any"
	RelationUnrelated     Relation = "unrelated"
)

type FactKind string

const (
	FactCycle     FactKind = "cycle"
	FactPlacement FactKind = "placement"
	FactTransform FactKind = "transform"
)

type PeriodKey struct {
	Kind  Grain
	Year  int
	Month int
	Day   int
	Hour  int
	Age   int

	MajorFromAge int
	MajorToAge   int
	MajorRole    canon.PalaceRole
	MajorBranch  canon.Branch
}

type Fact struct {
	ID     string
	Kind   FactKind
	Period PeriodKey

	Cycle Cycle
	Layer canon.SourceLayer

	Role      canon.PalaceRole
	Branch    canon.Branch
	Star      canon.StarID
	StarClass canon.StarKind

	Transform  canon.Transform
	FromRole   canon.PalaceRole
	FromBranch canon.Branch
	ToRole     canon.PalaceRole
	ToBranch   canon.Branch

	RelationToTopic Relation
	Strength        string
	Polarity        string
}

type IndexedPeriod struct {
	Key         PeriodKey
	Facts       []Fact
	ByKind      map[FactKind][]int
	ByStar      map[canon.StarID][]int
	ByRole      map[canon.PalaceRole][]int
	ByTransform map[canon.Transform][]int
	ByLayer     map[canon.SourceLayer][]int
}

type CriterionStatus string

const (
	CriterionMatched    CriterionStatus = "matched"
	CriterionNotMatched CriterionStatus = "not_matched"
)

type CriterionResult struct {
	CriterionID string
	Status      CriterionStatus
	Score       int
	EvidenceIDs []string
}

type Evidence struct {
	EvidenceID string
	Kind       FactKind
	Layer      canon.SourceLayer
	Cycle      Cycle

	Role   canon.PalaceRole
	Branch canon.Branch

	Star      canon.StarID
	StarClass canon.StarKind

	Transform       canon.Transform
	FromRole        canon.PalaceRole
	FromBranch      canon.Branch
	ToRole          canon.PalaceRole
	ToBranch        canon.Branch
	RelationToTopic Relation
	Effect          string
	Weight          int
}

type Match struct {
	MatchID      string
	Period       PeriodKey
	Score        int
	Confidence   string
	Polarity     string
	Criteria     []CriterionResult
	Evidence     []Evidence
	SummaryFacts []string
	Warnings     []string
}

type MajorCycleFacet struct {
	FromAge    int
	ToAge      int
	Role       canon.PalaceRole
	Branch     canon.Branch
	MatchCount int
	MaxScore   int
}

type Facets struct {
	ByMajorCycle []MajorCycleFacet
}

type SearchResult struct {
	ID          string
	SearchID    string
	Grain       Grain
	Range       Range
	Topic       Topic
	TopicRole   canon.PalaceRole
	TopicBranch canon.Branch
	Matches     []Match
	Facets      Facets
	CreatedAt   time.Time
}
