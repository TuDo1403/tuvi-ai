package pattern

import (
	"fmt"
	"sort"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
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

func StarRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementStar, Target: TargetPool, Star: star}
}

func FocusStarRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementStar, Target: TargetFocus, Star: star}
}

func AnyStarRequirement(stars ...canon.StarID) Requirement {
	return Requirement{Kind: RequirementAnyStar, Target: TargetPool, Stars: append([]canon.StarID(nil), stars...)}
}

func FocusAnyStarRequirement(stars ...canon.StarID) Requirement {
	return Requirement{Kind: RequirementAnyStar, Target: TargetFocus, Stars: append([]canon.StarID(nil), stars...)}
}

func TransformRequirement(transform canon.Transform) Requirement {
	return Requirement{Kind: RequirementTransform, Target: TargetPool, Transform: transform}
}

func MarkerRequirement(marker canon.MarkerKind) Requirement {
	return Requirement{Kind: RequirementMarker, Target: TargetPool, Marker: marker}
}

func EmptyMajorPalaceRequirement() Requirement {
	return Requirement{Kind: RequirementEmptyMajorPalace, Target: TargetFocus}
}

func LifeStageRequirement(stage canon.LifeStage) Requirement {
	return Requirement{Kind: RequirementLifeStage, Target: TargetPool, LifeStage: stage}
}

func ExaltedSelfElementRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementExaltedSelfElement, Target: TargetFocus, Star: star}
}

func FocusBranchRequirement(branches ...canon.Branch) Requirement {
	return Requirement{Kind: RequirementFocusBranch, Target: TargetFocus, Branches: append([]canon.Branch(nil), branches...)}
}

func FocusRoleRequirement(role canon.PalaceRole) Requirement {
	return Requirement{Kind: RequirementFocusRole, Target: TargetFocus, Role: role}
}

func RoleStarRequirement(role canon.PalaceRole, star canon.StarID) Requirement {
	return Requirement{Kind: RequirementRoleStar, Target: TargetPool, Role: role, Star: star}
}

func BodySeatStarRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementBodySeatStar, Target: TargetPool, Star: star}
}

type Definition struct {
	ID        ID
	Name      string
	Required  []canon.StarID
	Excluded  []canon.StarID
	Relation  RelationMode
	Relations []RelationMode
	Scope     ScopeMode

	Requirements  []Requirement
	Focus         []Requirement
	FocusExcluded []Requirement
}

type Match struct {
	ID         ID
	Name       string
	Relation   RelationMode
	Focus      canon.Branch
	Branches   []canon.Branch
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

func DefaultDefinitions() []Definition {
	out := make([]Definition, len(defaultDefinitions))
	for i, def := range defaultDefinitions {
		out[i] = cloneDefinition(def)
	}
	return out
}

func Detect(view project.ChartView) []Match {
	return DetectWithDefinitions(view, defaultDefinitions)
}

func DetectByFocus(view project.ChartView) []FocusMatch {
	return DetectWithDefinitionsByFocus(view, defaultDefinitions)
}

func DetectWithDefinitions(view project.ChartView, definitions []Definition) []Match {
	focusMatches := DetectWithDefinitionsByFocus(view, definitions)
	var out []Match
	seen := map[string]bool{}
	// occurrence collapses matches of the same pattern over the same placements
	// that differ only by the relation lens used to detect them: a conjunct pair
	// (đồng cung) also satisfies the looser opposition/triad pool, which would
	// otherwise surface one occurrence several times (e.g. Lộc Mã Giao Trì shown
	// as both đồng cung and xung chiếu). We keep the tightest satisfied relation.
	occurrence := map[string]int{}
	for _, fm := range focusMatches {
		key := matchKey(fm.Match)
		if seen[key] {
			continue
		}
		seen[key] = true

		occKey := occurrenceKey(fm.Match)
		if i, ok := occurrence[occKey]; ok {
			if relationRank(fm.Match.Relation) < relationRank(out[i].Relation) {
				out[i] = fm.Match
			}
			continue
		}
		occurrence[occKey] = len(out)
		out = append(out, fm.Match)
	}
	return out
}

func DetectWithDefinitionsByFocus(view project.ChartView, definitions []Definition) []FocusMatch {
	out := detectWithDefinitionsByFocus(view, definitions)
	projected, originalIndices := projectedOnlyView(view)
	if len(originalIndices) == 0 {
		return out
	}

	seen := map[string]bool{}
	for _, fm := range out {
		seen[focusMatchKey(fm.Focus, fm.Match)] = true
	}
	for _, fm := range detectWithDefinitionsByFocus(projected, projectedScopeDefinitions(definitions)) {
		fm.Match = remapMatchPlacements(fm.Match, originalIndices)
		key := focusMatchKey(fm.Focus, fm.Match)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, fm)
	}
	return out
}

func detectWithDefinitionsByFocus(view project.ChartView, definitions []Definition) []FocusMatch {
	ctx := newContext(view)
	var out []FocusMatch
	seen := map[string]bool{}
	for _, def := range definitions {
		if def.ID == "" || len(definitionRequirements(def)) == 0 {
			continue
		}
		for _, relation := range definitionRelations(def) {
			for i := 0; i < canon.BranchCount; i++ {
				candidate := candidateFor(canon.Branch(i), relation)
				match, ok := evaluateDefinition(def, relation, candidate, ctx)
				if !ok {
					continue
				}
				key := focusMatchKey(candidate.focus, match)
				if seen[key] {
					continue
				}
				seen[key] = true
				out = append(out, FocusMatch{Focus: candidate.focus, Match: match})
			}
		}
	}
	return out
}

func projectedScopeDefinitions(definitions []Definition) []Definition {
	out := make([]Definition, 0, len(definitions))
	for _, def := range definitions {
		// Empty-palace patterns such as VCD are natal structural conditions.
		// Running them against a projected-only view would make every palace look
		// empty of natal major stars, allowing L. malefics to create false VCDs.
		if definitionHasRequirement(def, RequirementEmptyMajorPalace) {
			continue
		}
		projected := cloneDefinition(def)
		projected.Scope = ScopeProjected
		out = append(out, projected)
	}
	return out
}

func definitionHasRequirement(def Definition, kind RequirementKind) bool {
	for _, req := range definitionRequirements(def) {
		if req.Kind == kind {
			return true
		}
	}
	return false
}

func projectedOnlyView(view project.ChartView) (project.ChartView, []int) {
	projected := view
	projected.Effective = nil
	originalIndices := []int{}
	for i, placement := range view.Effective {
		if placement.Source.Layer == canon.LayerNatal {
			continue
		}
		projected.Effective = append(projected.Effective, placement)
		originalIndices = append(originalIndices, i)
	}
	projected.Markers = nil
	for _, marker := range view.Markers {
		if marker.Source.Layer == canon.LayerNatal {
			continue
		}
		projected.Markers = append(projected.Markers, marker)
	}
	return projected, originalIndices
}

func remapMatchPlacements(match Match, originalIndices []int) Match {
	match.Placements = remapPlacementIndices(match.Placements, originalIndices)
	for i := range match.Explanation {
		match.Explanation[i].Placements = remapPlacementIndices(match.Explanation[i].Placements, originalIndices)
	}
	return match
}

func remapPlacementIndices(indices []int, originalIndices []int) []int {
	out := make([]int, 0, len(indices))
	for _, index := range indices {
		if index < 0 || index >= len(originalIndices) {
			continue
		}
		out = append(out, originalIndices[index])
	}
	sort.Ints(out)
	return out
}

type candidateSet struct {
	focus    canon.Branch
	pool     []canon.Branch
	involved []canon.Branch
}

func candidateFor(focus canon.Branch, relation RelationMode) candidateSet {
	var pool []canon.Branch
	switch relation {
	case RelationTriad:
		triad := chart.Triad(focus)
		pool = append([]canon.Branch(nil), triad[:]...)
	case RelationOpposition:
		pool = []canon.Branch{focus, chart.Opposition(focus)}
	case RelationViewingSet:
		set := chart.ViewingSet(focus)
		pool = append([]canon.Branch(nil), set[:]...)
	default:
		pool = []canon.Branch{focus}
	}
	involved := append([]canon.Branch(nil), pool...)
	if !containsBranch(involved, focus) {
		involved = append(involved, focus)
	}
	sortBranches(involved)
	return candidateSet{focus: focus, pool: pool, involved: involved}
}

type placementRef struct {
	index      int
	star       canon.StarID
	branch     canon.Branch
	layer      canon.SourceLayer
	class      canon.StarKind
	brightness canon.Brightness
	transforms canon.TransformBits
}

type context struct {
	view  project.ChartView
	index map[canon.StarID][]placementRef
}

func newContext(view project.ChartView) context {
	out := context{view: view, index: map[canon.StarID][]placementRef{}}
	for i, p := range view.Effective {
		ref := placementRef{
			index:      i,
			star:       p.ID,
			branch:     p.At,
			layer:      p.Source.Layer,
			class:      p.Class,
			brightness: p.Brightness,
			transforms: p.Transforms,
		}
		out.index[p.ID] = append(out.index[p.ID], ref)
	}
	return out
}

func evaluateDefinition(def Definition, relation RelationMode, candidate candidateSet, ctx context) (Match, bool) {
	collector := newMatchCollector()

	for _, req := range definitionRequirements(def) {
		if !matchRequirement(req, candidateBranches(req, candidate), def.Scope, ctx, collector) {
			return Match{}, false
		}
	}
	for _, req := range def.Focus {
		req.Target = TargetFocus
		if !matchRequirement(req, []canon.Branch{candidate.focus}, def.Scope, ctx, collector) {
			return Match{}, false
		}
	}
	for _, req := range focusExcludedRequirements(def) {
		req.Target = TargetFocus
		if matchRequirement(req, []canon.Branch{candidate.focus}, def.Scope, ctx, newMatchCollector()) {
			return Match{}, false
		}
	}

	return Match{
		ID:          def.ID,
		Name:        def.Name,
		Relation:    relation,
		Focus:       candidate.focus,
		Branches:    append([]canon.Branch(nil), candidate.involved...),
		Stars:       collector.stars(),
		Placements:  collector.placements(),
		Explanation: collector.explanations(),
	}, true
}

type matchCollector struct {
	starSeen        map[canon.StarID]bool
	starsOut        []canon.StarID
	placementSeen   map[int]bool
	placementsOut   []int
	explanationsOut []Explanation
}

func newMatchCollector() *matchCollector {
	return &matchCollector{starSeen: map[canon.StarID]bool{}, placementSeen: map[int]bool{}}
}

func (c *matchCollector) addStar(star canon.StarID) {
	if star == canon.StarNone || c.starSeen[star] {
		return
	}
	c.starSeen[star] = true
	c.starsOut = append(c.starsOut, star)
}

func (c *matchCollector) addPlacement(index int) {
	if index < 0 || c.placementSeen[index] {
		return
	}
	c.placementSeen[index] = true
	c.placementsOut = append(c.placementsOut, index)
}

func (c *matchCollector) addExplanation(explanation Explanation) {
	explanation.Matched = true
	explanation.Stars = append([]canon.StarID(nil), explanation.Stars...)
	explanation.Branches = append([]canon.Branch(nil), explanation.Branches...)
	explanation.Placements = append([]int(nil), explanation.Placements...)
	sortBranches(explanation.Branches)
	sort.Ints(explanation.Placements)
	c.explanationsOut = append(c.explanationsOut, explanation)
}

func (c *matchCollector) stars() []canon.StarID {
	out := append([]canon.StarID(nil), c.starsOut...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (c *matchCollector) placements() []int {
	out := append([]int(nil), c.placementsOut...)
	sort.Ints(out)
	return out
}

func (c *matchCollector) explanations() []Explanation {
	out := make([]Explanation, len(c.explanationsOut))
	for i, explanation := range c.explanationsOut {
		out[i] = explanation
		out[i].Stars = append([]canon.StarID(nil), explanation.Stars...)
		out[i].Branches = append([]canon.Branch(nil), explanation.Branches...)
		out[i].Placements = append([]int(nil), explanation.Placements...)
	}
	return out
}

func matchRequirement(req Requirement, branches []canon.Branch, scope ScopeMode, ctx context, collector *matchCollector) bool {
	switch req.Kind {
	case RequirementAnyStar:
		for _, star := range req.Stars {
			ref := firstStarInBranches(ctx.index[star], branches, scope)
			if ref.index >= 0 {
				collector.addStar(star)
				collector.addPlacement(ref.index)
				collector.addExplanation(explanationFor(req, []canon.Branch{ref.branch}, []int{ref.index}, func(e *Explanation) {
					e.Star = star
					e.Stars = append([]canon.StarID(nil), req.Stars...)
				}))
				return true
			}
		}
		return false
	case RequirementStar:
		ref := firstStarInBranches(ctx.index[req.Star], branches, scope)
		if ref.index < 0 {
			return false
		}
		collector.addStar(req.Star)
		collector.addPlacement(ref.index)
		collector.addExplanation(explanationFor(req, []canon.Branch{ref.branch}, []int{ref.index}, nil))
		return true
	case RequirementTransform:
		ref := firstTransformInBranches(ctx.view.Effective, branches, scope, req.Transform)
		if ref.index < 0 {
			return false
		}
		collector.addStar(ref.star)
		collector.addPlacement(ref.index)
		collector.addExplanation(explanationFor(req, []canon.Branch{ref.branch}, []int{ref.index}, func(e *Explanation) {
			e.Star = ref.star
		}))
		return true
	case RequirementMarker:
		branch, ok := markerAffectsBranches(ctx.view.Markers, branches, scope, req.Marker)
		if !ok {
			return false
		}
		collector.addExplanation(explanationFor(req, []canon.Branch{branch}, nil, nil))
		return true
	case RequirementEmptyMajorPalace:
		for _, branch := range branches {
			if !hasMajorPlacement(ctx.view.Effective, branch, scope) {
				collector.addExplanation(explanationFor(req, []canon.Branch{branch}, nil, nil))
				return true
			}
		}
		return false
	case RequirementLifeStage:
		if ctx.view.Natal == nil {
			return false
		}
		for _, branch := range branches {
			if ctx.view.Natal.Seats[branch].LifeStage == req.LifeStage {
				collector.addExplanation(explanationFor(req, []canon.Branch{branch}, nil, nil))
				return true
			}
		}
		return false
	case RequirementExaltedSelfElement:
		return exaltedSelfElementStarInBranches(ctx, branches, scope, req.Star, collector)
	case RequirementFocusBranch:
		if len(branches) == 0 || !containsBranch(req.Branches, branches[0]) {
			return false
		}
		collector.addExplanation(explanationFor(req, []canon.Branch{branches[0]}, nil, nil))
		return true
	case RequirementFocusRole:
		if ctx.view.Natal == nil || len(branches) == 0 {
			return false
		}
		branch := ctx.view.Natal.SeatOf(req.Role)
		if branches[0] != branch {
			return false
		}
		collector.addExplanation(explanationFor(req, []canon.Branch{branch}, nil, nil))
		return true
	case RequirementRoleStar:
		if ctx.view.Natal == nil {
			return false
		}
		return starAtBranch(ctx, ctx.view.Natal.SeatOf(req.Role), scope, req, collector)
	case RequirementBodySeatStar:
		if ctx.view.Natal == nil {
			return false
		}
		return starAtBranch(ctx, ctx.view.Natal.BodyAt, scope, req, collector)
	default:
		return false
	}
}

func starAtBranch(ctx context, branch canon.Branch, scope ScopeMode, req Requirement, collector *matchCollector) bool {
	ref := firstStarInBranches(ctx.index[req.Star], []canon.Branch{branch}, scope)
	if ref.index < 0 {
		return false
	}
	collector.addStar(req.Star)
	collector.addPlacement(ref.index)
	collector.addExplanation(explanationFor(req, []canon.Branch{branch}, []int{ref.index}, nil))
	return true
}

func explanationFor(req Requirement, branches []canon.Branch, placements []int, mutate func(*Explanation)) Explanation {
	out := Explanation{
		Kind:       req.Kind,
		Target:     req.Target,
		Star:       req.Star,
		Stars:      append([]canon.StarID(nil), req.Stars...),
		Transform:  req.Transform,
		Marker:     req.Marker,
		LifeStage:  req.LifeStage,
		Branches:   append([]canon.Branch(nil), branches...),
		Placements: append([]int(nil), placements...),
	}
	if mutate != nil {
		mutate(&out)
	}
	return out
}

func candidateBranches(req Requirement, candidate candidateSet) []canon.Branch {
	if req.Target == TargetFocus {
		return []canon.Branch{candidate.focus}
	}
	return candidate.pool
}

func firstStarInBranches(refs []placementRef, branches []canon.Branch, scope ScopeMode) placementRef {
	for _, ref := range refs {
		if !scopeMatches(ref.layer, scope) || !containsBranch(branches, ref.branch) {
			continue
		}
		return ref
	}
	return placementRef{index: -1}
}

func firstTransformInBranches(placements []resolve.ResolvedPlacement, branches []canon.Branch, scope ScopeMode, transform canon.Transform) placementRef {
	for i, p := range placements {
		if !containsBranch(branches, p.At) || !scopeMatches(p.Source.Layer, scope) || !transformMatchesScope(p.Transforms, scope, transform) {
			continue
		}
		return placementRef{
			index:      i,
			star:       p.ID,
			branch:     p.At,
			layer:      p.Source.Layer,
			class:      p.Class,
			brightness: p.Brightness,
			transforms: p.Transforms,
		}
	}
	return placementRef{index: -1}
}

func markerAffectsBranches(markers []chart.MarkerSpan, branches []canon.Branch, scope ScopeMode, kind canon.MarkerKind) (canon.Branch, bool) {
	for _, marker := range markers {
		if marker.Kind != kind || !scopeMatches(marker.Source.Layer, scope) {
			continue
		}
		for _, branch := range branches {
			if marker.Affects(branch) {
				return branch, true
			}
		}
	}
	return 0, false
}

func hasMajorPlacement(placements []resolve.ResolvedPlacement, branch canon.Branch, scope ScopeMode) bool {
	for _, p := range placements {
		if p.At == branch && p.Class == canon.StarMajor && scopeMatches(p.Source.Layer, scope) {
			return true
		}
	}
	return false
}

func exaltedSelfElementStarInBranches(ctx context, branches []canon.Branch, scope ScopeMode, star canon.StarID, collector *matchCollector) bool {
	if ctx.view.Natal == nil {
		return false
	}
	starElement, ok := sourceStarElement(star)
	if !ok {
		return false
	}
	selfElement := chart.NapAmElement(ctx.view.Natal.Subject.YearStem, ctx.view.Natal.Subject.YearBranch)
	if selfElement == canon.ElementUnknown || starElement != selfElement {
		return false
	}
	for _, ref := range ctx.index[star] {
		if !scopeMatches(ref.layer, scope) || !containsBranch(branches, ref.branch) || !brightnessExalted(ref.brightness) {
			continue
		}
		collector.addStar(star)
		collector.addPlacement(ref.index)
		collector.addExplanation(explanationFor(Requirement{Kind: RequirementExaltedSelfElement, Target: TargetFocus, Star: star}, []canon.Branch{ref.branch}, []int{ref.index}, nil))
		return true
	}
	return false
}

func sourceStarElement(star canon.StarID) (canon.Element, bool) {
	switch star {
	case canon.StarKinhDuong, canon.StarDaLa:
		return canon.ElementMetal, true
	case canon.StarDiaKhong, canon.StarDiaKiep, canon.StarHoaTinh, canon.StarLinhTinh:
		return canon.ElementFire, true
	default:
		return canon.ElementUnknown, false
	}
}

func brightnessExalted(brightness canon.Brightness) bool {
	return brightness == canon.BrightnessMieu || brightness == canon.BrightnessVuong || brightness == canon.BrightnessDac
}

func scopeMatches(layer canon.SourceLayer, scope ScopeMode) bool {
	switch scope {
	case ScopeNatal:
		return layer == canon.LayerNatal
	case ScopeProjected:
		return layer != canon.LayerNatal
	default:
		return true
	}
}

func transformMatchesScope(bits canon.TransformBits, scope ScopeMode, transform canon.Transform) bool {
	switch scope {
	case ScopeNatal:
		return bits.Has(canon.LayerNatal, transform)
	case ScopeProjected:
		for layer := canon.LayerMajorCycle; layer <= canon.LayerHourly; layer++ {
			if bits.Has(layer, transform) {
				return true
			}
		}
		return false
	default:
		for layer := canon.LayerNatal; layer <= canon.LayerHourly; layer++ {
			if bits.Has(layer, transform) {
				return true
			}
		}
		return false
	}
}

func definitionRelations(def Definition) []RelationMode {
	if len(def.Relations) > 0 {
		return def.Relations
	}
	return []RelationMode{def.Relation}
}

func definitionRequirements(def Definition) []Requirement {
	out := append([]Requirement(nil), def.Requirements...)
	if len(out) > 0 {
		return out
	}
	for _, star := range def.Required {
		out = append(out, StarRequirement(star))
	}
	return out
}

func focusExcludedRequirements(def Definition) []Requirement {
	out := append([]Requirement(nil), def.FocusExcluded...)
	if len(out) > 0 {
		return out
	}
	for _, star := range def.Excluded {
		out = append(out, FocusStarRequirement(star))
	}
	return out
}

func matchKey(match Match) string {
	return fmt.Sprintf("%s:%v:%v", match.ID, match.Branches, match.Placements)
}

func focusMatchKey(focus canon.Branch, match Match) string {
	return fmt.Sprintf("%d:%s", focus, matchKey(match))
}

// occurrenceKey identifies a pattern occurrence by its definition and the exact
// placements it binds, independent of the relation used to detect it. Placements
// are already sorted by matchCollector.placements(), so the key is stable.
func occurrenceKey(match Match) string {
	return fmt.Sprintf("%s:%v", match.ID, match.Placements)
}

// relationRank orders relations from most to least specific by the size of the
// palace pool they span (conjunction = 1 palace, opposition = 2, triad = 3,
// viewing set = 4). When one occurrence satisfies several relations, the tightest
// best describes it. Note this differs from the RelationMode iota order.
func relationRank(r RelationMode) int {
	switch r {
	case RelationConjunction:
		return 1
	case RelationOpposition:
		return 2
	case RelationTriad:
		return 3
	case RelationViewingSet:
		return 4
	default:
		return 5
	}
}

func containsBranch(branches []canon.Branch, branch canon.Branch) bool {
	for _, b := range branches {
		if b == branch {
			return true
		}
	}
	return false
}

func sortBranches(branches []canon.Branch) {
	sort.Slice(branches, func(i, j int) bool { return branches[i] < branches[j] })
}

func cloneDefinition(def Definition) Definition {
	def.Required = append([]canon.StarID(nil), def.Required...)
	def.Excluded = append([]canon.StarID(nil), def.Excluded...)
	def.Relations = append([]RelationMode(nil), def.Relations...)
	def.Requirements = cloneRequirements(def.Requirements)
	def.Focus = cloneRequirements(def.Focus)
	def.FocusExcluded = cloneRequirements(def.FocusExcluded)
	return def
}

func cloneRequirements(reqs []Requirement) []Requirement {
	out := make([]Requirement, len(reqs))
	for i, req := range reqs {
		out[i] = req
		out[i].Stars = append([]canon.StarID(nil), req.Stars...)
		out[i].Branches = append([]canon.Branch(nil), req.Branches...)
	}
	return out
}
