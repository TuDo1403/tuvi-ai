package timeline

import "tuvi/internal/core/canon"

func intersectIndices(a, b []int) []int {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	seen := make(map[int]struct{}, len(b))
	for _, idx := range b {
		seen[idx] = struct{}{}
	}
	out := make([]int, 0, min(len(a), len(b)))
	for _, idx := range a {
		if _, ok := seen[idx]; ok {
			out = append(out, idx)
		}
	}
	return out
}

func comboBranchMatches(mode ComboMode, branch canon.Branch, byStar map[canon.StarID][]Fact, stars []canon.StarID) bool {
	for _, star := range stars[1:] {
		found := false
		for _, fact := range byStar[star] {
			switch mode {
			case ComboSamePalace, ComboSameBranch:
				found = fact.Branch == branch
			case ComboSameTriad:
				triad := [3]canon.Branch{branch, branch.Add(4), branch.Add(-4)}
				found = fact.Branch == triad[0] || fact.Branch == triad[1] || fact.Branch == triad[2]
			case ComboSameOppositionAxis:
				found = fact.Branch == branch || fact.Branch == branch.Add(6)
			default:
				found = fact.Branch == branch
			}
			if found {
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func firstFactAtBranch(facts []Fact, branch canon.Branch) Fact {
	for _, fact := range facts {
		if fact.Branch == branch {
			return fact
		}
	}
	if len(facts) > 0 {
		return facts[0]
	}
	return Fact{}
}

func strengthAtLeast(got string, want string) bool {
	if want == "" {
		return true
	}
	rank := map[string]int{"weak": 1, "medium": 2, "strong": 3}
	return rank[got] >= rank[want]
}
