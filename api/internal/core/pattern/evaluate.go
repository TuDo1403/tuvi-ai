package pattern

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/resolve"
)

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
		Anchors:     patternAnchors(def, candidate),
		Stars:       collector.stars(),
		Placements:  collector.placements(),
		Explanation: collector.explanations(),
	}, true
}

func patternAnchors(def Definition, candidate candidateSet) []canon.Branch {
	if def.Anchor == AnchorFocus {
		return []canon.Branch{candidate.focus}
	}
	return append([]canon.Branch(nil), candidate.involved...)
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
	case RequirementStarTransform:
		ref := firstStarTransformInBranches(ctx.index[req.Star], branches, scope, req.Transform)
		if ref.index < 0 {
			return false
		}
		collector.addStar(req.Star)
		collector.addPlacement(ref.index)
		collector.addExplanation(explanationFor(req, []canon.Branch{ref.branch}, []int{ref.index}, nil))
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
	case RequirementNonEmptyMajorPalace:
		for _, branch := range branches {
			if hasMajorPlacement(ctx.view.Effective, branch, scope) {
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

func firstStarTransformInBranches(refs []placementRef, branches []canon.Branch, scope ScopeMode, transform canon.Transform) placementRef {
	for _, ref := range refs {
		if !scopeMatches(ref.layer, scope) || !containsBranch(branches, ref.branch) || !transformMatchesScope(ref.transforms, scope, transform) {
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
