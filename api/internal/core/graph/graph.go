package graph

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
)

const ChartNodeID = "chart"

type NodeKind string

const (
	NodeChart     NodeKind = "chart"
	NodePalace    NodeKind = "palace"
	NodeRole      NodeKind = "role"
	NodePlacement NodeKind = "placement"
	NodeCycle     NodeKind = "cycle"
	NodeMarker    NodeKind = "marker"
	NodeTransform NodeKind = "transform"
	NodePattern   NodeKind = "pattern"
)

type Node struct {
	ID        string
	Kind      NodeKind
	Branch    canon.Branch
	Role      canon.PalaceRole
	Star      canon.StarID
	Layer     canon.SourceLayer
	Transform canon.Transform
	Pattern   pattern.ID

	PatternRelation    pattern.RelationMode
	PatternFocus       canon.Branch
	PatternExplanation []pattern.Explanation
}

type Edge struct {
	From string
	To   string
	Kind canon.RelationKind
}

type Graph struct {
	Nodes []Node
	Edges []Edge
}

func (g Graph) Node(id string) *Node {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i]
		}
	}
	return nil
}

func (g Graph) HasEdge(from, to string, kind canon.RelationKind) bool {
	for _, e := range g.Edges {
		if e.From == from && e.To == to && e.Kind == kind {
			return true
		}
	}
	return false
}

func PalaceNodeID(branch canon.Branch) string { return fmt.Sprintf("palace:%d", branch) }
func RoleNodeID(role canon.PalaceRole) string { return fmt.Sprintf("role:%d", role) }
func PlacementNodeID(index int) string        { return fmt.Sprintf("placement:%d", index) }
func CycleNodeID(layer canon.SourceLayer) string {
	return fmt.Sprintf("cycle:%d", layer)
}
func MarkerNodeID(index int) string { return fmt.Sprintf("marker:%d", index) }
func TransformNodeID(layer canon.SourceLayer, transform canon.Transform) string {
	return fmt.Sprintf("transform:%d:%d", layer, transform)
}
func PatternNodeID(id pattern.ID) string { return fmt.Sprintf("pattern:%s", id) }
func PatternMatchNodeID(match pattern.Match) string {
	return fmt.Sprintf(
		"pattern-match:%s:focus:%d:relation:%d:branches:%s:placements:%s",
		match.ID,
		match.Focus,
		match.Relation,
		branchIDList(match.Branches),
		intIDList(match.Placements),
	)
}

func ToGraph(view project.ChartView) Graph {
	return ToGraphWithPatterns(view, pattern.Detect(view))
}

func ToGraphWithPatterns(view project.ChartView, matches []pattern.Match) Graph {
	b := newBuilder()
	b.addNode(Node{ID: ChartNodeID, Kind: NodeChart})
	if view.Natal != nil {
		addPalaces(b, view)
		addBodySeat(b, view)
	}
	addBranchRelations(b)
	addPlacements(b, view)
	addCycles(b, view)
	addMarkers(b, view)
	addPatterns(b, matches)
	return b.graph
}

type builder struct {
	graph Graph
	nodes map[string]bool
	edges map[Edge]bool
}

func newBuilder() *builder {
	return &builder{nodes: map[string]bool{}, edges: map[Edge]bool{}}
}

func (b *builder) addNode(n Node) {
	if b.nodes[n.ID] {
		return
	}
	b.nodes[n.ID] = true
	b.graph.Nodes = append(b.graph.Nodes, n)
}

func (b *builder) addEdge(from, to string, kind canon.RelationKind) {
	e := Edge{From: from, To: to, Kind: kind}
	if b.edges[e] {
		return
	}
	b.edges[e] = true
	b.graph.Edges = append(b.graph.Edges, e)
}

func addPalaces(b *builder, view project.ChartView) {
	for _, seat := range view.Natal.Seats {
		palaceID := PalaceNodeID(seat.Branch)
		roleID := RoleNodeID(seat.Role)
		b.addNode(Node{ID: palaceID, Kind: NodePalace, Branch: seat.Branch, Role: seat.Role})
		b.addNode(Node{ID: roleID, Kind: NodeRole, Role: seat.Role})
		b.addEdge(ChartNodeID, palaceID, canon.EdgeContains)
		b.addEdge(palaceID, roleID, canon.EdgeHasRole)
	}
}

func addBodySeat(b *builder, view project.ChartView) {
	b.addEdge(ChartNodeID, PalaceNodeID(view.Natal.BodyAt), canon.EdgeBodySeat)
}

func addBranchRelations(b *builder) {
	for i := 0; i < canon.BranchCount; i++ {
		branch := canon.Branch(i)
		from := PalaceNodeID(branch)
		b.addEdge(from, PalaceNodeID(chart.Opposition(branch)), canon.EdgeOpposes)
		triad := chart.Triad(branch)
		b.addEdge(from, PalaceNodeID(triad[1]), canon.EdgeTriad)
		b.addEdge(from, PalaceNodeID(triad[2]), canon.EdgeTriad)
		b.addEdge(from, PalaceNodeID(chart.Harmony(branch)), canon.EdgeHarmonizes)
		left, right := chart.Flanking(branch)
		b.addEdge(from, PalaceNodeID(left), canon.EdgeFlanks)
		b.addEdge(from, PalaceNodeID(right), canon.EdgeFlanks)
	}
}

func addPlacements(b *builder, view project.ChartView) {
	for i, p := range view.Effective {
		id := PlacementNodeID(i)
		b.addNode(Node{ID: id, Kind: NodePlacement, Branch: p.At, Star: p.ID, Layer: p.Source.Layer})
		b.addEdge(PalaceNodeID(p.At), id, canon.EdgeContains)
		addTransformEdges(b, id, p.Transforms)
	}
}

func addTransformEdges(b *builder, placementID string, bits canon.TransformBits) {
	for layer := canon.LayerNatal; layer <= canon.LayerHourly; layer++ {
		for transform := canon.TransformLoc; transform < canon.TransformCount; transform++ {
			if !bits.Has(layer, transform) {
				continue
			}
			id := TransformNodeID(layer, transform)
			b.addNode(Node{ID: id, Kind: NodeTransform, Layer: layer, Transform: transform})
			b.addEdge(placementID, id, canon.EdgeTransforms)
		}
	}
}

func addCycles(b *builder, view project.ChartView) {
	for _, c := range []project.CycleOverlay{view.Cycles.Major, view.Cycles.Annual, view.Cycles.Minor, view.Cycles.Monthly, view.Cycles.Daily} {
		if c.Layer == canon.LayerNatal {
			continue
		}
		id := CycleNodeID(c.Layer)
		b.addNode(Node{ID: id, Kind: NodeCycle, Branch: c.Branch, Layer: c.Layer})
		b.addEdge(id, PalaceNodeID(c.Palace), canon.EdgeActivatedByCycle)
	}
}

func addMarkers(b *builder, view project.ChartView) {
	for i, marker := range view.Markers {
		id := MarkerNodeID(i)
		b.addNode(Node{ID: id, Kind: NodeMarker, Layer: marker.Source.Layer})
		for _, branch := range marker.Seats {
			b.addEdge(id, PalaceNodeID(branch), canon.EdgeAffectedByMarker)
		}
	}
}

func addPatterns(b *builder, matches []pattern.Match) {
	for _, match := range matches {
		id := PatternMatchNodeID(match)
		b.addNode(Node{
			ID:                 id,
			Kind:               NodePattern,
			Pattern:            match.ID,
			PatternRelation:    match.Relation,
			PatternFocus:       match.Focus,
			PatternExplanation: append([]pattern.Explanation(nil), match.Explanation...),
		})
		for _, branch := range patternAnchorBranches(match) {
			b.addEdge(id, PalaceNodeID(branch), canon.EdgeFormsPattern)
		}
		for _, placement := range match.Placements {
			b.addEdge(id, PlacementNodeID(placement), canon.EdgeSupportsPattern)
		}
	}
}

func patternAnchorBranches(match pattern.Match) []canon.Branch {
	if len(match.Anchors) > 0 {
		return match.Anchors
	}
	return match.Branches
}

func branchIDList(branches []canon.Branch) string {
	if len(branches) == 0 {
		return "none"
	}
	values := append([]canon.Branch(nil), branches...)
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(int(value))
	}
	return strings.Join(parts, ",")
}

func intIDList(values []int) string {
	if len(values) == 0 {
		return "none"
	}
	out := append([]int(nil), values...)
	sort.Ints(out)
	parts := make([]string, len(out))
	for i, value := range out {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}
