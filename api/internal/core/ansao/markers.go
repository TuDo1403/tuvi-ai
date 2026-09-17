package ansao

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

// trietFirstByStemMod5 is the anchor (lower) branch of the Triệt pair, indexed by
// year stem mod 5 (Giáp/Kỷ share, Ất/Canh share, …). Triệt spans this branch and
// the next. Derived from the oracle fixtures.
var trietFirstByStemMod5 = [5]canon.Branch{
	canon.BranchThan, // Giáp, Kỷ
	canon.BranchNgo,  // Ất, Canh
	canon.BranchThin, // Bính, Tân
	canon.BranchDan,  // Đinh, Nhâm
	canon.BranchTy,   // Mậu, Quý (Tý)
}

// PlaceMarkers returns the natal Tuần and Triệt void-markers. Each is a boundary
// effect over two adjacent seats {anchor, anchor+1}:
//   - Triệt (Triệt lộ không vong): anchor by year stem (trietFirstByStemMod5).
//   - Tuần (Tuần trung không vong): anchor = (yearBranch − yearStem + 10) mod 12 —
//     the two branches a sexagenary decade leaves uncovered.
//
// cohoc serializes only the anchor seat; the second seat is the established
// domain pairing. Locked by TestMarkerDifferential.
func PlaceMarkers(yearStem canon.Stem, yearBranch canon.Branch) []chart.MarkerSpan {
	span := func(kind canon.MarkerKind, first canon.Branch, rule canon.RuleID, src chart.SourceRef) chart.MarkerSpan {
		return chart.MarkerSpan{
			Kind:   kind,
			Seats:  [2]canon.Branch{first, first.Add(1)},
			Source: src,
			Rule:   rule,
		}
	}
	tuan := yearBranch.Add(10 - int(yearStem))
	triet := trietFirstByStemMod5[int(yearStem)%5]
	return []chart.MarkerSpan{
		span(canon.MarkerTuan, tuan, "ansao.marker.tuan",
			chart.SourceRef{Layer: canon.LayerNatal, Stem: yearStem, Branch: yearBranch}),
		span(canon.MarkerTriet, triet, "ansao.marker.triet",
			chart.SourceRef{Layer: canon.LayerNatal, Stem: yearStem}),
	}
}
