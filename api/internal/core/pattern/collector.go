package pattern

import (
	"sort"
	"tuvi/internal/core/canon"
)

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
