package chart

import (
	"sort"

	"tuvi/internal/core/canon"
)

// IndexBySeat returns the placements grouped contiguously by branch (stable
// within a branch) and the per-branch Range index. This is how a freshly built
// chart finalizes its immutable, allocation-free per-seat lookup.
//
// Off/Len are uint16, so the caller must keep len(placements) ≤ 65535; a chart
// rarely exceeds ~150 placements, so this is not a practical limit.
func IndexBySeat(placements []Placement) (sorted []Placement, bySeat [canon.BranchCount]Range) {
	sorted = make([]Placement, len(placements))
	copy(sorted, placements)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].At < sorted[j].At
	})
	for i := range sorted {
		b := sorted[i].At
		if bySeat[b].Len == 0 {
			bySeat[b].Off = uint16(i)
		}
		bySeat[b].Len++
	}
	return sorted, bySeat
}
