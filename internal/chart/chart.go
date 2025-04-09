package chart

import "tuvi/internal/util"

type Chart struct {
	Info struct {
		YingYang          string      `json:"AmDuong"`
		AscendantPos      int         `json:"VTMenh"`
		YearHeavenlyStem  int         `json:"CanNam"`
		YearEarthlyBranch int         `json:"ChiNam"`
		SoCuc             int         `json:"SoCuc"`
		HourStemBranch    string      `json:"GioCC"`
		DayStemBranch     int         `json:"GioCCNH"`
		NgayCC            string      `json:"NgayCC"`
		NgayCCNH          int         `json:"NgayCCNH"`
		ThangCC           string      `json:"ThangCC"`
		ThangCCNH         int         `json:"ThangCCNH"`
		Gio               string      `json:"Gio"`
		Ngay              int         `json:"Ngay"`
		Thang             int         `json:"Thang"`
		Nam               string      `json:"Nam"`
		NguyetHan         string      `json:"NguyetHan"`
		Cuc2              int         `json:"Cuc2"`
		TuoiAm            int         `json:"Tuoi"`
		TuoiDuong         int         `json:"Tuoi2"`
		NamHan            string      `json:"NamHan"`
		NguHanhHan        int         `json:"NguHanhHan"`
		Cuc               string      `json:"Cuc"`
		CucNH             int         `json:"CucNH"`
		MenhCuc           string      `json:"MenhCuc"`
		MenhCuc2          int         `json:"MenhCuc2"`
		ChuMenh           string      `json:"ChuMenh"`
		ChuThan           string      `json:"ChuThan"`
		SaoChuCuc         string      `json:"SaoChuCuc"`
		DiemHuyenKhi      string      `json:"DiemHuyenKhi"`
		DiemCungKhi       string      `json:"DiemCungKhi"`
		LaiNhanCung       string      `json:"LaiNhanCung"`
		NguyenThan        string      `json:"NguyenThan"`
		CsrfToken         *string     `json:"csrfToken,omitempty"`
		Note              string      `json:"Note"`
		Slug              interface{} `json:"Slug"`
	} `json:"Info"`
	Palaces []Palace `json:"Cac_cung"`
}

func (c *Chart) GetCombinations(palace PalaceType) []string {
	supportingPalaces := c.GetSupportingPalaces(palace)
	if len(supportingPalaces) == 0 {
		return nil
	}

	currentIds := BulkGetRawStarIds(supportingPalaces[0].GetAllFixedStars())
	opposingStarIds := append(currentIds, BulkGetRawStarIds(supportingPalaces[3].GetAllFixedStars())...)
	trineStarIds := append(currentIds,
		append(
			BulkGetRawStarIds(supportingPalaces[1].GetAllFixedStars()),
			BulkGetRawStarIds(supportingPalaces[2].GetAllFixedStars())...,
		)...,
	)

	return c.findCombinations(currentIds, opposingStarIds, trineStarIds)
}

func (c *Chart) findCombinations(currentIds, opposingStarIds, trineStarIds []int) []string {
	foundCombs := make([]string, 0)

	for _, comb := range Combinations {
		for _, method := range comb.Methods {
			var starIds []int
			switch method {
			case Conjunction:
				starIds = currentIds
			case Opposition:
				starIds = opposingStarIds
			case Trine:
				starIds = trineStarIds
			default:
				continue
			}

			allCombinations := util.Combine(starIds, len(comb.Stars))
			if util.Contains(allCombinations, Raws(comb.Stars)) {
				foundCombs = append(foundCombs, comb.Name)
				break // Exit the loop if we found a match to avoid duplicates
			}
		}
	}

	if len(foundCombs) == 0 {
		return nil
	}
	return foundCombs
}

func (c *Chart) GetSupportingPalaces(palace PalaceType) []*Palace {
	palaceIdx := c.indexOf(palace)
	if palaceIdx == -1 {
		return nil
	}

	palaceCount := len(c.Palaces)
	if palaceCount != 12 {
		return nil
	}
	oppositeIdx := (palaceIdx + 6) % palaceCount

	palaces := []*Palace{
		&c.Palaces[palaceIdx],
		&c.Palaces[(oppositeIdx+2)%palaceCount],
		&c.Palaces[(oppositeIdx+palaceCount-2)%palaceCount],
		&c.Palaces[oppositeIdx],
	}

	return palaces
}

func (c *Chart) indexOf(palace PalaceType) int {
	for i := 0; i < len(c.Palaces); i++ {
		if PalaceTypes[c.Palaces[i].Name] == palace {
			return i
		}
	}

	return -1
}
