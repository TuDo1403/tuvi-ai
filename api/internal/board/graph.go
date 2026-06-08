package board

import (
	"strings"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	coregraph "tuvi/internal/core/graph"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
)

// GraphDTO is the localized graph payload used by read APIs and tools.
type GraphDTO struct {
	Nodes []GraphNodeDTO `json:"nodes"`
	Edges []GraphEdgeDTO `json:"edges"`
}

// GraphNodeDTO is a localized graph node with stable semantic IDs.
type GraphNodeDTO struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	Label     string  `json:"label"`
	BranchID  *uint8  `json:"branch_id,omitempty"`
	Branch    string  `json:"branch,omitempty"`
	RoleID    *uint8  `json:"role_id,omitempty"`
	Role      string  `json:"role,omitempty"`
	StarID    *uint16 `json:"star_id,omitempty"`
	Star      string  `json:"star,omitempty"`
	LayerID   *uint8  `json:"layer_id,omitempty"`
	Layer     string  `json:"layer,omitempty"`
	Prefix    string  `json:"prefix,omitempty"`
	Transform string  `json:"transform,omitempty"`
	PatternID string  `json:"pattern_id,omitempty"`
	Pattern   string  `json:"pattern,omitempty"`

	PatternMatchID     string                       `json:"pattern_match_id,omitempty"`
	PatternRelationID  *uint8                       `json:"pattern_relation_id,omitempty"`
	PatternRelation    string                       `json:"pattern_relation,omitempty"`
	PatternFocusID     *uint8                       `json:"pattern_focus_id,omitempty"`
	PatternFocus       string                       `json:"pattern_focus,omitempty"`
	PatternFocusAnchor bool                         `json:"pattern_focus_anchored,omitempty"`
	PatternNarrative   string                       `json:"pattern_narrative,omitempty"`
	PatternExplanation []GraphPatternExplanationDTO `json:"pattern_explanation,omitempty"`
}

// GraphEdgeDTO is a localized graph edge with the core relation ID preserved.
type GraphEdgeDTO struct {
	From   string `json:"from"`
	To     string `json:"to"`
	KindID uint8  `json:"kind_id"`
	Kind   string `json:"kind"`
	Label  string `json:"label"`
}

// GraphPatternExplanationDTO is localized evidence for why a pattern node matched.
type GraphPatternExplanationDTO struct {
	Text        string              `json:"text"`
	KindID      uint8               `json:"kind_id"`
	Kind        string              `json:"kind"`
	TargetID    uint8               `json:"target_id"`
	Target      string              `json:"target"`
	StarID      *uint16             `json:"star_id,omitempty"`
	Star        string              `json:"star,omitempty"`
	Stars       []GraphStarRefDTO   `json:"stars,omitempty"`
	TransformID *uint8              `json:"transform_id,omitempty"`
	Transform   string              `json:"transform,omitempty"`
	MarkerID    *uint8              `json:"marker_id,omitempty"`
	Marker      string              `json:"marker,omitempty"`
	LifeStageID *uint8              `json:"life_stage_id,omitempty"`
	LifeStage   string              `json:"life_stage,omitempty"`
	Branches    []GraphBranchRefDTO `json:"branches"`
	Placements  []int               `json:"placements,omitempty"`
	Matched     bool                `json:"matched"`
}

// GraphBranchRefDTO is a localized branch reference in a graph payload.
type GraphBranchRefDTO struct {
	ID   uint8  `json:"id"`
	Name string `json:"name"`
}

// GraphStarRefDTO is a localized star reference in a graph payload.
type GraphStarRefDTO struct {
	ID   uint16 `json:"id"`
	Name string `json:"name"`
}

// BuildGraph creates a localized graph DTO from a projected chart view.
func BuildGraph(view project.ChartView, conv convention.Convention) GraphDTO {
	g := coregraph.ToGraph(view)
	nodes := make([]GraphNodeDTO, 0, len(g.Nodes))
	for _, node := range g.Nodes {
		nodes = append(nodes, graphNodeDTO(node, conv))
	}
	edges := make([]GraphEdgeDTO, 0, len(g.Edges))
	for _, edge := range g.Edges {
		edges = append(edges, graphEdgeDTO(edge))
	}
	return GraphDTO{Nodes: nodes, Edges: edges}
}

func graphNodeDTO(node coregraph.Node, conv convention.Convention) GraphNodeDTO {
	lex := lexicon.Vietnamese
	dto := GraphNodeDTO{
		ID:   node.ID,
		Kind: string(node.Kind),
	}

	switch node.Kind {
	case coregraph.NodePalace:
		dto.BranchID = uint8Ptr(uint8(node.Branch))
		dto.Branch = lex.Branch(node.Branch)
		dto.RoleID = uint8Ptr(uint8(node.Role))
		dto.Role = lex.Role(node.Role)
	case coregraph.NodeRole:
		dto.RoleID = uint8Ptr(uint8(node.Role))
		dto.Role = lex.Role(node.Role)
	case coregraph.NodePlacement:
		dto.BranchID = uint8Ptr(uint8(node.Branch))
		dto.Branch = lex.Branch(node.Branch)
		dto.StarID = uint16Ptr(uint16(node.Star))
		dto.Star = lex.Star(conv.Registry, node.Star)
		dto.LayerID = uint8Ptr(uint8(node.Layer))
		dto.Layer = sourceLayerLabel(node.Layer)
		dto.Prefix = lex.SourcePrefix(node.Layer)
	case coregraph.NodeCycle:
		dto.BranchID = uint8Ptr(uint8(node.Branch))
		dto.Branch = lex.Branch(node.Branch)
		dto.LayerID = uint8Ptr(uint8(node.Layer))
		dto.Layer = sourceLayerLabel(node.Layer)
		dto.Prefix = lex.SourcePrefix(node.Layer)
	case coregraph.NodeMarker:
		dto.LayerID = uint8Ptr(uint8(node.Layer))
		dto.Layer = sourceLayerLabel(node.Layer)
		dto.Prefix = lex.SourcePrefix(node.Layer)
	case coregraph.NodeTransform:
		dto.LayerID = uint8Ptr(uint8(node.Layer))
		dto.Layer = sourceLayerLabel(node.Layer)
		dto.Prefix = lex.SourcePrefix(node.Layer)
		dto.Transform = lex.Transform(node.Transform)
	case coregraph.NodePattern:
		dto.PatternMatchID = node.ID
		dto.PatternID = string(node.Pattern)
		dto.Pattern = patternLabel(node.Pattern)
		dto.PatternRelationID = uint8Ptr(uint8(node.PatternRelation))
		dto.PatternRelation = patternRelationLabel(node.PatternRelation)
		dto.PatternFocusID = uint8Ptr(uint8(node.PatternFocus))
		dto.PatternFocus = lex.Branch(node.PatternFocus)
		dto.PatternFocusAnchor = pattern.IsFocusAnchored(node.Pattern)
		dto.PatternExplanation = graphPatternExplanationDTO(node.PatternExplanation, conv, lex)
		dto.PatternNarrative = patternNarrativeDTO(dto)
	}
	dto.Label = graphNodeLabel(node, dto)
	return dto
}

func graphPatternExplanationDTO(explanations []pattern.Explanation, conv convention.Convention, lex lexicon.Lexicon) []GraphPatternExplanationDTO {
	out := make([]GraphPatternExplanationDTO, 0, len(explanations))
	for _, explanation := range explanations {
		dto := GraphPatternExplanationDTO{
			KindID:     uint8(explanation.Kind),
			Kind:       patternRequirementKindLabel(explanation.Kind),
			TargetID:   uint8(explanation.Target),
			Target:     patternRequirementTargetLabel(explanation.Target),
			Branches:   graphBranchRefsDTO(explanation.Branches, lex),
			Placements: append([]int(nil), explanation.Placements...),
			Matched:    explanation.Matched,
		}
		if explanation.Star != canon.StarNone {
			dto.StarID = uint16Ptr(uint16(explanation.Star))
			dto.Star = lex.Star(conv.Registry, explanation.Star)
		}
		if len(explanation.Stars) > 0 {
			dto.Stars = graphStarRefsDTO(explanation.Stars, conv, lex)
		}
		switch explanation.Kind {
		case pattern.RequirementTransform:
			dto.TransformID = uint8Ptr(uint8(explanation.Transform))
			dto.Transform = lex.Transform(explanation.Transform)
		case pattern.RequirementMarker:
			dto.MarkerID = uint8Ptr(uint8(explanation.Marker))
			dto.Marker = lex.Marker(explanation.Marker)
		case pattern.RequirementLifeStage:
			dto.LifeStageID = uint8Ptr(uint8(explanation.LifeStage))
			dto.LifeStage = lex.LifeStage(explanation.LifeStage)
		}
		dto.Text = patternExplanationTextDTO(dto)
		out = append(out, dto)
	}
	return out
}

func patternNarrativeDTO(dto GraphNodeDTO) string {
	if dto.Pattern == "" {
		return ""
	}
	out := dto.Pattern
	if dto.PatternFocus != "" {
		out += " lập tại cung " + dto.PatternFocus
	}
	if dto.PatternRelation != "" {
		out += " theo quan hệ " + dto.PatternRelation
	}
	return out + "."
}

func patternExplanationTextDTO(e GraphPatternExplanationDTO) string {
	out := "Điều kiện"
	if e.Kind != "" {
		out += " " + e.Kind
	}
	branches := branchNamesDTO(e.Branches)
	if branches != "" {
		out += " tại " + branches
	}
	detail := patternExplanationDetailDTO(e)
	if detail != "" {
		out += ": " + detail
	}
	return out + "."
}

func patternExplanationDetailDTO(e GraphPatternExplanationDTO) string {
	switch {
	case e.Star != "" && len(e.Stars) > 0:
		return e.Star + " thuộc nhóm " + starNamesDTO(e.Stars)
	case e.Star != "":
		return e.Star
	case e.Transform != "":
		return e.Transform
	case e.Marker != "":
		return e.Marker
	case e.LifeStage != "":
		return e.LifeStage
	case len(e.Stars) > 0:
		return starNamesDTO(e.Stars)
	case e.Kind != "":
		return e.Target
	default:
		return ""
	}
}

func branchNamesDTO(branches []GraphBranchRefDTO) string {
	names := make([]string, 0, len(branches))
	for _, branch := range branches {
		if branch.Name != "" {
			names = append(names, branch.Name)
		}
	}
	return strings.Join(names, ", ")
}

func starNamesDTO(stars []GraphStarRefDTO) string {
	names := make([]string, 0, len(stars))
	for _, star := range stars {
		if star.Name != "" {
			names = append(names, star.Name)
		}
	}
	return strings.Join(names, ", ")
}

func graphBranchRefsDTO(branches []canon.Branch, lex lexicon.Lexicon) []GraphBranchRefDTO {
	out := make([]GraphBranchRefDTO, 0, len(branches))
	for _, branch := range branches {
		out = append(out, GraphBranchRefDTO{ID: uint8(branch), Name: lex.Branch(branch)})
	}
	return out
}

func graphStarRefsDTO(stars []canon.StarID, conv convention.Convention, lex lexicon.Lexicon) []GraphStarRefDTO {
	out := make([]GraphStarRefDTO, 0, len(stars))
	for _, star := range stars {
		if star == canon.StarNone {
			continue
		}
		out = append(out, GraphStarRefDTO{ID: uint16(star), Name: lex.Star(conv.Registry, star)})
	}
	return out
}

func graphNodeLabel(node coregraph.Node, dto GraphNodeDTO) string {
	switch node.Kind {
	case coregraph.NodeChart:
		return "Lá số"
	case coregraph.NodePalace:
		return dto.Branch
	case coregraph.NodeRole:
		return dto.Role
	case coregraph.NodePlacement:
		if dto.Prefix != "" {
			return dto.Prefix + " " + dto.Star
		}
		return dto.Star
	case coregraph.NodeCycle:
		return dto.Layer
	case coregraph.NodeMarker:
		if dto.Layer != "" {
			return "Mốc " + dto.Layer
		}
		return "Mốc hạn"
	case coregraph.NodeTransform:
		if dto.Prefix != "" {
			return dto.Prefix + " " + dto.Transform
		}
		return dto.Transform
	case coregraph.NodePattern:
		return dto.Pattern
	default:
		return node.ID
	}
}

func graphEdgeDTO(edge coregraph.Edge) GraphEdgeDTO {
	return GraphEdgeDTO{
		From:   edge.From,
		To:     edge.To,
		KindID: uint8(edge.Kind),
		Kind:   relationKind(edge.Kind),
		Label:  relationLabel(edge.Kind),
	}
}

func sourceLayerLabel(layer canon.SourceLayer) string {
	switch layer {
	case canon.LayerNatal:
		return "Bản mệnh"
	case canon.LayerMajorCycle:
		return "Đại vận"
	case canon.LayerAnnual:
		return "Lưu niên"
	case canon.LayerMonthly:
		return "Nguyệt hạn"
	case canon.LayerDaily:
		return "Nhật hạn"
	case canon.LayerHourly:
		return "Thời hạn"
	case canon.LayerMinorCycle:
		return "Tiểu hạn"
	default:
		return ""
	}
}

func relationKind(kind canon.RelationKind) string {
	switch kind {
	case canon.EdgeContains:
		return "contains"
	case canon.EdgeHasRole:
		return "has_role"
	case canon.EdgeBodySeat:
		return "body_seat"
	case canon.EdgeOpposes:
		return "opposes"
	case canon.EdgeTriad:
		return "triad"
	case canon.EdgeFlanks:
		return "flanks"
	case canon.EdgeHarmonizes:
		return "harmonizes"
	case canon.EdgeTransforms:
		return "transforms"
	case canon.EdgeActivatedByCycle:
		return "activated_by_cycle"
	case canon.EdgeAffectedByMarker:
		return "affected_by_marker"
	case canon.EdgeFormsPattern:
		return "forms_pattern"
	case canon.EdgeSupportsPattern:
		return "supports_pattern"
	default:
		return ""
	}
}

func relationLabel(kind canon.RelationKind) string {
	switch kind {
	case canon.EdgeContains:
		return "chứa"
	case canon.EdgeHasRole:
		return "an cung"
	case canon.EdgeBodySeat:
		return "an Thân"
	case canon.EdgeOpposes:
		return "xung chiếu"
	case canon.EdgeTriad:
		return "tam hợp"
	case canon.EdgeFlanks:
		return "giáp"
	case canon.EdgeHarmonizes:
		return "nhị hợp"
	case canon.EdgeTransforms:
		return "hóa"
	case canon.EdgeActivatedByCycle:
		return "kích hoạt"
	case canon.EdgeAffectedByMarker:
		return "ảnh hưởng"
	case canon.EdgeFormsPattern:
		return "lập cách"
	case canon.EdgeSupportsPattern:
		return "chứng cách"
	default:
		return ""
	}
}

func patternLabel(id pattern.ID) string {
	for _, def := range pattern.DefaultDefinitions() {
		if def.ID == id {
			return def.Name
		}
	}
	return string(id)
}

func patternRelationLabel(relation pattern.RelationMode) string {
	switch relation {
	case pattern.RelationConjunction:
		return "đồng cung"
	case pattern.RelationTriad:
		return "tam hợp"
	case pattern.RelationOpposition:
		return "xung chiếu"
	case pattern.RelationViewingSet:
		return "tam phương tứ chính"
	default:
		return ""
	}
}

func patternRequirementKindLabel(kind pattern.RequirementKind) string {
	switch kind {
	case pattern.RequirementStar:
		return "sao"
	case pattern.RequirementAnyStar:
		return "một trong các sao"
	case pattern.RequirementTransform:
		return "tứ hóa"
	case pattern.RequirementMarker:
		return "mốc"
	case pattern.RequirementEmptyMajorPalace:
		return "vô chính diệu"
	case pattern.RequirementLifeStage:
		return "vòng Trường Sinh"
	case pattern.RequirementExaltedSelfElement:
		return "đắc địa hợp hành"
	case pattern.RequirementFocusBranch:
		return "đúng cung"
	case pattern.RequirementFocusRole:
		return "đúng cung chức"
	case pattern.RequirementRoleStar:
		return "sao tại cung chức"
	case pattern.RequirementBodySeatStar:
		return "sao tại cung Thân"
	default:
		return ""
	}
}

func patternRequirementTargetLabel(target pattern.RequirementTarget) string {
	switch target {
	case pattern.TargetPool:
		return "vùng xét"
	case pattern.TargetFocus:
		return "cung trọng tâm"
	default:
		return ""
	}
}

func uint8Ptr(v uint8) *uint8 { return &v }

func uint16Ptr(v uint16) *uint16 { return &v }
