package chart

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"tuvi/internal/tool/chart_inspect/chi"
	"tuvi/internal/tool/chart_inspect/element"
	"tuvi/internal/tool/chart_inspect/palace"
	"tuvi/internal/tool/chart_inspect/star"
	"tuvi/internal/util"
)

type Chart struct {
	Info struct {
		YingYang       string          `json:"AmDuong"`
		AscendantPos   int             `json:"VTMenh"`
		YearlyCan      int             `json:"CanNam"`
		YearlyChi      int             `json:"ChiNam"`
		SoCuc          int             `json:"SoCuc"`
		HourStemBranch string          `json:"GioCC"`
		DayStemBranch  int             `json:"GioCCNH"`
		NgayCC         string          `json:"NgayCC"`
		NgayCCNH       int             `json:"NgayCCNH"`
		ThangCC        string          `json:"ThangCC"`
		ThangCCNH      int             `json:"ThangCCNH"`
		Gio            string          `json:"Gio"`
		Ngay           int             `json:"Ngay"`
		Thang          int             `json:"Thang"`
		Nam            string          `json:"Nam"`
		NguyetHan      string          `json:"NguyetHan"`
		Cuc2           int             `json:"Cuc2"`
		TuoiAm         int             `json:"Tuoi"`
		TuoiDuong      int             `json:"Tuoi2"`
		NamHan         string          `json:"NamHan"`
		NguHanhHan     int             `json:"NguHanhHan"`
		Cuc            string          `json:"Cuc"`
		CucNH          int             `json:"CucNH"`
		MenhCuc        string          `json:"MenhCuc"`
		SelfElement    element.Element `json:"MenhCuc2"`
		ChuMenh        string          `json:"ChuMenh"`
		ChuThan        string          `json:"ChuThan"`
		SaoChuCuc      string          `json:"SaoChuCuc"`
		DiemHuyenKhi   string          `json:"DiemHuyenKhi"`
		DiemCungKhi    string          `json:"DiemCungKhi"`
		LaiNhanCung    string          `json:"LaiNhanCung"`
		NguyenThan     string          `json:"NguyenThan"`
	} `json:"Info"`
	Palaces []palace.Palace `json:"Cac_cung"`
}

func NewChart(solar, male, chi, hh, mm, DD, MM, YY, targetYear int) *Chart {
	endpoint := "https://tuvi.cohoc.net/Core.html"
	name := "Anon"

	url := fmt.Sprintf(
		"%s?&hoten=%s&isDuong=%d&isNam=%d&gio=%d&ngay=%d&thang=%d&nam=%d&mau=%d&luuthaitue=%d&gioDH=%d&gioDM=%d&kieuls=%d&namHan=%d&anTuHoa=%d&check4Hoa=%d&checkLuuKhac=%d",
		endpoint, name, solar, male, chi, DD, MM, YY, 1, 0, hh, mm, 0, targetYear, 1, 1, 1,
	)
	fmt.Println("URL:", url)

	client := &http.Client{}
	// Create a new GET request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal("Error creating request", "error", err)
	}

	// Send the request
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error sending request", "error", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading response body", "error", err)
	}

	// If has StatusCode, return error
	if resp.StatusCode != http.StatusOK {
		log.Fatal("Error response status: ", resp.StatusCode)
	}

	// Parse the JSON response
	var parsedResp Chart
	err = json.Unmarshal(body, &parsedResp)
	if err != nil {
		log.Fatal("Error parsing JSON", "error", err)
	}

	parsedResp.markTuanTriet()
	return &parsedResp
}

func (c *Chart) FindPalaceAtMilestone(sdd *int, smm *int, syy *int) *palace.Palace {
	// TODO: implement palace finding logic
	return nil
}

func (c *Chart) FindDaiVanPalaceAtAge(lAge int) (idx int, p *palace.Palace) {
	for i := 0; i < len(c.Palaces); i++ {
		if lAge >= c.Palaces[i].DaiVan && lAge < c.Palaces[i].DaiVan+10 {
			return i, &c.Palaces[i]
		}
	}
	return -1, nil
}

func (c *Chart) FindLuuNienPalaceAtAge(lAge int) (idx int, p *palace.Palace) {
	dvi, dvp := c.FindDaiVanPalaceAtAge(lAge)
	if dvi == -1 {
		return -1, nil
	}
	step := lAge - c.Palaces[dvi].DaiVan
	if step == 0 {
		return dvi, dvp
	}

	lnI := dvi
	var direction int

	for i := 0; i < step; i++ {
		if i == 0 {
			lnI = getOppositeIdx(lnI)
			continue
		}
		if i == 1 {
			direction = 1
			if c.Palaces[(lnI+direction)%12].DaiVan == dvp.DaiVan-1 {
				direction = -1
			}
			lnI = (lnI - direction) % 12
			continue
		}

		lnI = (lnI + direction) % 12
	}

	return lnI, &c.Palaces[lnI]
}

func (c *Chart) FindThoiVanPalaceAtMonth(ldd, lmm int) (idx int, p *palace.Palace) {
	if ldd < 1 || ldd > 31 {
		return -1, nil
	}
	nvi, nvp := c.FindNguyetVanPalaceAtMonth(lmm)
	if nvi == -1 {
		return -1, nil
	}
	fmt.Println("Nguyet van palace:", nvp, "Thang", lmm, "Thang got", nvp.NguyetVan)
	step := ldd - 1

	tvi := (nvi + step) % 12
	return tvi, &c.Palaces[tvi]
}

func (c *Chart) FindNguyetVanPalaceAtMonth(lmm int) (idx int, p *palace.Palace) {
	if lmm < 1 || lmm > 12 {
		return -1, nil
	}

	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].NguyetVan == lmm {
			return i, &c.Palaces[i]
		}
	}
	return -1, nil
}

func (c *Chart) FindTieuHanPalaceAtYear(lyy int) (idx int, p *palace.Palace) {
	chiYear := chi.GetChi(lyy)
	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].TieuHan == chiYear {
			return i, &c.Palaces[i]
		}
	}
	return -1, nil
}

func (c *Chart) IntoDetail(p *palace.Palace) string {
	mainStarPos := c.GetMainStarStandingPosition(p)
	combinations := c.GetCombinations(p)
	combStrs := make([]string, len(combinations))
	for i, comb := range combinations {
		combStrs[i] = comb.String()
	}

	return fmt.Sprintf("Chính tinh: %s\nTổ hợp cách: \n- %s\n", mainStarPos, util.Join("\n- ", combStrs...))
}

func (c *Chart) GetMainStarStandingPosition(p *palace.Palace) string {
	starStrs := make([]string, p.NChinhTinh)
	for i := 0; i < p.NChinhTinh; i++ {
		starStrs[i] = p.MainStars[i].String()
	}
	if p.NChinhTinh == 0 {
		starStrs = append(starStrs, star.Vcd.String())
	} else if p.NChinhTinh == 2 {
		starStrs = append(starStrs, "đồng cung")
	}
	if p.Triet == 1 {
		starStrs = append(starStrs, "gặp Triệt")
	}
	if p.Tuan == 1 {
		starStrs = append(starStrs, "gặp Tuần")
	}

	return util.Join(" ", starStrs...) + " cư tại " + chi.GetChi(p.ChiCung).String()
}

func (c *Chart) PrintAllStars() {
	for _, palace := range c.Palaces {
		stars := palace.GetFixedStars()
		for _, st := range stars {
			if st.Type != nil && *st.Type == star.FlyingStar {
				continue
			}

			var elm string
			switch st.Element {
			case element.WATER:
				elm = "element.WATER"
			case element.WOOD:
				elm = "element.WOOD"
			case element.FIRE:
				elm = "element.FIRE"
			case element.EARTH:
				elm = "element.EARTH"
			case element.METAL:
				elm = "element.METAL"
			default:
				elm = "Unknown"
			}

			var typeStr string
			if st.Type == nil {
				typeStr = "nil"
			} else {
				switch *st.Type {
				case star.FixedStar:
					typeStr = "star.FixedStar"
				case star.FlyingStar:
					typeStr = "star.FlyingStar"
				}
			}
			var highlightStr string
			if st.Highlight != nil {
				highlightStr = fmt.Sprintf("%d", *st.Highlight)
			} else {
				highlightStr = "nil"
			}

			variableName := strings.ReplaceAll(strings.Title(util.RemoveVietnameseAccents(st.Name)), " ", "")

			fmt.Printf("%s = Star{Name: '%s', Element: %s, Type: %s, Highlight: %v, Status: '%s'}\n", variableName, st.Name, elm, typeStr, highlightStr, func() string {
				if st.Status != nil {
					return st.Status.String()
				}
				if st.Name == "" {
					return "''"
				}
				return "nil"
			}())
		}
	}
}

func (c *Chart) GetCombinations(p *palace.Palace) []star.StarCombination {
	supportingPalaces := c.GetSupportingPalaces(p)
	if len(supportingPalaces) != 4 {
		log.Fatalf("Expected 4 supporting palaces, got %d", len(supportingPalaces))
	}

	currentStars := supportingPalaces[0].GetFixedStars()
	supportingStars :=
		append(
			supportingPalaces[1].GetFixedStars(),
			supportingPalaces[2].GetFixedStars()...,
		)
	opposingStars := append(currentStars, supportingPalaces[3].GetFixedStars()...)

	return star.FindCombinations(c.Info.SelfElement, currentStars, opposingStars, supportingStars)
}

func (c *Chart) GetSupportingPalaces(p *palace.Palace) []*palace.Palace {
	pIdx := c.indexOf(p)
	if pIdx == -1 {
		return nil
	}

	pCount := len(c.Palaces)
	if pCount != 12 {
		return nil
	}
	opIdx := getOppositeIdx(pIdx)

	palaces := []*palace.Palace{
		&c.Palaces[pIdx],
		&c.Palaces[(opIdx+2)%pCount],
		&c.Palaces[(opIdx+pCount-2)%pCount],
		&c.Palaces[opIdx],
	}

	return palaces
}

func getOppositeIdx(pIdx int) int {
	return (pIdx + 6) % 12
}

func (c *Chart) WherePalace(palaceType palace.PalaceType) *palace.Palace {
	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].Name == palaceType.String() {
			return &c.Palaces[i]
		}
	}

	return nil
}

func (c *Chart) indexOf(palace *palace.Palace) int {
	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].Name == palace.Name {
			return i
		}
	}

	return -1
}

func (c *Chart) markTuanTriet() {
	n := len(c.Palaces)
	var trietFound, tuanFound bool

	for i := 0; i < n && (!trietFound || !tuanFound); i++ {
		if !trietFound && c.Palaces[i].Triet == 1 {
			c.Palaces[(i+1)%n].Triet = 1
			trietFound = true
		}
		if !tuanFound && c.Palaces[i].Tuan == 1 {
			c.Palaces[(i+1)%n].Tuan = 1
			tuanFound = true
		}
	}
}
