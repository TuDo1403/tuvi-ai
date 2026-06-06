package timeline

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

func selectorMatches(nc *chart.NatalChart, selector Selector, fallbackRole canon.PalaceRole, branch canon.Branch, role canon.PalaceRole) bool {
	if hasRelation(selector, RelationAny) {
		return true
	}

	scopeBranch, scopeRole, ok := selectorScope(nc, selector, fallbackRole)
	if !ok {
		return true
	}
	relations := expandedRelations(selector.Relations)
	if len(relations) == 0 {
		relations = []Relation{RelationFocus}
	}
	for _, relation := range relations {
		switch relation {
		case RelationSameBranch:
			if branch == scopeBranch {
				return true
			}
		case RelationSameRole:
			if role == scopeRole {
				return true
			}
		case relationBetween(scopeBranch, branch):
			return true
		}
	}
	return false
}

func selectorIsEmpty(selector Selector) bool {
	return !selector.RoleSet && !selector.BranchSet && selector.Role == 0 && selector.Branch == 0 && len(selector.Relations) == 0
}

func selectorScope(nc *chart.NatalChart, selector Selector, fallbackRole canon.PalaceRole) (canon.Branch, canon.PalaceRole, bool) {
	if nc == nil {
		return 0, 0, false
	}
	if selector.BranchSet || selector.Branch != 0 {
		branch := selector.Branch
		return branch, nc.Seats[branch].Role, true
	}
	roleSet := selector.RoleSet || selector.Role != 0 || len(selector.Relations) > 0
	role := fallbackRole
	if roleSet {
		role = selector.Role
	}
	branch := nc.RoleAt[role]
	return branch, role, true
}

func expandedRelations(relations []Relation) []Relation {
	if len(relations) == 0 {
		return nil
	}
	out := make([]Relation, 0, len(relations)+4)
	seen := make(map[Relation]bool, len(relations)+4)
	add := func(relation Relation) {
		if seen[relation] {
			return
		}
		seen[relation] = true
		out = append(out, relation)
	}
	for _, relation := range relations {
		switch relation {
		case RelationViewingSet:
			add(RelationFocus)
			add(RelationTriadForward)
			add(RelationTriadBackward)
			add(RelationOpposition)
		case RelationTriad:
			add(RelationTriadForward)
			add(RelationTriadBackward)
		case RelationFlanking:
			add(RelationLeftFlank)
			add(RelationRightFlank)
		default:
			add(relation)
		}
	}
	return out
}

func hasRelation(selector Selector, want Relation) bool {
	for _, relation := range selector.Relations {
		if relation == want {
			return true
		}
	}
	return false
}

func relationBetween(topic canon.Branch, target canon.Branch) Relation {
	if target == topic {
		return RelationFocus
	}
	if target == topic.Add(4) {
		return RelationTriadForward
	}
	if target == topic.Add(-4) {
		return RelationTriadBackward
	}
	if target == chart.Opposition(topic) {
		return RelationOpposition
	}
	left, right := chart.Flanking(topic)
	if target == left {
		return RelationLeftFlank
	}
	if target == right {
		return RelationRightFlank
	}
	if target == chart.Harmony(topic) {
		return RelationHarmony
	}
	return RelationUnrelated
}

func relationStrength(relation Relation) string {
	switch relation {
	case RelationFocus, RelationTriadForward, RelationTriadBackward, RelationOpposition:
		return "strong"
	case RelationLeftFlank, RelationRightFlank, RelationHarmony:
		return "medium"
	default:
		return "weak"
	}
}
