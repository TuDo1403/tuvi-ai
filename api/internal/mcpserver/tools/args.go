package tools

import (
	"encoding/json"

	"tuvi/internal/store"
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

type patternKnowledgeArgs struct {
	store.PatternKnowledgeCardInput
	PatternIDs []string `json:"pattern_ids"`
	Statuses   []string `json:"statuses"`
	Limit      int      `json:"limit"`
}
