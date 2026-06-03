package ansao

import (
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

var annualLocTonStars = map[canon.StarID]bool{
	canon.StarLocTon:    true,
	canon.StarKinhDuong: true,
	canon.StarDaLa:      true,
	canon.StarHiThan:    true,
}

var annualThaiTueStars = map[canon.StarID]bool{
	canon.StarThaiTue: true,
	canon.StarTangMon: true,
	canon.StarLongDuc: true,
	canon.StarBachHo:  true,
	canon.StarPhucDuc: true,
}

var annualStemStars = map[canon.StarID]bool{
	canon.StarThienKhoi: true,
	canon.StarThienViet: true,
}

var annualYearBranchStars = map[canon.StarID]bool{
	canon.StarThienMa:   true,
	canon.StarDaoHoa:    true,
	canon.StarHongLoan:  true,
	canon.StarKiepSat:   true,
	canon.StarThienKhoc: true,
	canon.StarThienHu:   true,
	canon.StarThienDuc:  true,
	canon.StarNguyetDuc: true,
}

func PlaceAnnualStars(year, lunarMonth int, hour canon.Branch, forward bool) []chart.Placement {
	yearStem, yearBranch := calendar.YearStemBranch(year)
	src := chart.SourceRef{Layer: canon.LayerAnnual, Year: int16(year), Stem: yearStem, Branch: yearBranch}

	out := make([]chart.Placement, 0, 22)
	out = append(out, retagFiltered(PlaceLocTonRing(yearStem, forward), annualLocTonStars, src)...)
	out = append(out, retagFiltered(PlaceThaiTueRing(yearBranch), annualThaiTueStars, src)...)
	out = append(out, retagFiltered(PlaceStemStars(yearStem), annualStemStars, src)...)
	out = append(out, retagFiltered(PlaceYearBranchStars(yearBranch), annualYearBranchStars, src)...)
	out = append(out, annualVanXuongKhuc(yearStem, src)...)

	dauQuan := PlaceDauQuan(yearBranch, lunarMonth, hour)
	dauQuan.Source = src
	out = append(out, dauQuan)

	return out
}

func AnnualTuHoa(year int) []chart.StarTransform {
	yearStem, _ := calendar.YearStemBranch(year)
	return tuHoaWithLayer(yearStem, canon.LayerAnnual)
}

func MajorCycleTuHoa(stem canon.Stem) []chart.StarTransform {
	return tuHoaWithLayer(stem, canon.LayerMajorCycle)
}

func PlaceAnnualMarkers(year int) []chart.MarkerSpan {
	yearStem, yearBranch := calendar.YearStemBranch(year)
	src := chart.SourceRef{Layer: canon.LayerAnnual, Year: int16(year), Stem: yearStem, Branch: yearBranch}
	markers := PlaceMarkers(yearStem, yearBranch)
	for i := range markers {
		markers[i].Source = src
	}
	return markers
}

func annualVanXuongKhuc(yearStem canon.Stem, src chart.SourceRef) []chart.Placement {
	var anchor canon.Branch
	switch yearStem {
	case canon.StemGiap, canon.StemTan:
		anchor = canon.BranchTuat
	case canon.StemAt:
		anchor = canon.BranchThin
	case canon.StemBinh, canon.StemMau:
		anchor = canon.BranchDan
	case canon.StemDinh, canon.StemKy:
		anchor = canon.BranchSuu
	case canon.StemCanh:
		anchor = canon.BranchHoi
	case canon.StemNham:
		anchor = canon.BranchThan
	case canon.StemQuy:
		anchor = canon.BranchMui
	default:
		anchor = canon.BranchTy
	}

	return []chart.Placement{
		{
			ID:     canon.StarVanXuong,
			At:     canon.BranchTuat.Add(-int(anchor)),
			Source: src,
			Rule:   "ansao.luu-nien.stem.van-xuong",
		},
		{
			ID:     canon.StarVanKhuc,
			At:     canon.BranchThin.Add(int(anchor)),
			Source: src,
			Rule:   "ansao.luu-nien.stem.van-khuc",
		},
	}
}

func retagFiltered(in []chart.Placement, keep map[canon.StarID]bool, src chart.SourceRef) []chart.Placement {
	out := make([]chart.Placement, 0, len(keep))
	for _, p := range in {
		if !keep[p.ID] {
			continue
		}
		p.Source = src
		out = append(out, p)
	}
	return out
}
