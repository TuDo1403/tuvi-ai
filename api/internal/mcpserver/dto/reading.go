package dto

import "tuvi/internal/store"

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
	PatternID               string               `json:"pattern_id"`
	Name                    string               `json:"name"`
	Method                  string               `json:"method"`
	Layer                   string               `json:"layer"`
	Topic                   string               `json:"topic"`
	Classification          string               `json:"classification"`
	FocusRole               string               `json:"focus_role,omitempty"`
	FocusBranch             string               `json:"focus_branch,omitempty"`
	RelationLens            string               `json:"relation_lens"`
	Strength                string               `json:"strength"`
	SpecialTags             []string             `json:"special_tags,omitempty"`
	RequiresKnowledgeSearch bool                 `json:"requires_knowledge_search"`
	KnowledgeQueries        []string             `json:"knowledge_queries,omitempty"`
	KnowledgeProfile        KnowledgeProfileDTO  `json:"knowledge_profile,omitempty"`
	InterpretationRisk      string               `json:"interpretation_risk,omitempty"`
	Evidence                []PatternEvidenceDTO `json:"evidence"`
	SupportingEvidence      []PatternEvidenceDTO `json:"supporting_evidence"`
	BreakingEvidence        []PatternEvidenceDTO `json:"breaking_evidence"`
	Cautions                []string             `json:"cautions"`
}

type KnowledgeProfileDTO struct {
	PositiveTerms       []string `json:"positive_terms,omitempty"`
	BreakerTerms        []string `json:"breaker_terms,omitempty"`
	ReverseTerms        []string `json:"reverse_terms,omitempty"`
	RequiredAnswers     []string `json:"required_answers,omitempty"`
	ReconciliationStyle string   `json:"reconciliation_style,omitempty"`
}

type PatternMatchPayload struct {
	ID      string            `json:"id"`
	Matches []PatternMatchDTO `json:"matches"`
}

// AnalysisPayload is returned by analysis.get and analysis.update.
type AnalysisPayload struct {
	Sections []store.AnalysisSection `json:"sections"`
}
