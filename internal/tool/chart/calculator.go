package chart

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/log"
)

// ChartCalculator handles chart calculations and transformations
type ChartCalculator struct {
	apiClient *APIClient
}

// NewChartCalculator creates a new chart calculator
func NewChartCalculator() *ChartCalculator {
	return &ChartCalculator{
		apiClient: NewAPIClient(),
	}
}

// CreateChart creates a new chart from user parameters
func (cc *ChartCalculator) CreateChart(solar, male, hour, minute, day, month, year, targetYear int) (*Chart, error) {
	earthlyBranch, _ := GetEarthlyBranchFromHourAndMinute(hour, minute)

	req := ChartRequest{
		Name:          "Anon",
		Solar:         solar,
		Male:          male,
		EarthlyBranch: earthlyBranch,
		Day:           day,
		Month:         month,
		Year:          year,
		Hour:          hour,
		Minute:        minute,
		TargetYear:    targetYear,
	}

	rawData, err := cc.apiClient.FetchChart(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch chart data: %w", err)
	}

	chart := cc.transformRawData(rawData)
	chart.UserInfo = UserInfo{
		Solar:         solar,
		Male:          male,
		EarthlyBranch: earthlyBranch,
		Hour:          hour,
		Minute:        minute,
		Day:           day,
		Month:         month,
		Year:          year,
		TargetYear:    targetYear,
	}

	return chart, nil
}

// transformRawData converts raw API data to processed Chart
func (cc *ChartCalculator) transformRawData(raw *RawChartData) *Chart {
	chart := &Chart{
		Info: ChartInfo{
			YinYang:           raw.Info.YinYang,
			AscendantPos:      raw.Info.AscendantPos,
			YearlyStem:        raw.Info.YearlyStem,
			YearlyBranch:      raw.Info.YearlyBranch,
			Division:          raw.Info.Division,
			HourStemBranch:    raw.Info.HourStemBranch,
			DayStemBranch:     raw.Info.DayStemBranch,
			DayStemBranchStr:  raw.Info.DayStemBranchStr,
			DayStemBranchElem: raw.Info.DayStemBranchElem,
			MonthStemBranch:   raw.Info.MonthStemBranch,
			MonthStemBranchEl: raw.Info.MonthStemBranchEl,
			Time:              raw.Info.Time,
			Day:               raw.Info.Day,
			Month:             raw.Info.Month,
			Year:              raw.Info.Year,
			MonthlyPeriod:     raw.Info.MonthlyPeriod,
			Division2:         raw.Info.Division2,
			LunarAge:          raw.Info.LunarAge,
			SolarAge:          raw.Info.SolarAge,
			YearlyPeriod:      raw.Info.YearlyPeriod,
			YearlyPeriodElem:  raw.Info.YearlyPeriodElem,
			Fate:              raw.Info.Fate,
			FateElem:          raw.Info.FateElem,
			DestinyFate:       raw.Info.DestinyFate,
			SelfElement:       raw.Info.SelfElement,
			DestinyRuler:      raw.Info.DestinyRuler,
			BodyRuler:         raw.Info.BodyRuler,
			FateStarRuler:     raw.Info.FateStarRuler,
			MysticalPoint:     raw.Info.MysticalPoint,
			PalacePoint:       raw.Info.PalacePoint,
			ReceptionPalace:   raw.Info.ReceptionPalace,
			OriginalBody:      raw.Info.OriginalBody,
		},
		Palaces: raw.Palaces,
	}
	cc.markAdjacentPalacesForTuanTriet(chart)
	return chart
}

// ChartDetails holds all calculated chart details
type ChartDetails struct {
	ChartDetail         string
	DailyPeriodDetail   string // thoi = period in days
	MonthlyPeriodDetail string // nguyet = monthly
	YearlyPeriodDetail  string // tieu han = yearly
	FlowingYearDetail   string // luu nien = flowing year
	DecadePeriodDetail  string // dai van = decade period
}

// CalculateChartDetails calculates chart details at specific time
func (cc *ChartCalculator) CalculateChartDetails(chart *Chart, day, month, year int) (ChartDetails, error) {
	// Calculate chart details for specific time period

	var details ChartDetails
	var err error

	// Recalculate if target year is different
	if year != chart.UserInfo.TargetYear && year != 0 {
		chart, err = cc.CreateChart(
			chart.UserInfo.Solar,
			chart.UserInfo.Male,
			chart.UserInfo.Hour,
			chart.UserInfo.Minute,
			chart.UserInfo.Day,
			chart.UserInfo.Month,
			chart.UserInfo.Year,
			year,
		)
		if err != nil {
			return details, err
		}
	}

	// Generate basic chart analysis
	details.ChartDetail = cc.generateChartAnalysis(chart)

	if year != 0 {
		details.DecadePeriodDetail = cc.generateDecadePeriodAnalysis(chart, year)
		details.YearlyPeriodDetail = cc.generateYearlyPeriodAnalysis(chart, year)
		details.FlowingYearDetail = cc.generateFlowingYearAnalysis(chart, year)
	}

	if month != 0 {
		details.MonthlyPeriodDetail = cc.generateMonthlyPeriodAnalysis(chart, month, year)
	}

	if day != 0 {
		details.DailyPeriodDetail = cc.generateDailyPeriodAnalysis(chart, day, month, year)
	}

	return details, nil
}

// GetChartDetailAtSpecificTime provides comprehensive chart analysis for a specific time
// Adapted from the original Vietnamese TuVi analysis logic
func (cc *ChartCalculator) GetChartDetailAtSpecificTime(chart *Chart, day, month, year int) (cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail string) {
	log.Debug("GetChartDetailAtSpecificTime", "day", day, "month", month, "year", year)

	// Generate base chart analysis
	cDetail = cc.generateFullChartDetail(chart)

	if year != 0 {
		lAge := cc.CalculateLunarAge(chart, year)

		// Decade period analysis (Đại vận)
		_, dvp := cc.findDecadePeriodPalaceAtAge(chart, lAge)
		if dvp != nil {
			dvDetail = fmt.Sprintf("Đại vận (Kết quả 10 năm thành bại) rơi vào cung %s\n", dvp.GetName()) + cc.generatePalaceDetail(chart, dvp)
		}

		// Flowing year analysis (Lưu niên)
		_, lnp := cc.FindLuuNienPalaceAtAge(chart, lAge)
		if lnp != nil {
			lnDetail = fmt.Sprintf("Lưu niên (Kết quả 1 năm thành bại) rơi vào cung %s\n", lnp.GetName()) + cc.generatePalaceDetail(chart, lnp)
		}

		// Yearly period analysis (Tiểu hạn)
		thp := cc.findYearlyPeriodPalace(chart, year)
		if thp != nil {
			fss := cc.GetAllFlyingStars(chart)
			thDetail = fmt.Sprintf("Các sao lưu phát động trong năm %d: \n%s\n", year, strings.Join(fss, "\n"))
			thDetail += fmt.Sprintf("\nTiểu hạn (Quá trình 1 năm biến động) rơi vào cung %s\n", thp.GetName()) + cc.generatePalaceDetail(chart, thp)
		}

		// Analyze palace relationships
		if dvp != nil && lnp != nil {
			if cc.IsOverlapping(chart, dvp, lnp) {
				lnDetail = "Đại vận và lưu niên trùng phùng với nhau\n" + lnDetail
			}
			if cc.IsInTriangle(chart, dvp, lnp) {
				lnDetail = "Đại vận và lưu niên tam hợp với nhau\n" + lnDetail
			}
		}
		if thp != nil && dvp != nil {
			if cc.IsInTriangle(chart, thp, dvp) {
				thDetail = "Lưu niên và tiểu hạn tam hợp với nhau\n" + thDetail
			}
			if cc.IsOverlapping(chart, thp, dvp) {
				thDetail = "Lưu niên và tiểu hạn trùng phùng với nhau\n" + thDetail
			}
		}
	}

	if month != 0 {
		nvp := cc.findMonthlyPeriodPalace(chart, month)
		if nvp != nil {
			nvDetail = fmt.Sprintf("Nguyệt vận (Quá trình 1 tháng biến động) rơi vào cung %s\n", nvp.GetName()) + cc.generatePalaceDetail(chart, nvp)
		}
	}

	if day != 0 && month != 0 {
		tvp := cc.findDailyPeriodPalace(chart, day, month)
		if tvp != nil {
			tvDetail = fmt.Sprintf("Thời vận (Quá trình 1 ngày biến động) rơi vào cung %s\n", tvp.GetName()) + cc.generatePalaceDetail(chart, tvp)
		}
	}

	return cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail
}

// generateFullChartDetail creates comprehensive chart analysis
func (cc *ChartCalculator) generateFullChartDetail(chart *Chart) string {
	details := make([]string, 0)
	for _, p := range chart.Palaces {
		details = append(details, fmt.Sprintf("\nCung %s:\nCung Đại Vận %d-%d:\n%s",
			p.GetName(), p.GetDecadePeriod(), p.GetDecadePeriod()+9, cc.generatePalaceDetail(chart, &p)))
	}
	return strings.Join(details, "\n")
}

// generatePalaceDetail creates detailed analysis for a specific palace
func (cc *ChartCalculator) generatePalaceDetail(chart *Chart, p *Palace) string {
	mainStarPos := cc.GetMainStarStandingPosition(p)
	subStars := p.GetSubStars()
	combinations := cc.getCombinationsForPalace(chart, p)

	// Determine palace group
	supportingPalaces := cc.GetSupportingPalaces(chart, p)
	mainCombStr := "Nhóm:"
	if len(supportingPalaces) >= 2 {
		refPalace := supportingPalaces[1]
		switch refPalace.GetName() {
		case "Mệnh", "Tài bạch", "Quan lộc":
			mainCombStr += " Mệnh - Tài - Quan"
		case "Nô bộc", "Tử tức", "Phụ mẫu":
			mainCombStr += " Phụ - Tử - Nô"
		case "Phúc đức", "Thiên di", "Phu thê":
			mainCombStr += " Phúc - Di - Phối"
		case "Điền trạch", "Tật ách", "Huynh đệ":
			mainCombStr += " Điền - Tật - Huynh"
		}
	}

	combStrs := make([]string, len(combinations))
	for i, comb := range combinations {
		combStrs[i] = comb.String()
	}

	subStrs := make([]string, len(subStars))
	for i, st := range subStars {
		subStrs[i] = st.String()
	}

	return fmt.Sprintf("\nCung: %s\nChính tinh: %s\n%s\nPhụ tinh: %s\nTổ hợp: \n- %s\n",
		p.GetName(),
		mainStarPos, mainCombStr, strings.Join(subStrs, ", "), strings.Join(combStrs, "\n- "))
}

// getCombinationsForPalace gets star combinations for a specific palace
func (cc *ChartCalculator) getCombinationsForPalace(chart *Chart, p *Palace) []StarCombination {
	supportingPalaces := cc.GetSupportingPalaces(chart, p)
	if len(supportingPalaces) != 4 {
		log.Debug("Expected 4 supporting palaces", "got", len(supportingPalaces))
		return []StarCombination{}
	}

	currentStars := supportingPalaces[0].GetFixedStars()
	supportingStars := append(supportingPalaces[1].GetFixedStars(), supportingPalaces[2].GetFixedStars()...)
	opposingStars := append(currentStars, supportingPalaces[3].GetFixedStars()...)

	return FindCombinations([]any{chart.Info.SelfElement}, currentStars, opposingStars, supportingStars)
}

// Analysis generation methods
func (cc *ChartCalculator) generateChartAnalysis(chart *Chart) string {
	analysis := "=== TuVi Chart Analysis ===\n"

	// Add detailed palace analysis
	analysis += "\n=== Palace Analysis ===\n"
	for _, palace := range chart.Palaces {
		analysis += cc.generatePalaceDetail(chart, &palace)
	}

	// Add star combination analysis
	analysis += "\n=== Star Combinations ===\n"
	combinations := cc.findAllStarCombinations(chart)
	for _, combo := range combinations {
		analysis += fmt.Sprintf("- %s\n", combo.String())
	}

	return analysis
}

func (cc *ChartCalculator) generateDecadePeriodAnalysis(chart *Chart, year int) string {
	analysis := fmt.Sprintf("=== Decade Period Analysis for Year %d ===\n", year)

	// Find the decade period palace for this year
	decadePalace := cc.FindDecadePeriodPalace(chart, year)
	if decadePalace == nil {
		return analysis + "Unable to determine decade period palace.\n"
	}

	analysis += fmt.Sprintf("Decade Period Palace: %s\n", decadePalace.Name)
	analysis += cc.generatePalaceDetail(chart, decadePalace)

	return analysis
}

func (cc *ChartCalculator) generateYearlyPeriodAnalysis(chart *Chart, year int) string {
	analysis := fmt.Sprintf("=== Yearly Period Analysis for Year %d ===\n", year)

	// Find yearly period palace (Tiểu Hạn)
	yearlyPalace := cc.findYearlyPeriodPalace(chart, year)
	if yearlyPalace == nil {
		return analysis + "Unable to determine yearly period palace.\n"
	}

	analysis += fmt.Sprintf("Yearly Period Palace (Tiểu Hạn): %s\n", yearlyPalace.Name)
	analysis += cc.generatePalaceDetail(chart, yearlyPalace)

	return analysis
}

func (cc *ChartCalculator) generateFlowingYearAnalysis(chart *Chart, year int) string {
	analysis := fmt.Sprintf("=== Flowing Year Analysis for Year %d ===\n", year)

	// Find flowing year palace (Lưu Niên)
	flowingPalace := cc.findFlowingYearPalace(chart, year)
	if flowingPalace == nil {
		return analysis + "Unable to determine flowing year palace.\n"
	}

	analysis += fmt.Sprintf("Flowing Year Palace (Lưu Niên): %s\n", flowingPalace.Name)
	analysis += cc.generatePalaceDetail(chart, flowingPalace)

	// Analyze flowing year influences
	analysis += cc.analyzeFlowingYearInfluences(chart, flowingPalace, year)

	return analysis
}

func (cc *ChartCalculator) generateDailyPeriodAnalysis(chart *Chart, day, month, year int) string {
	analysis := fmt.Sprintf("=== Daily Period Analysis for %d/%d/%d ===\n", day, month, year)

	// Find daily period palace (Thời Vận)
	dailyPalace := cc.findDailyPeriodPalace(chart, day, month)
	if dailyPalace == nil {
		return analysis + "Unable to determine daily period palace.\n"
	}

	analysis += fmt.Sprintf("Daily Period Palace (Thời Vận): %s\n", dailyPalace.Name)
	analysis += cc.generatePalaceDetail(chart, dailyPalace)

	return analysis
}

func (cc *ChartCalculator) generateMonthlyPeriodAnalysis(chart *Chart, month, year int) string {
	analysis := fmt.Sprintf("=== Monthly Period Analysis for %d/%d ===\n", month, year)

	// Find monthly period palace
	monthlyPalace := cc.findMonthlyPeriodPalace(chart, month)
	if monthlyPalace == nil {
		return analysis + "Unable to determine monthly period palace.\n"
	}

	analysis += fmt.Sprintf("Monthly Period Palace: %s\n", monthlyPalace.Name)
	analysis += cc.generatePalaceDetail(chart, monthlyPalace)

	return analysis
}

// findAllStarCombinations finds significant star combinations in the chart
func (cc *ChartCalculator) findAllStarCombinations(chart *Chart) []StarCombination {
	var combinations []StarCombination

	for _, palace := range chart.Palaces {
		// Find combinations within each palace
		palaceCombos := FindCombinations([]any{chart.Info.SelfElement}, palace.GetMainStars(), palace.GetBadStars(), palace.GetGoodStars())
		combinations = append(combinations, palaceCombos...)
	}

	return combinations
}

// FindDecadePeriodPalace finds the palace governing the decade period for a given year
func (cc *ChartCalculator) FindDecadePeriodPalace(chart *Chart, year int) *Palace {
	// Calculate lunar age for the year
	lunarAge := cc.CalculateLunarAge(chart, year)
	if lunarAge < 1 {
		return nil
	}

	// Find palace with decade period covering this age
	for i := range chart.Palaces {
		if lunarAge >= chart.Palaces[i].GetDecadePeriod() && lunarAge < chart.Palaces[i].GetDecadePeriod()+10 {
			return &chart.Palaces[i]
		}
	}

	return nil
}

// findMonthlyPeriodPalace finds the palace governing the monthly period
func (cc *ChartCalculator) findMonthlyPeriodPalace(chart *Chart, month int) *Palace {
	// Simple implementation - find palace by monthly period
	for i := range chart.Palaces {
		// This would need proper implementation based on TuVi rules
		if (i+1)%12 == month%12 {
			return &chart.Palaces[i]
		}
	}
	return &chart.Palaces[0] // Fallback
}

func (cc *ChartCalculator) CalculateLunarAge(chart *Chart, year int) int {
	// Simple calculation - would need proper lunar calendar conversion
	birthYear := chart.UserInfo.Year
	return year - birthYear + 1
}

// Find (Tiểu Hạn) palace
func (cc *ChartCalculator) findYearlyPeriodPalace(chart *Chart, year int) *Palace {
	// Find palace based on yearly earthly branch (Tiểu Hạn)
	yearBranchIndex := year % 12
	yearBranch := GetEarthlyBranch(yearBranchIndex)
	for i := range chart.Palaces {
		if chart.Palaces[i].GetYearlyPeriod() == yearBranch {
			return &chart.Palaces[i]
		}
	}
	return &chart.Palaces[yearBranchIndex%len(chart.Palaces)] // Fallback
}

// Find (Lưu Niên) palace
func (cc *ChartCalculator) findFlowingYearPalace(chart *Chart, year int) *Palace {
	// Find flowing year palace (Lưu Niên) - typically opposite to decade period
	decadePalace := cc.FindDecadePeriodPalace(chart, year)
	if decadePalace == nil {
		return nil
	}

	// Find palace index and calculate opposite
	for i, palace := range chart.Palaces {
		if palace.GetName() == decadePalace.GetName() {
			oppositeIndex := (i + 6) % 12 // Opposite palace
			return &chart.Palaces[oppositeIndex]
		}
	}

	return &chart.Palaces[0] // Fallback
}

func (cc *ChartCalculator) findDailyPeriodPalace(chart *Chart, day, month int) *Palace {
	// Find daily period palace (Thời Vận) based on day and month
	monthlyPalace := cc.findMonthlyPeriodPalace(chart, month)
	if monthlyPalace == nil {
		return nil
	}

	// Find monthly palace index and add day offset
	for i, palace := range chart.Palaces {
		if palace.GetName() == monthlyPalace.GetName() {
			dailyIndex := (i + day - 1) % 12
			return &chart.Palaces[dailyIndex]
		}
	}

	return &chart.Palaces[0] // Fallback
}

func (cc *ChartCalculator) analyzeFlowingYearInfluences(chart *Chart, palace *Palace, year int) string {
	analysis := "\n(Lưu Niên):\n"

	analysis += "The flowing year energy emphasizes " + palace.GetName() + " palace themes.\n"

	// Analyze how flowing year interacts with decade period
	decadePalace := cc.FindDecadePeriodPalace(chart, year)
	if decadePalace != nil {
		if palace.GetName() == decadePalace.GetName() {
			analysis += "Flowing year and decade period align - amplified influences.\n"
		} else {
			analysis += "Flowing year provides counterbalance to decade period influences.\n"
		}
	}

	// Analyze star influences for the flowing year
	goodStars := palace.GetGoodStars()
	if len(goodStars) > 0 {
		analysis += "Beneficial flowing influences:\n"
		for _, star := range goodStars {
			analysis += fmt.Sprintf("- %s: Brings opportunities and support\n", star.Name)
		}
	}

	return analysis
}

// Advanced TuVi calculation methods adapted from the original logic

// FindLuuNienPalaceAtAge finds the flowing year palace for a given age using TuVi calculation rules
func (cc *ChartCalculator) FindLuuNienPalaceAtAge(chart *Chart, lAge int) (idx int, p *Palace) {
	dvi, dvp := cc.findDecadePeriodPalaceAtAge(chart, lAge)
	if dvi == -1 {
		return -1, nil
	}

	step := lAge - chart.Palaces[dvi].GetDecadePeriod()
	if step == 0 {
		return dvi, dvp
	}

	lnI := dvi
	var direction int

	for i := 0; i < step; i++ {
		if i == 0 {
			lnI = cc.GetOppositeIdx(lnI)
			continue
		}
		if i == 1 {
			direction = 1
			if chart.Palaces[(lnI+direction)%12].GetDecadePeriod() < chart.Palaces[lnI].GetDecadePeriod() {
				direction = -1
			}
			lnI = (lnI - direction + 12) % 12
			continue
		}

		lnI = (lnI + direction + 12) % 12
	}

	return lnI, &chart.Palaces[lnI]
}

// findDecadePeriodPalaceAtAge finds the decade period palace for a given age
func (cc *ChartCalculator) findDecadePeriodPalaceAtAge(chart *Chart, lAge int) (idx int, p *Palace) {
	for i := range chart.Palaces {
		if lAge >= chart.Palaces[i].GetDecadePeriod() && lAge < chart.Palaces[i].GetDecadePeriod()+10 {
			return i, &chart.Palaces[i]
		}
	}
	return -1, nil
}

// GetOppositeIdx calculates the opposite palace index (6 palaces away)
func (cc *ChartCalculator) GetOppositeIdx(pIdx int) int {
	return (pIdx + 6) % 12
}

// IsOverlapping checks if two palaces are the same (overlapping)
func (cc *ChartCalculator) IsOverlapping(chart *Chart, p1, p2 *Palace) bool {
	p1Idx := cc.indexOf(chart, p1)
	p2Idx := cc.indexOf(chart, p2)
	if p1Idx == -1 || p2Idx == -1 {
		return false
	}
	return p1Idx == p2Idx
}

// IsInTriangle checks if two palaces form a triangular relationship (tam hợp)
func (cc *ChartCalculator) IsInTriangle(chart *Chart, p1, p2 *Palace) bool {
	p1Idx := cc.indexOf(chart, p1)
	p2Idx := cc.indexOf(chart, p2)
	if p1Idx == -1 || p2Idx == -1 || p1Idx == p2Idx {
		return false
	}

	pCount := len(chart.Palaces)
	if pCount != 12 {
		return false
	}

	oppositeIdx := cc.GetOppositeIdx(p1Idx)
	return (p2Idx+2)%pCount == oppositeIdx || (p2Idx+pCount-2)%pCount == oppositeIdx
}

// GetSupportingPalaces gets the four related palaces (tam hợp quadrant)
func (cc *ChartCalculator) GetSupportingPalaces(chart *Chart, p *Palace) []*Palace {
	pIdx := cc.indexOf(chart, p)
	if pIdx == -1 {
		return nil
	}

	pCount := len(chart.Palaces)
	if pCount != 12 {
		return nil
	}
	opIdx := cc.GetOppositeIdx(pIdx)

	palaces := []*Palace{
		&chart.Palaces[pIdx],
		&chart.Palaces[(opIdx+2)%pCount],
		&chart.Palaces[(opIdx+pCount-2)%pCount],
		&chart.Palaces[opIdx],
	}

	return palaces
}

// indexOf finds the index of a palace in the chart
func (cc *ChartCalculator) indexOf(chart *Chart, palace *Palace) int {
	for i := range chart.Palaces {
		if chart.Palaces[i].GetName() == palace.GetName() {
			return i
		}
	}
	return -1
}

// GetMainStarStandingPosition analyzes main star positions in a palace
func (cc *ChartCalculator) GetMainStarStandingPosition(p *Palace) string {
	numMainStars := p.GetNumMainStars()
	mainStars := p.GetMainStars()
	starStrs := make([]string, numMainStars)
	for i, star := range mainStars {
		starStrs[i] = star.String()
	}

	switch numMainStars {
	case 2:
		starStrs = append(starStrs, "đồng cung")
	}

	if p.GetWithdrawal() == 1 {
		starStrs = append(starStrs, "gặp Triệt")
	}
	if p.GetPatrol() == 1 {
		starStrs = append(starStrs, "gặp Tuần")
	}

	earthlyBranch := GetEarthlyBranch(p.GetPalaceBranch())
	return fmt.Sprintf("%s cư tại %s",
		strings.Join(starStrs, " "),
		earthlyBranch)
}

// markAdjacentPalacesForTuanTriet marks adjacent palaces for Tuần and Triệt influences
// Tuần (巡) = Patrol/Circulate - represents unstable, wandering energy that doesn't stay fixed
// Triệt (撤) = Withdraw/Remove - represents energy being withdrawn or pulled away
func (cc *ChartCalculator) markAdjacentPalacesForTuanTriet(chart *Chart) {
	n := len(chart.Palaces)
	var trietFound, tuanFound bool

	for i := 0; i < n && (!trietFound || !tuanFound); i++ {
		if !trietFound && chart.Palaces[i].GetWithdrawal() == 1 {
			chart.Palaces[(i+1)%n].SetWithdrawal(1)
			trietFound = true
		}
		if !tuanFound && chart.Palaces[i].GetPatrol() == 1 {
			chart.Palaces[(i+1)%n].SetPatrol(1)
			tuanFound = true
		}
	}
}

// GetAllFlyingStars gets all flying stars in the chart for a specific year
func (cc *ChartCalculator) GetAllFlyingStars(chart *Chart) []string {
	fstarStrs := make([]string, 0)
	for _, palace := range chart.Palaces {
		fss := palace.GetFlyingStars()
		if len(fss) > 0 {
			s := make([]string, len(fss))
			for i, st := range fss {
				s[i] = st.Name
			}
			ss := strings.Join(s, ", ")
			fstarStrs = append(fstarStrs, fmt.Sprintf("%s phát động cung %s", ss, palace.GetName()))
		}
	}
	return fstarStrs
}
