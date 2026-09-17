package ansao

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

// TuViPosition locates Tử Vi from the Cục number (2..6) and the lunar day (1..30).
// Borrow b to the next multiple of the Cục; the quotient counts forward from Dần;
// then move by b — forward if b is even, backward if b is odd.
func TuViPosition(bureau, lunarDay int) canon.Branch {
	b := (bureau - lunarDay%bureau) % bureau
	q := (lunarDay + b) / bureau
	base := canon.BranchDan.Add(q - 1)
	if b%2 == 0 {
		return base.Add(b)
	}
	return base.Add(-b)
}

type starOffset struct {
	id  canon.StarID
	off int
}

// Tử Vi group runs counter-clockwise (negative offsets) from Tử Vi.
var tuViGroup = []starOffset{
	{canon.StarTuVi, 0}, {canon.StarThienCo, -1}, {canon.StarThaiDuong, -3},
	{canon.StarVuKhuc, -4}, {canon.StarThienDong, -5}, {canon.StarLiemTrinh, -8},
}

// Thiên Phủ group runs clockwise (positive offsets) from Thiên Phủ.
var thienPhuGroup = []starOffset{
	{canon.StarThienPhu, 0}, {canon.StarThaiAm, 1}, {canon.StarThamLang, 2},
	{canon.StarCuMon, 3}, {canon.StarThienTuong, 4}, {canon.StarThienLuong, 5},
	{canon.StarThatSat, 6}, {canon.StarPhaQuan, 10},
}

// PlaceChinhTinh returns the 14 chính-tinh natal placements given Tử Vi's seat.
// Thiên Phủ mirrors Tử Vi about the Dần–Thân axis: (4 - tuvi) mod 12.
func PlaceChinhTinh(tuvi canon.Branch) []chart.Placement {
	thienPhu := canon.Branch((4 - int(tuvi) + 12) % 12)
	out := make([]chart.Placement, 0, 14)
	add := func(g []starOffset, origin canon.Branch, rule canon.RuleID) {
		for _, s := range g {
			out = append(out, chart.Placement{
				ID:     s.id,
				At:     origin.Add(s.off),
				Source: chart.SourceRef{Layer: canon.LayerNatal},
				Rule:   rule,
			})
		}
	}
	add(tuViGroup, tuvi, "ansao.chinh-tinh.tu-vi-group")
	add(thienPhuGroup, thienPhu, "ansao.chinh-tinh.thien-phu-group")
	return out
}
