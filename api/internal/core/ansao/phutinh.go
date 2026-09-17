package ansao

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

var locTonByStem = [canon.StemCount]canon.Branch{
	canon.BranchDan,  // Giáp
	canon.BranchMao,  // Ất
	canon.BranchTi,   // Bính
	canon.BranchNgo,  // Đinh
	canon.BranchTi,   // Mậu
	canon.BranchNgo,  // Kỷ
	canon.BranchThan, // Canh
	canon.BranchDau,  // Tân
	canon.BranchHoi,  // Nhâm
	canon.BranchTy,   // Quý
}

// LocTonPosition returns the natal Lộc Tồn branch from the birth-year stem.
func LocTonPosition(yearStem canon.Stem) canon.Branch {
	return locTonByStem[yearStem]
}

var bacSiRing = []starOffset{
	{canon.StarBacSi, 0},
	{canon.StarLucSi, 1},
	{canon.StarThanhLong, 2},
	{canon.StarTieuHao, 3},
	{canon.StarTuongQuan, 4},
	{canon.StarTauThu, 5},
	{canon.StarPhiLiem, 6},
	{canon.StarHiThan, 7},
	{canon.StarBenhPhu, 8},
	{canon.StarDaiHao, 9},
	{canon.StarPhucBinh, 10},
	{canon.StarQuanPhuOffice, 11},
}

var thaiTueRing = []starOffset{
	{canon.StarThaiTue, 0},
	{canon.StarThieuDuong, 1},
	{canon.StarTangMon, 2},
	{canon.StarThieuAm, 3},
	{canon.StarQuanPhu, 4},
	{canon.StarTuPhu, 5},
	{canon.StarTuePha, 6},
	{canon.StarLongDuc, 7},
	{canon.StarBachHo, 8},
	{canon.StarPhucDuc, 9},
	{canon.StarDieuKhach, 10},
	{canon.StarTrucPhu, 11},
}

type stemStarTable struct {
	id     canon.StarID
	branch [canon.StemCount]canon.Branch
	rule   canon.RuleID
}

var stemStars = []stemStarTable{
	{canon.StarThienKhoi, [canon.StemCount]canon.Branch{
		canon.BranchSuu, canon.BranchTy, canon.BranchHoi, canon.BranchHoi, canon.BranchSuu,
		canon.BranchTy, canon.BranchNgo, canon.BranchNgo, canon.BranchMao, canon.BranchMao,
	}, "ansao.phu-tinh.stem.thien-khoi"},
	{canon.StarThienViet, [canon.StemCount]canon.Branch{
		canon.BranchMui, canon.BranchThan, canon.BranchDau, canon.BranchDau, canon.BranchMui,
		canon.BranchThan, canon.BranchDan, canon.BranchDan, canon.BranchTi, canon.BranchTi,
	}, "ansao.phu-tinh.stem.thien-viet"},
	{canon.StarThienQuan, [canon.StemCount]canon.Branch{
		canon.BranchMui, canon.BranchThin, canon.BranchTi, canon.BranchDan, canon.BranchMao,
		canon.BranchDau, canon.BranchHoi, canon.BranchDau, canon.BranchTuat, canon.BranchNgo,
	}, "ansao.phu-tinh.stem.thien-quan"},
	{canon.StarThienPhuc, [canon.StemCount]canon.Branch{
		canon.BranchDau, canon.BranchThan, canon.BranchTy, canon.BranchHoi, canon.BranchMao,
		canon.BranchDan, canon.BranchNgo, canon.BranchTi, canon.BranchNgo, canon.BranchTi,
	}, "ansao.phu-tinh.stem.thien-phuc"},
	{canon.StarThienTru, [canon.StemCount]canon.Branch{
		canon.BranchTi, canon.BranchNgo, canon.BranchTy, canon.BranchTi, canon.BranchNgo,
		canon.BranchThan, canon.BranchDan, canon.BranchNgo, canon.BranchDau, canon.BranchTuat,
	}, "ansao.phu-tinh.stem.thien-tru"},
	{canon.StarLuuHa, [canon.StemCount]canon.Branch{
		canon.BranchDau, canon.BranchTuat, canon.BranchMui, canon.BranchThin, canon.BranchTi,
		canon.BranchNgo, canon.BranchThan, canon.BranchMao, canon.BranchHoi, canon.BranchDan,
	}, "ansao.phu-tinh.stem.luu-ha"},
	{canon.StarQuocAn, [canon.StemCount]canon.Branch{
		canon.BranchTuat, canon.BranchHoi, canon.BranchSuu, canon.BranchDan, canon.BranchSuu,
		canon.BranchDan, canon.BranchThin, canon.BranchTi, canon.BranchMui, canon.BranchThan,
	}, "ansao.phu-tinh.stem.quoc-an"},
	{canon.StarDuongPhu, [canon.StemCount]canon.Branch{
		canon.BranchMui, canon.BranchThan, canon.BranchTuat, canon.BranchHoi, canon.BranchTuat,
		canon.BranchHoi, canon.BranchSuu, canon.BranchDan, canon.BranchThin, canon.BranchTi,
	}, "ansao.phu-tinh.stem.duong-phu"},
	{canon.StarVanTinh, [canon.StemCount]canon.Branch{
		canon.BranchTi, canon.BranchNgo, canon.BranchThan, canon.BranchDau, canon.BranchThan,
		canon.BranchDau, canon.BranchHoi, canon.BranchTy, canon.BranchDau, canon.BranchMao,
	}, "ansao.phu-tinh.stem.van-tinh"},
}

// PlaceLocTonRing returns Lộc Tồn, its Kình/Đà flanks, and the 12-star Bác Sĩ
// ring. The Bác Sĩ ring follows đại-hạn direction; Kình/Đà always flank Lộc Tồn
// at +1/-1 respectively in canonical branch order.
func PlaceLocTonRing(yearStem canon.Stem, forward bool) []chart.Placement {
	locTon := LocTonPosition(yearStem)
	out := make([]chart.Placement, 0, 15)
	add := func(id canon.StarID, at canon.Branch, rule canon.RuleID) {
		out = append(out, chart.Placement{
			ID:     id,
			At:     at,
			Source: chart.SourceRef{Layer: canon.LayerNatal, Stem: yearStem},
			Rule:   rule,
		})
	}

	add(canon.StarLocTon, locTon, "ansao.phu-tinh.loc-ton")
	add(canon.StarKinhDuong, locTon.Add(1), "ansao.phu-tinh.loc-ton-flanks")
	add(canon.StarDaLa, locTon.Add(-1), "ansao.phu-tinh.loc-ton-flanks")

	direction := 1
	if !forward {
		direction = -1
	}
	for _, s := range bacSiRing {
		add(s.id, locTon.Add(direction*s.off), "ansao.phu-tinh.bac-si-ring")
	}
	return out
}

// PlaceThaiTueRing returns the 12-star annual-branch ring, natalized at the
// birth-year branch. It always advances in canonical branch order.
func PlaceThaiTueRing(yearBranch canon.Branch) []chart.Placement {
	out := make([]chart.Placement, 0, len(thaiTueRing))
	for _, s := range thaiTueRing {
		out = append(out, chart.Placement{
			ID:     s.id,
			At:     yearBranch.Add(s.off),
			Source: chart.SourceRef{Layer: canon.LayerNatal, Branch: yearBranch},
			Rule:   "ansao.phu-tinh.thai-tue-ring",
		})
	}
	return out
}

// PlaceBoundaryRoleStars returns fixed-boundary stars plus stars tied to palace
// roles rather than directly to birth stem/branch.
func PlaceBoundaryRoleStars(roleAt [canon.RoleCount]canon.Branch) []chart.Placement {
	return []chart.Placement{
		{
			ID:     canon.StarThienLa,
			At:     canon.BranchThin,
			Source: chart.SourceRef{Layer: canon.LayerNatal},
			Rule:   "ansao.phu-tinh.fixed-boundary",
		},
		{
			ID:     canon.StarDiaVong,
			At:     canon.BranchTuat,
			Source: chart.SourceRef{Layer: canon.LayerNatal},
			Rule:   "ansao.phu-tinh.fixed-boundary",
		},
		{
			ID:     canon.StarThienSu,
			At:     roleAt[canon.RoleHealth],
			Source: chart.SourceRef{Layer: canon.LayerNatal},
			Rule:   "ansao.phu-tinh.role-boundary",
		},
		{
			ID:     canon.StarThienThuong,
			At:     roleAt[canon.RoleFriends],
			Source: chart.SourceRef{Layer: canon.LayerNatal},
			Rule:   "ansao.phu-tinh.role-boundary",
		},
	}
}

// PlaceHourStars returns the four natal stars whose seats are determined by the
// birth-hour branch.
func PlaceHourStars(hour canon.Branch) []chart.Placement {
	source := chart.SourceRef{Layer: canon.LayerNatal, Branch: hour}
	return []chart.Placement{
		{
			ID:     canon.StarVanXuong,
			At:     canon.BranchTuat.Add(-int(hour)),
			Source: source,
			Rule:   "ansao.phu-tinh.hour.van-xuong",
		},
		{
			ID:     canon.StarVanKhuc,
			At:     canon.BranchThin.Add(int(hour)),
			Source: source,
			Rule:   "ansao.phu-tinh.hour.van-khuc",
		},
		{
			ID:     canon.StarDiaKhong,
			At:     canon.BranchHoi.Add(-int(hour)),
			Source: source,
			Rule:   "ansao.phu-tinh.hour.dia-khong",
		},
		{
			ID:     canon.StarDiaKiep,
			At:     canon.BranchHoi.Add(int(hour)),
			Source: source,
			Rule:   "ansao.phu-tinh.hour.dia-kiep",
		},
	}
}

// PlaceMonthStars returns natal stars keyed directly by lunar month.
func PlaceMonthStars(lunarMonth int) []chart.Placement {
	source := chart.SourceRef{Layer: canon.LayerNatal}
	return []chart.Placement{
		{
			ID:     canon.StarTaPhu,
			At:     canon.BranchThin.Add(lunarMonth - 1),
			Source: source,
			Rule:   "ansao.phu-tinh.month.ta-phu",
		},
		{
			ID:     canon.StarHuuBat,
			At:     canon.BranchTuat.Add(-(lunarMonth - 1)),
			Source: source,
			Rule:   "ansao.phu-tinh.month.huu-bat",
		},
		{
			ID:     canon.StarThienHinh,
			At:     canon.BranchTuat.Add(lunarMonth - 2),
			Source: source,
			Rule:   "ansao.phu-tinh.month.thien-hinh",
		},
		{
			ID:     canon.StarThienRieu,
			At:     canon.Branch(lunarMonth % canon.BranchCount),
			Source: source,
			Rule:   "ansao.phu-tinh.month.thien-rieu",
		},
		{
			ID:     canon.StarThienY,
			At:     canon.Branch(lunarMonth % canon.BranchCount),
			Source: source,
			Rule:   "ansao.phu-tinh.month.thien-y",
		},
		{
			ID:     canon.StarThienGiai,
			At:     canon.BranchThan.Add(lunarMonth - 1),
			Source: source,
			Rule:   "ansao.phu-tinh.month.thien-giai",
		},
		{
			ID:     canon.StarDiaGiai,
			At:     canon.BranchMui.Add(lunarMonth - 1),
			Source: source,
			Rule:   "ansao.phu-tinh.month.dia-giai",
		},
	}
}

// PlaceStemStars returns table-driven natal stars keyed by birth-year stem.
func PlaceStemStars(yearStem canon.Stem) []chart.Placement {
	out := make([]chart.Placement, 0, len(stemStars))
	for _, s := range stemStars {
		out = append(out, chart.Placement{
			ID:     s.id,
			At:     s.branch[yearStem],
			Source: chart.SourceRef{Layer: canon.LayerNatal, Stem: yearStem},
			Rule:   s.rule,
		})
	}
	return out
}

func triadBranch(yearBranch, thanTyThin, tiDauSuu, danNgoTuat, hoiMaoMui canon.Branch) canon.Branch {
	switch yearBranch {
	case canon.BranchThan, canon.BranchTy, canon.BranchThin:
		return thanTyThin
	case canon.BranchTi, canon.BranchDau, canon.BranchSuu:
		return tiDauSuu
	case canon.BranchDan, canon.BranchNgo, canon.BranchTuat:
		return danNgoTuat
	default: // Hợi, Mão, Mùi
		return hoiMaoMui
	}
}

func coQuaBranches(yearBranch canon.Branch) (canon.Branch, canon.Branch) {
	switch yearBranch {
	case canon.BranchHoi, canon.BranchTy, canon.BranchSuu:
		return canon.BranchDan, canon.BranchTuat
	case canon.BranchDan, canon.BranchMao, canon.BranchThin:
		return canon.BranchTi, canon.BranchSuu
	case canon.BranchTi, canon.BranchNgo, canon.BranchMui:
		return canon.BranchThan, canon.BranchThin
	default: // Thân, Dậu, Tuất
		return canon.BranchHoi, canon.BranchMui
	}
}

func phaToaiBranch(yearBranch canon.Branch) canon.Branch {
	switch int(yearBranch) % 3 {
	case 0:
		return canon.BranchTi
	case 1:
		return canon.BranchSuu
	default:
		return canon.BranchDau
	}
}

// PlaceYearBranchStars returns natal stars keyed by birth-year branch.
func PlaceYearBranchStars(yearBranch canon.Branch) []chart.Placement {
	source := chart.SourceRef{Layer: canon.LayerNatal, Branch: yearBranch}
	coThan, quaTu := coQuaBranches(yearBranch)
	add := func(id canon.StarID, at canon.Branch, rule canon.RuleID) chart.Placement {
		return chart.Placement{ID: id, At: at, Source: source, Rule: rule}
	}
	return []chart.Placement{
		add(canon.StarThienMa, triadBranch(yearBranch, canon.BranchDan, canon.BranchHoi, canon.BranchThan, canon.BranchTi), "ansao.phu-tinh.year-branch.thien-ma"),
		add(canon.StarDaoHoa, triadBranch(yearBranch, canon.BranchDau, canon.BranchNgo, canon.BranchMao, canon.BranchTy), "ansao.phu-tinh.year-branch.dao-hoa"),
		add(canon.StarHongLoan, canon.BranchMao.Add(-int(yearBranch)), "ansao.phu-tinh.year-branch.hong-loan"),
		add(canon.StarThienHi, canon.BranchDau.Add(-int(yearBranch)), "ansao.phu-tinh.year-branch.thien-hi"),
		add(canon.StarCoThan, coThan, "ansao.phu-tinh.year-branch.co-than"),
		add(canon.StarQuaTu, quaTu, "ansao.phu-tinh.year-branch.qua-tu"),
		add(canon.StarHoaCai, triadBranch(yearBranch, canon.BranchThin, canon.BranchSuu, canon.BranchTuat, canon.BranchMui), "ansao.phu-tinh.year-branch.hoa-cai"),
		add(canon.StarLongTri, canon.BranchThin.Add(int(yearBranch)), "ansao.phu-tinh.year-branch.long-tri"),
		add(canon.StarPhuongCac, canon.BranchTuat.Add(-int(yearBranch)), "ansao.phu-tinh.year-branch.phuong-cac"),
		add(canon.StarGiaiThan, canon.BranchTuat.Add(-int(yearBranch)), "ansao.phu-tinh.year-branch.giai-than"),
		add(canon.StarKiepSat, triadBranch(yearBranch, canon.BranchTi, canon.BranchDan, canon.BranchHoi, canon.BranchThan), "ansao.phu-tinh.year-branch.kiep-sat"),
		add(canon.StarThienKhoc, canon.BranchNgo.Add(-int(yearBranch)), "ansao.phu-tinh.year-branch.thien-khoc"),
		add(canon.StarThienHu, canon.BranchNgo.Add(int(yearBranch)), "ansao.phu-tinh.year-branch.thien-hu"),
		add(canon.StarPhaToai, phaToaiBranch(yearBranch), "ansao.phu-tinh.year-branch.pha-toai"),
		add(canon.StarThienDuc, yearBranch.Add(9), "ansao.phu-tinh.year-branch.thien-duc"),
		add(canon.StarNguyetDuc, yearBranch.Add(5), "ansao.phu-tinh.year-branch.nguyet-duc"),
	}
}

// PlaceDayStars returns stars that are derived by counting the lunar day from
// month/hour anchor stars.
func PlaceDayStars(lunarDay, lunarMonth int, hour canon.Branch) []chart.Placement {
	taPhu := canon.BranchThin.Add(lunarMonth - 1)
	huuBat := canon.BranchTuat.Add(-(lunarMonth - 1))
	vanXuong := canon.BranchTuat.Add(-int(hour))
	vanKhuc := canon.BranchThin.Add(int(hour))
	source := chart.SourceRef{Layer: canon.LayerNatal}
	return []chart.Placement{
		{
			ID:     canon.StarTamThai,
			At:     taPhu.Add(lunarDay - 1),
			Source: source,
			Rule:   "ansao.phu-tinh.day.tam-thai",
		},
		{
			ID:     canon.StarBatToa,
			At:     huuBat.Add(-(lunarDay - 1)),
			Source: source,
			Rule:   "ansao.phu-tinh.day.bat-toa",
		},
		{
			ID:     canon.StarAnQuang,
			At:     vanXuong.Add(lunarDay - 2),
			Source: source,
			Rule:   "ansao.phu-tinh.day.an-quang",
		},
		{
			ID:     canon.StarThienQuy,
			At:     vanKhuc.Add(-(lunarDay - 2)),
			Source: source,
			Rule:   "ansao.phu-tinh.day.thien-quy",
		},
	}
}

// PlaceDauQuan counts from the birth-year branch backward to the lunar month,
// then forward to the birth hour.
func PlaceDauQuan(yearBranch canon.Branch, lunarMonth int, hour canon.Branch) chart.Placement {
	return chart.Placement{
		ID:     canon.StarDauQuan,
		At:     yearBranch.Add(-(lunarMonth - 1)).Add(int(hour)),
		Source: chart.SourceRef{Layer: canon.LayerNatal, Branch: yearBranch},
		Rule:   "ansao.phu-tinh.month-hour.dau-quan",
	}
}

// PlaceSecondaryAnchorStars returns simple derivatives of year branch and
// Văn Khúc's hour anchor.
func PlaceSecondaryAnchorStars(yearBranch, hour canon.Branch) []chart.Placement {
	vanKhuc := canon.BranchThin.Add(int(hour))
	source := chart.SourceRef{Layer: canon.LayerNatal}
	return []chart.Placement{
		{
			ID:     canon.StarThienKhong,
			At:     yearBranch.Add(1),
			Source: chart.SourceRef{Layer: canon.LayerNatal, Branch: yearBranch},
			Rule:   "ansao.phu-tinh.year-branch.thien-khong",
		},
		{
			ID:     canon.StarPhongCao,
			At:     vanKhuc.Add(-2),
			Source: source,
			Rule:   "ansao.phu-tinh.hour.phong-cao",
		},
		{
			ID:     canon.StarThaiPhu,
			At:     vanKhuc.Add(2),
			Source: source,
			Rule:   "ansao.phu-tinh.hour.thai-phu",
		},
	}
}

// PlaceMenhThanYearStars returns stars counted from Mệnh and Thân by the
// birth-year branch offset.
func PlaceMenhThanYearStars(menh, than, yearBranch canon.Branch) []chart.Placement {
	source := chart.SourceRef{Layer: canon.LayerNatal, Branch: yearBranch}
	return []chart.Placement{
		{
			ID:     canon.StarThienTai,
			At:     menh.Add(int(yearBranch)),
			Source: source,
			Rule:   "ansao.phu-tinh.menh-year.thien-tai",
		},
		{
			ID:     canon.StarThienTho,
			At:     than.Add(int(yearBranch)),
			Source: source,
			Rule:   "ansao.phu-tinh.than-year.thien-tho",
		},
	}
}

func hoaTinhBase(yearBranch canon.Branch) canon.Branch {
	switch yearBranch {
	case canon.BranchThan, canon.BranchTy, canon.BranchThin:
		return canon.BranchDan
	case canon.BranchTi, canon.BranchDau, canon.BranchSuu:
		return canon.BranchMao
	case canon.BranchDan, canon.BranchNgo, canon.BranchTuat:
		return canon.BranchSuu
	default: // Hợi, Mão, Mùi
		return canon.BranchDau
	}
}

func linhTinhBase(yearBranch canon.Branch) canon.Branch {
	switch yearBranch {
	case canon.BranchDan, canon.BranchNgo, canon.BranchTuat:
		return canon.BranchMao
	default:
		return canon.BranchTuat
	}
}

// PlaceFireBellStars returns Hỏa Tinh and Linh Tinh from the year-branch triad,
// birth-hour branch, and chart direction. Linh Tinh counts opposite Hỏa Tinh.
func PlaceFireBellStars(yearBranch canon.Branch, forward bool, hour canon.Branch) []chart.Placement {
	hoaStep := int(hour)
	linhStep := -int(hour)
	if !forward {
		hoaStep = -hoaStep
		linhStep = -linhStep
	}
	source := chart.SourceRef{Layer: canon.LayerNatal, Branch: yearBranch}
	return []chart.Placement{
		{
			ID:     canon.StarHoaTinh,
			At:     hoaTinhBase(yearBranch).Add(hoaStep),
			Source: source,
			Rule:   "ansao.phu-tinh.fire-bell.hoa-tinh",
		},
		{
			ID:     canon.StarLinhTinh,
			At:     linhTinhBase(yearBranch).Add(linhStep),
			Source: source,
			Rule:   "ansao.phu-tinh.fire-bell.linh-tinh",
		},
	}
}
