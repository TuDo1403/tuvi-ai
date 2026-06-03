package oracle

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

var roleByName = map[string]canon.PalaceRole{
	"Mệnh": canon.RoleSelf, "Huynh đệ": canon.RoleSiblings, "Phu thê": canon.RoleSpouse,
	"Tử tức": canon.RoleChildren, "Tài bạch": canon.RoleWealth, "Tật ách": canon.RoleHealth,
	"Thiên di": canon.RoleTravel, "Nô bộc": canon.RoleFriends, "Quan lộc": canon.RoleCareer,
	"Điền trạch": canon.RoleProperty, "Phúc đức": canon.RoleFortune, "Phụ mẫu": canon.RoleParents,
}

var lifeStageByName = map[string]canon.LifeStage{
	"Trường sinh": canon.LifeBirth, "Mộc dục": canon.LifeBath, "Quan đới": canon.LifeCap,
	"Lâm quan": canon.LifeOffice, "Đế vượng": canon.LifePeak, "Suy": canon.LifeDecline,
	"Bệnh": canon.LifeSick, "Tử": canon.LifeDeath, "Mộ": canon.LifeTomb,
	"Tuyệt": canon.LifeExtinct, "Thai": canon.LifeConceive, "Dưỡng": canon.LifeNurture,
}

var brightnessByStatus = map[string]canon.Brightness{
	"M": canon.BrightnessMieu, "V": canon.BrightnessVuong, "Đ": canon.BrightnessDac,
	"B": canon.BrightnessBinh, "H": canon.BrightnessHam, "": canon.BrightnessNone,
}

var stemByName = map[string]canon.Stem{
	"Giáp": canon.StemGiap, "Ất": canon.StemAt, "Bính": canon.StemBinh, "Đinh": canon.StemDinh,
	"Mậu": canon.StemMau, "Kỷ": canon.StemKy, "Canh": canon.StemCanh, "Tân": canon.StemTan,
	"Nhâm": canon.StemNham, "Quý": canon.StemQuy,
}

// branchByName accepts both cohoc spellings (Tí/Tị) and ours (Tý/Tỵ).
var branchByName = map[string]canon.Branch{
	"Tý": canon.BranchTy, "Tí": canon.BranchTy, "Sửu": canon.BranchSuu, "Dần": canon.BranchDan,
	"Mão": canon.BranchMao, "Thìn": canon.BranchThin, "Tỵ": canon.BranchTi, "Tị": canon.BranchTi,
	"Ngọ": canon.BranchNgo, "Mùi": canon.BranchMui, "Thân": canon.BranchThan, "Dậu": canon.BranchDau,
	"Tuất": canon.BranchTuat, "Hợi": canon.BranchHoi,
}

var bureauByCuc2 = map[int]chart.Bureau{
	2: chart.BureauWater2, 3: chart.BureauWood3, 4: chart.BureauMetal4,
	5: chart.BureauEarth5, 6: chart.BureauFire6,
}

// polarityGender splits AmDuong like "Dương Nam".
func polarityGender(amDuong string) (canon.Polarity, bool, bool) {
	pol := canon.Yang
	switch {
	case len(amDuong) >= len("Âm") && amDuong[:len("Âm")] == "Âm":
		pol = canon.Yin
	}
	male := len(amDuong) >= len("Nam") && amDuong[len(amDuong)-len("Nam"):] == "Nam"
	ok := amDuong != ""
	return pol, male, ok
}
