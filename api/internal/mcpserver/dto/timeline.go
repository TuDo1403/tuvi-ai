package dto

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
