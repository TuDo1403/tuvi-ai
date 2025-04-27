package chart

import (
	"encoding/json"
	"github.com/ethereum/go-ethereum/log"

	"fmt"
	"io"
	"net/http"
	"strings"
	"tuvi/internal/tool/chart_inspect/chi"
	"tuvi/internal/tool/chart_inspect/element"
	"tuvi/internal/tool/chart_inspect/palace"
	"tuvi/internal/tool/chart_inspect/star"
	"tuvi/internal/tool/lunar_solar"
	"tuvi/internal/util"
)

type UserInfo struct {
	solar, male, chi, hh, mm, DD, MM, YY, targetYear int
}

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
	Palaces  []palace.Palace `json:"Cac_cung"`
	userInfo UserInfo
}

func NewChart(solar, male, hh, mm, DD, MM, YY, targetYear int) *Chart {
	endpoint := "https://tuvi.cohoc.net/Core.html"
	name := "Anon"

	chi, _ := chi.GetChiFromHourAndMinute(hh, mm)

	url := fmt.Sprintf(
		"%s?&hoten=%s&isDuong=%d&isNam=%d&gio=%d&ngay=%d&thang=%d&nam=%d&mau=%d&luuthaitue=%d&gioDH=%d&gioDM=%d&kieuls=%d&namHan=%d&anTuHoa=%d&check4Hoa=%d&checkLuuKhac=%d",
		endpoint, name, solar, male, chi, DD, MM, YY, 1, 0, hh, mm, 0, targetYear, 1, 1, 1,
	)
	fmt.Println("URL:", url)

	client := &http.Client{}
	// Create a new GET request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Crit("Error creating request", "error", err)
	}

	// Send the request
	resp, err := client.Do(req)
	if err != nil {
		log.Crit("Error sending request", "error", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Crit("Error reading response body", "error", err)
	}

	// If has StatusCode, return error
	if resp.StatusCode != http.StatusOK {
		log.Crit("Error response status: ", resp.StatusCode)
	}

	// Parse the JSON response
	var parsedResp Chart
	err = json.Unmarshal(body, &parsedResp)
	if err != nil {
		log.Crit("Error parsing JSON", "error", err)
	}

	parsedResp.markTuanTriet()
	parsedResp.userInfo = UserInfo{
		solar:      solar,
		male:       male,
		chi:        chi,
		hh:         hh,
		mm:         mm,
		DD:         DD,
		MM:         MM,
		YY:         YY,
		targetYear: targetYear,
	}
	return &parsedResp
}

func (c *Chart) GetChartDetailAtSpecificTime(sdd int, smm int, syy int) (cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail string) {
	log.Debug("GetChartDetailAtSpecificTime", "sdd", sdd, "smm", smm, "syy", syy)
	info := c.userInfo

	if syy != info.targetYear && syy != 0 {
		c = NewChart(info.solar, info.male, info.hh, info.mm, info.DD, info.MM, info.YY, syy)
	}
	cDetail = c.GetFullChartDetail()

	if syy != 0 {
		_, dvp := c.FindDaiVanPalaceAtYear(syy)
		dvDetail = fmt.Sprintf("Đại vận (Kết quả 10 năm thành bại) rơi vào cung %s\n", dvp.Name) + c.IntoDetail(dvp)
		_, lnp := c.FindLuuNienPalaceAtYear(syy)
		lnDetail = fmt.Sprintf("Lưu niên (Kết quả 1 năm thành bại) rơi vào cung %s\n", lnp.Name) + c.IntoDetail(lnp)
		_, thp, fss := c.FindTieuHanPalaceAtYear(syy)
		thDetail = fmt.Sprintf("Các sao lưu phát động trong năm %d: \n%s\n", syy, util.Join("\n", fss...))
		thDetail += fmt.Sprintf("\nTiểu hạn (Quá trình 1 năm biến động) rơi vào cung %s\n", thp.Name) + c.IntoDetail(thp)

		if c.IsOverlapping(dvp, lnp) {
			lnDetail = "Đại vận và lưu niên trùng phùng với nhau\n" + lnDetail
		}
		if c.IsInTriangle(dvp, lnp) {
			lnDetail = "Đại vận và lưu niên tam hợp với nhau\n" + lnDetail
		}
		if c.IsInTriangle(thp, dvp) {
			thDetail = "Lưu niên và tiểu hạn tam hợp với nhau\n" + thDetail
		}
		if c.IsOverlapping(thp, dvp) {
			thDetail = "Lưu niên và tiểu hạn trùng phùng với nhau\n" + thDetail
		}
	}

	if smm != 0 {
		_, nvp := c.FindNguyetVanPalaceAtMonth(smm)
		nvDetail = fmt.Sprintf("Nguyệt vận (Quá trình 1 tháng biến động) rơi vào cung %s\n", nvp.Name) + c.IntoDetail(nvp)
	}

	if sdd != 0 {
		_, tvp := c.FindThoiVanPalaceAtMonth(sdd, smm)
		tvDetail = fmt.Sprintf("Thời vận (Quá trình 1 ngày biến động) rơi vào cung %s\n", tvp.Name) + c.IntoDetail(tvp)
	}

	return cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail
}

func (c *Chart) FindDaiVanPalaceAtYear(lyy int) (idx int, p *palace.Palace) {
	lAge := c.CalcLunarAge(lyy)
	if lAge < 1 {
		return -1, nil
	}
	return c.FindDaiVanPalaceAtAge(lAge)
}

func (c *Chart) FindLuuNienPalaceAtYear(lyy int) (idx int, p *palace.Palace) {
	lAge := c.CalcLunarAge(lyy)
	if lAge < 1 {
		return -1, nil
	}
	idx, p = c.FindLuuNienPalaceAtAge(lAge)
	return idx, p
}

func (c *Chart) FindDaiVanPalaceAtAge(lAge int) (idx int, p *palace.Palace) {

	for i := range c.Palaces {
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
	steps := make([]string, 0)
	steps = append(steps, dvp.Name)

	step := lAge - c.Palaces[dvi].DaiVan
	if step == 0 {
		return dvi, dvp
	}

	lnI := dvi
	var direction int

	for i := range step {
		if i == 0 {
			lnI = getOppositeIdx(lnI)
			steps = append(steps, c.Palaces[lnI].Name)
			continue
		}
		if i == 1 {
			direction = 1
			if c.Palaces[(lnI+direction)%12].DaiVan < c.Palaces[lnI].DaiVan {
				direction = -1
			}
			lnI = (lnI - direction + 12) % 12
			steps = append(steps, c.Palaces[lnI].Name)

			continue
		}

		lnI = (lnI + direction + 12) % 12
		log.Trace("FindDaiVanPalaceAtYear", "lAge", lAge, "steps", steps, "idx", lnI)
		steps = append(steps, c.Palaces[lnI].Name)
	}

	log.Trace("FindDaiVanPalaceAtYear", "lAge", lAge, "steps", steps)

	return lnI, &c.Palaces[lnI]
}

func (c *Chart) FindThoiVanPalaceAtMonth(ldd, lmm int) (idx int, p *palace.Palace) {
	if ldd < 1 || ldd > 31 {
		return -1, nil
	}
	nvi, _ := c.FindNguyetVanPalaceAtMonth(lmm)
	if nvi == -1 {
		return -1, nil
	}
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

func (c *Chart) FindTieuHanPalaceAtYear(lyy int) (idx int, p *palace.Palace, fss []string) {
	chiYear := chi.GetChi(lyy)
	fss = c.GetAllFlyingStars()
	for i := range c.Palaces {
		if c.Palaces[i].TieuHan == chiYear {
			return i, &c.Palaces[i], fss
		}
	}
	return -1, nil, nil
}

func (c *Chart) GetAllFlyingStars() []string {
	fstarStrs := make([]string, 0)
	for _, palace := range c.Palaces {
		fss := palace.GetFlyingStars()
		if len(fss) > 0 {
			s := make([]string, len(fss))
			for i, st := range fss {
				s[i] = st.String()
			}
			ss := util.Join(", ", s...)
			fstarStrs = append(fstarStrs, fmt.Sprintf("%s phát động cung %s", ss, palace.Name))
		}
	}
	return fstarStrs
}

func (c *Chart) GetFullChartDetail() string {
	details := make([]string, 0)
	for _, p := range c.Palaces {
		details = append(details, fmt.Sprintf("\nCung %s:\nCung Đại Vận %d-%d:\n%s", p.Name, p.DaiVan, p.DaiVan+9, c.IntoDetail(&p)))
	}
	return util.Join("\n", details...)
}

func (c *Chart) IntoDetail(p *palace.Palace) string {
	mainStarPos := c.GetMainStarStandingPosition(p)
	subStars := p.GetSubStars()
	combinations := c.GetCombinations(p)
	refPalace := c.GetSupportingPalaces(p)[1]

	mainCombStr := "Tổ hợp"
	if refPalace.Name == palace.DestinyPalace.String() || refPalace.Name == palace.WealthPalace.String() || refPalace.Name == palace.CareerPalace.String() {
		mainCombStr += " Mệnh - Tài - Quan"
	}
	if refPalace.Name == palace.ServantsPalace.String() || refPalace.Name == palace.ChildrenPalace.String() || refPalace.Name == palace.ParentsPalace.String() {
		mainCombStr += " Phụ - Tử - Nô"
	}
	if refPalace.Name == palace.BlessingPalace.String() || refPalace.Name == palace.TravelPalace.String() || refPalace.Name == palace.SpousePalace.String() {
		mainCombStr += " Phúc - Di - Phối"
	}
	if refPalace.Name == palace.PropertyPalace.String() || refPalace.Name == palace.HealthPalace.String() || refPalace.Name == palace.BrothersPalace.String() {
		mainCombStr += " Điền - Tật - Huynh"
	}

	combStrs := make([]string, len(combinations))
	for i, comb := range combinations {
		combStrs[i] = comb.String()
	}
	subStrs := make([]string, len(subStars))
	for i, st := range subStars {
		subStrs[i] = st.String()
	}

	return fmt.Sprintf("%s\nChính tinh: %s\nPhụ tinh: %s\nTổ hợp cách: \n- %s\n", mainCombStr, mainStarPos, util.Join(",", subStrs...), util.Join("\n- ", combStrs...))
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
		log.Crit("Expected 4 supporting palaces, got %d", len(supportingPalaces))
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

func (c *Chart) IsOverlapping(p1, p2 *palace.Palace) bool {
	p1Idx := c.indexOf(p1)
	p2Idx := c.indexOf(p2)
	if p1Idx == -1 || p2Idx == -1 {
		return false
	}

	if p1Idx == p2Idx {
		return true
	}

	return false
}

func (c *Chart) IsInTriangle(p1, p2 *palace.Palace) bool {
	p1Idx := c.indexOf(p1)
	p2Idx := c.indexOf(p2)
	if p1Idx == -1 || p2Idx == -1 {
		return false
	}

	if p1Idx == p2Idx {
		return false
	}

	pCount := len(c.Palaces)
	if pCount != 12 {
		return false
	}

	oppositeIdx := getOppositeIdx(p1Idx)

	return (p2Idx+2)%pCount == oppositeIdx || (p2Idx+pCount-2)%pCount == oppositeIdx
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

func (c *Chart) CalcLunarAge(lyy int) int {
	byy, err := lunar_solar.ParseZodiacYear(c.Info.Nam, 1950, 2125)
	if err != nil {
		return -1
	}
	lAge := lyy - byy + 1
	return lAge
}

func (c *Chart) indexOf(palace *palace.Palace) int {
	for i := 0; i < len(c.Palaces); i++ {
		if c.Palaces[i].Name == palace.Name {
			return i
		}
	}

	return -1
}

func asString(stss []star.Star) string {
	strs := make([]string, len(stss))
	for i, st := range stss {
		strs[i] = st.String()
	}
	return util.Join(",", strs...)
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
