package pattern

import (
	"sync"
	"tuvi/internal/core/canon"
)

type ID string

const PatternSatPhaTham ID = "sat_pha_tham"

type RelationMode uint8

const (
	RelationConjunction RelationMode = iota
	RelationTriad
	RelationOpposition
	RelationViewingSet
)

// RelationKey returns the wire-safe identifier for a matched pattern relation.
func RelationKey(relation RelationMode) string {
	switch relation {
	case RelationConjunction:
		return "same_palace"
	case RelationTriad:
		return "triad"
	case RelationOpposition:
		return "opposition"
	case RelationViewingSet:
		return "viewing_set"
	default:
		return "unknown"
	}
}

type ScopeMode uint8

const (
	ScopeAny ScopeMode = iota
	ScopeNatal
	ScopeProjected
)

type AnchorMode uint8

const (
	AnchorMatchedBranches AnchorMode = iota
	AnchorFocus
)

type RequirementKind uint8

const (
	RequirementStar RequirementKind = iota
	RequirementAnyStar
	RequirementTransform
	RequirementMarker
	RequirementEmptyMajorPalace
	RequirementLifeStage
	RequirementExaltedSelfElement
	RequirementFocusBranch
	RequirementFocusRole
	RequirementRoleStar
	RequirementBodySeatStar
	RequirementNonEmptyMajorPalace
	RequirementStarTransform
)

type RequirementTarget uint8

const (
	TargetPool RequirementTarget = iota
	TargetFocus
)

type Requirement struct {
	Kind      RequirementKind
	Target    RequirementTarget
	Star      canon.StarID
	Stars     []canon.StarID
	Branches  []canon.Branch
	Role      canon.PalaceRole
	Transform canon.Transform
	Marker    canon.MarkerKind
	LifeStage canon.LifeStage
}

type Definition struct {
	ID        ID
	Name      string
	Required  []canon.StarID
	Excluded  []canon.StarID
	Relation  RelationMode
	Relations []RelationMode
	Scope     ScopeMode
	Anchor    AnchorMode

	Requirements  []Requirement
	Focus         []Requirement
	FocusExcluded []Requirement

	SpecialTags             []string
	RequiresKnowledgeSearch bool
	KnowledgeQueries        []string
	KnowledgeProfile        KnowledgeProfile
	InterpretationRisk      string
}

type KnowledgeProfile struct {
	PositiveTerms       []string
	BreakerTerms        []string
	ReverseTerms        []string
	RequiredAnswers     []string
	ReconciliationStyle string
}

var (
	projectedDefaultDefinitionsOnce sync.Once
	projectedDefaultDefinitions     []Definition
)

type Match struct {
	ID         ID
	Name       string
	Relation   RelationMode
	Focus      canon.Branch
	Branches   []canon.Branch
	Anchors    []canon.Branch
	Stars      []canon.StarID
	Placements []int

	Explanation []Explanation
}

type Explanation struct {
	Kind       RequirementKind
	Target     RequirementTarget
	Star       canon.StarID
	Stars      []canon.StarID
	Transform  canon.Transform
	Marker     canon.MarkerKind
	LifeStage  canon.LifeStage
	Branches   []canon.Branch
	Placements []int
	Matched    bool
}

type FocusMatch struct {
	Focus canon.Branch
	Match Match
}
