package chart_test

import (
	"fmt"
	"testing"
	"time"
	"tuvi/internal/tool/chart"

	"github.com/ethereum/go-ethereum/log"
)

// Advanced tests for edge cases and complex scenarios
// NOTE: Most tests in this file are disabled due to Palace fields being made private
// These tests would need to be rewritten to use constructor methods or test the API instead

// Test edge cases for zodiac calculations
func TestZodiacEdgeCases(t *testing.T) {
	testCases := []struct {
		hour        int
		minute      int
		expectError bool
		description string
	}{
		{-1, 0, true, "negative hour"},
		{24, 0, true, "hour too large"},
		{0, -1, true, "negative minute"},
		{0, 60, true, "minute too large"},
		{23, 59, false, "valid edge case"},
		{0, 0, false, "midnight"},
		{12, 30, false, "noon"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			index, chi := chart.GetEarthlyBranchFromHourAndMinute(tc.hour, tc.minute)

			if tc.expectError {
				if index != -1 {
					t.Errorf("Expected error for %s, but got valid index %d", tc.description, index)
				}
				if chi != "" {
					t.Errorf("Expected empty chi for %s, but got %s", tc.description, chi)
				}
			} else {
				if index == -1 {
					t.Errorf("Expected valid index for %s, but got error", tc.description)
				}
				if chi == "" {
					t.Errorf("Expected valid chi for %s, but got empty", tc.description)
				}
				fmt.Printf("%s: %02d:%02d -> Index: %d, Chi: %s\n", tc.description, tc.hour, tc.minute, index, chi)
			}
		})
	}
}

// Test star status edge cases
func TestStarStatusEdgeCases(t *testing.T) {
	// Test with nil status
	star := chart.Star{Name: "Test Star", Element: chart.Water, Status: nil}

	if star.Status != nil {
		if star.Status.IsExalted() {
			t.Error("Nil status should not be exalted")
		}
		if star.Status.IsNeutral() {
			t.Error("Nil status should not be neutral")
		}
		if star.Status.IsFallen() {
			t.Error("Nil status should not be fallen")
		}
		if star.Status.IsStrong() {
			t.Error("Nil status should not be strong")
		}
	}

	// Test with empty status
	emptyStatus := chart.StarStatus("")
	star.Status = &emptyStatus

	if star.Status.IsExalted() {
		t.Error("Empty status should not be exalted")
	}
	if star.Status.IsNeutral() {
		t.Error("Empty status should not be neutral")
	}
	if star.Status.IsFallen() {
		t.Error("Empty status should not be fallen")
	}
	if star.Status.IsStrong() {
		t.Error("Empty status should not be strong")
	}

	// Test with invalid status
	invalidStatus := chart.StarStatus("X")
	star.Status = &invalidStatus

	if star.Status.IsExalted() {
		t.Error("Invalid status should not be exalted")
	}
	if star.Status.IsNeutral() {
		t.Error("Invalid status should not be neutral")
	}
	if star.Status.IsFallen() {
		t.Error("Invalid status should not be fallen")
	}
	if star.Status.IsStrong() {
		t.Error("Invalid status should not be strong")
	}
}

// Test palace with no stars (empty palace)
func TestEmptyPalace(t *testing.T) {
	emptyPalace := chart.NewEmptyPalace("Empty Palace")

	// In TuVi, empty palaces automatically get VCD (Vô chính diệu)
	if emptyPalace.IsEmpty() {
		t.Error("Palace should not be empty after TuVi processing (gets VCD)")
	}

	if !emptyPalace.HasMainStar() {
		t.Error("Empty palace should have VCD as main star")
	}

	if emptyPalace.GetStarCount() != 1 {
		t.Errorf("Empty palace should have 1 star (VCD), got %d", emptyPalace.GetStarCount())
	}

	allStars := emptyPalace.GetAllStars()
	if len(allStars) != 1 {
		t.Errorf("Empty palace should return 1 star (VCD), got %d", len(allStars))
	}

	if !emptyPalace.HasStar("Vô chính diệu") {
		t.Error("Empty palace should contain VCD star")
	}

	foundStar := emptyPalace.GetStarByName("Vô chính diệu")
	if foundStar == nil {
		t.Error("Empty palace should find VCD star")
	}
}

// Test palace with only one type of star
func TestSingleTypeStarPalace(t *testing.T) {
	// Palace with only main stars
	mainOnlyPalace := chart.NewPalace("Main Only Palace", []chart.Star{chart.TuVi, chart.ThienPhu}, []chart.Star{}, []chart.Star{})

	if mainOnlyPalace.IsEmpty() {
		t.Error("Palace with main stars should not be empty")
	}

	if !mainOnlyPalace.HasMainStar() {
		t.Error("Palace should have main stars")
	}

	if mainOnlyPalace.GetStarCount() != 2 {
		t.Errorf("Expected 2 stars, got %d", mainOnlyPalace.GetStarCount())
	}

	// Palace with only good stars - gets VCD automatically since no main stars
	goodOnlyPalace := chart.NewPalace("Good Only Palace", []chart.Star{}, []chart.Star{chart.HoaLoc, chart.TaPhu}, []chart.Star{})

	if goodOnlyPalace.IsEmpty() {
		t.Error("Palace with good stars should not be empty")
	}

	if !goodOnlyPalace.HasMainStar() {
		t.Error("Palace should have VCD as main star when no main stars present")
	}

	if goodOnlyPalace.GetStarCount() != 3 {
		t.Errorf("Expected 3 stars (2 good + VCD), got %d", goodOnlyPalace.GetStarCount())
	}

	// Palace with only bad stars - gets VCD automatically since no main stars
	badOnlyPalace := chart.NewPalace("Bad Only Palace", []chart.Star{}, []chart.Star{}, []chart.Star{chart.HoaKy, chart.DiaKhong})

	if badOnlyPalace.IsEmpty() {
		t.Error("Palace with bad stars should not be empty")
	}

	if !badOnlyPalace.HasMainStar() {
		t.Error("Palace should have VCD as main star when no main stars present")
	}

	if badOnlyPalace.GetStarCount() != 3 {
		t.Errorf("Expected 3 stars (2 bad + VCD), got %d", badOnlyPalace.GetStarCount())
	}
}

// Test star type classification
func TestStarTypeClassification(t *testing.T) {
	// Test main star (no type specified)
	mainStar := chart.TuVi
	if !mainStar.IsMainStar() {
		t.Error("TuVi should be classified as main star")
	}
	if mainStar.IsFixedStar() {
		t.Error("TuVi should not be classified as fixed star")
	}
	if mainStar.IsFlyingStar() {
		t.Error("TuVi should not be classified as flying star")
	}

	// Test fixed star
	fixedStar := chart.HoaLoc
	if fixedStar.IsMainStar() {
		t.Error("HoaLoc should not be classified as main star")
	}
	if !fixedStar.IsFixedStar() {
		t.Error("HoaLoc should be classified as fixed star")
	}
	if fixedStar.IsFlyingStar() {
		t.Error("HoaLoc should not be classified as flying star")
	}

	// Test flying star
	flyingStarType := chart.FlyingStar
	flyingStar := chart.Star{Name: "Flying Test", Type: &flyingStarType}
	if flyingStar.IsMainStar() {
		t.Error("Flying star should not be classified as main star")
	}
	if flyingStar.IsFixedStar() {
		t.Error("Flying star should not be classified as fixed star")
	}
	if !flyingStar.IsFlyingStar() {
		t.Error("Flying star should be classified as flying star")
	}
}

// Test element compatibility comprehensive scenarios
func TestElementCompatibilityComprehensive(t *testing.T) {
	elements := []chart.Element{chart.Water, chart.Wood, chart.Fire, chart.Earth, chart.Metal}

	// Test generating cycle (相生)
	generatingPairs := map[chart.Element]chart.Element{
		chart.Wood:  chart.Fire,  // Wood feeds Fire
		chart.Fire:  chart.Earth, // Fire creates Earth
		chart.Earth: chart.Metal, // Earth contains Metal
		chart.Metal: chart.Water, // Metal collects Water
		chart.Water: chart.Wood,  // Water nourishes Wood
	}

	for source, target := range generatingPairs {
		sourceStar := chart.Star{Name: "Source", Element: source}
		targetStar := chart.Star{Name: "Target", Element: target}

		if !sourceStar.IsCompatibleWith(&targetStar) {
			t.Errorf("%s should be compatible with %s (generating cycle)", source.String(), target.String())
		}
	}

	// Test same element compatibility
	for _, element := range elements {
		star1 := chart.Star{Name: "Star1", Element: element}
		star2 := chart.Star{Name: "Star2", Element: element}

		if !star1.IsCompatibleWith(&star2) {
			t.Errorf("Stars with same element %s should be compatible", element.String())
		}
	}

	// Test destructive cycle (相克) - should not be compatible
	destructivePairs := map[chart.Element]chart.Element{
		chart.Wood:  chart.Earth, // Wood depletes Earth
		chart.Fire:  chart.Metal, // Fire melts Metal
		chart.Earth: chart.Water, // Earth absorbs Water
		chart.Metal: chart.Wood,  // Metal cuts Wood
		chart.Water: chart.Fire,  // Water extinguishes Fire
	}

	for source, target := range destructivePairs {
		sourceStar := chart.Star{Name: "Source", Element: source}
		targetStar := chart.Star{Name: "Target", Element: target}

		if sourceStar.IsCompatibleWith(&targetStar) {
			t.Errorf("%s should not be compatible with %s (destructive cycle)", source.String(), target.String())
		}
	}
}

// Test chart with extreme configurations
func TestExtremeChartConfigurations(t *testing.T) {
	// Chart with all palaces having maximum stars
	maxStarsChart := &chart.Chart{
		Info:    chart.ChartInfo{SelfElement: chart.Earth},
		Palaces: make([]chart.Palace, 12),
	}

	// Fill each palace with many stars
	for i := range maxStarsChart.Palaces {
		palace := chart.NewPalace(
			fmt.Sprintf("Palace %d", i+1),
			[]chart.Star{chart.TuVi, chart.ThienPhu, chart.ThaiDuong, chart.ThaiAm, chart.ThienCo},
			[]chart.Star{chart.HoaLoc, chart.HoaQuyen, chart.HoaKhoa, chart.TaPhu, chart.HuuBat},
			[]chart.Star{chart.HoaKy, chart.DiaKhong, chart.DiaKiep, chart.HoaTinh, chart.LinhTinh},
		)
		maxStarsChart.Palaces[i] = *palace
	}

	cfg := getTestConfig(log.LevelInfo)
	service := chart.NewService(cfg)

	// Test analysis with maximum stars
	start := time.Now()
	details, err := service.AnalyzeChart(maxStarsChart)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Failed to analyze chart with maximum stars: %v", err)
	}

	if details == nil {
		t.Fatal("Expected details for maximum stars chart")
	}

	fmt.Printf("Analysis of maximum stars chart took: %v\n", elapsed)

	// Test star combinations with maximum stars
	start = time.Now()
	combinations := service.FindStarCombinations(maxStarsChart)
	elapsed = time.Since(start)

	fmt.Printf("Finding combinations in maximum stars chart took: %v\n", elapsed)
	fmt.Printf("Found %d combinations in maximum stars chart\n", len(combinations))

	// Chart with minimal configuration (only one star per palace)
	minStarsChart := &chart.Chart{
		Info:    chart.ChartInfo{SelfElement: chart.Water},
		Palaces: make([]chart.Palace, 12),
	}

	stars := []chart.Star{chart.TuVi, chart.ThienPhu, chart.ThaiDuong, chart.ThaiAm, chart.ThienCo, chart.ThienDong, chart.ThienLuong, chart.ThatSat, chart.PhaQuan, chart.ThamLang, chart.CuMon, chart.LiemTrinh}

	for i := range minStarsChart.Palaces {
		palace := chart.NewPalace(
			fmt.Sprintf("Palace %d", i+1),
			[]chart.Star{stars[i]},
			[]chart.Star{},
			[]chart.Star{},
		)
		minStarsChart.Palaces[i] = *palace
	}

	// Test analysis with minimal stars
	start = time.Now()
	details, err = service.AnalyzeChart(minStarsChart)
	elapsed = time.Since(start)

	if err != nil {
		t.Fatalf("Failed to analyze chart with minimal stars: %v", err)
	}

	fmt.Printf("Analysis of minimal stars chart took: %v\n", elapsed)
}

// Test concurrent access to chart data
func TestConcurrentChartAccess(t *testing.T) {
	testChart := getMockChart()
	cfg := getTestConfig(log.LevelInfo)
	service := chart.NewService(cfg)

	// Test concurrent analysis
	const numGoroutines = 10
	results := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			// Perform various operations concurrently
			_, err := service.AnalyzeChart(testChart)
			if err != nil {
				results <- fmt.Errorf("goroutine %d analysis failed: %w", id, err)
				return
			}

			_ = service.FindStarCombinations(testChart)
			_ = service.GetDestinyPalace(testChart)
			_ = service.GetPalaceByName(testChart, "Mệnh")

			results <- nil
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		if err := <-results; err != nil {
			t.Errorf("Concurrent access failed: %v", err)
		}
	}
}

// Test memory usage with large datasets
func TestMemoryUsage(t *testing.T) {
	// Create multiple charts to test memory usage
	const numCharts = 100
	charts := make([]*chart.Chart, numCharts)

	start := time.Now()
	for i := 0; i < numCharts; i++ {
		charts[i] = getMockChart()
		charts[i].Info.Day = i // Make each chart slightly different
	}
	elapsed := time.Since(start)

	fmt.Printf("Created %d charts in %v\n", numCharts, elapsed)

	cfg := getTestConfig(log.LevelInfo)
	service := chart.NewService(cfg)

	// Analyze all charts
	start = time.Now()
	for i, testChart := range charts {
		_, err := service.AnalyzeChart(testChart)
		if err != nil {
			t.Fatalf("Failed to analyze chart %d: %v", i, err)
		}
	}
	elapsed = time.Since(start)

	fmt.Printf("Analyzed %d charts in %v (avg: %v per chart)\n",
		numCharts, elapsed, elapsed/time.Duration(numCharts))

	// Force garbage collection to test memory cleanup
	// runtime.GC()

	// Clear references
	for i := range charts {
		charts[i] = nil
	}
}

// Test error recovery and resilience
func TestErrorRecovery(t *testing.T) {
	cfg := getTestConfig(log.LevelInfo)
	service := chart.NewService(cfg)

	// Test with corrupted chart data
	corruptedChart := &chart.Chart{
		Info:    chart.ChartInfo{},
		Palaces: nil, // nil palaces
	}

	// Should handle nil palaces gracefully
	combinations := service.FindStarCombinations(corruptedChart)
	if combinations != nil {
		t.Error("Expected nil combinations for corrupted chart")
	}

	destinyPalace := service.GetDestinyPalace(corruptedChart)
	if destinyPalace != nil {
		t.Error("Expected nil destiny palace for corrupted chart")
	}

	// Test with chart having empty palaces array
	emptyChart := &chart.Chart{
		Info:    chart.ChartInfo{},
		Palaces: []chart.Palace{},
	}

	combinations = service.FindStarCombinations(emptyChart)
	if combinations != nil {
		t.Error("Expected nil combinations for empty chart")
	}

	destinyPalace = service.GetDestinyPalace(emptyChart)
	if destinyPalace != nil {
		t.Error("Expected nil destiny palace for empty chart")
	}
}

// Test performance with different chart sizes
func TestPerformanceScaling(t *testing.T) {
	cfg := getTestConfig(log.LevelInfo)
	service := chart.NewService(cfg)

	chartSizes := []int{1, 5, 12, 24, 50}

	for _, size := range chartSizes {
		testChart := &chart.Chart{
			Info:    chart.ChartInfo{SelfElement: chart.Earth},
			Palaces: make([]chart.Palace, size),
		}

		// Fill palaces with standard configuration
		for i := 0; i < size; i++ {
			palace := chart.NewPalace(
				fmt.Sprintf("Palace %d", i+1),
				[]chart.Star{chart.TuVi},
				[]chart.Star{chart.HoaLoc},
				[]chart.Star{chart.HoaKy},
			)
			testChart.Palaces[i] = *palace
		}

		// Measure analysis time
		start := time.Now()
		_, err := service.AnalyzeChart(testChart)
		analysisTime := time.Since(start)

		if err != nil {
			t.Fatalf("Failed to analyze chart with %d palaces: %v", size, err)
		}

		// Measure combination finding time
		start = time.Now()
		combinations := service.FindStarCombinations(testChart)
		combinationTime := time.Since(start)

		fmt.Printf("Chart size %d: Analysis=%v, Combinations=%v (found %d)\n",
			size, analysisTime, combinationTime, len(combinations))
	}
}

// Test data integrity and consistency
func TestDataIntegrity(t *testing.T) {
	testChart := getMockChart()

	// Verify all palaces have consistent data
	for i, palace := range testChart.Palaces {
		// Check that star counts match actual arrays
		expectedCount := len(palace.GetMainStars()) + len(palace.GetGoodStars()) + len(palace.GetBadStars())
		actualCount := palace.GetStarCount()

		if expectedCount != actualCount {
			t.Errorf("Palace %d (%s): expected count %d, got %d",
				i, palace.GetName(), expectedCount, actualCount)
		}

		// Check that all stars have valid names
		for _, star := range palace.GetAllStars() {
			if star.Name == "" {
				t.Errorf("Palace %d (%s): found star with empty name", i, palace.GetName())
			}

			// Check that element is valid
			if star.Element < chart.Water || star.Element > chart.Unknown {
				t.Errorf("Palace %d (%s): star %s has invalid element %d",
					i, palace.GetName(), star.Name, int(star.Element))
			}
		}

		// Check palace name is not empty
		if palace.GetName() == "" {
			t.Errorf("Palace %d has empty name", i)
		}
	}

	// Verify chart info consistency
	if testChart.Info.SelfElement < chart.Water || testChart.Info.SelfElement > chart.Unknown {
		t.Errorf("Chart has invalid self element: %d", int(testChart.Info.SelfElement))
	}

	// Verify user info consistency
	if testChart.UserInfo.Day < 1 || testChart.UserInfo.Day > 31 {
		t.Errorf("Chart has invalid day: %d", testChart.UserInfo.Day)
	}

	if testChart.UserInfo.Month < 1 || testChart.UserInfo.Month > 12 {
		t.Errorf("Chart has invalid month: %d", testChart.UserInfo.Month)
	}

	if testChart.UserInfo.Year < 1900 || testChart.UserInfo.Year > 2100 {
		t.Errorf("Chart has invalid year: %d", testChart.UserInfo.Year)
	}
}

// Benchmark different operations
func BenchmarkPalaceOperations(b *testing.B) {
	palace := chart.NewEmptyPalace("Test Palace")
	b.Run("GetAllStars", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = palace.GetAllStars()
		}
	})

	b.Run("GetStarCount", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = palace.GetStarCount()
		}
	})

	b.Run("HasStar", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = palace.HasStar("Tử vi")
		}
	})

	b.Run("GetStarByName", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = palace.GetStarByName("Tử vi")
		}
	})
}

func BenchmarkStarOperations(b *testing.B) {
	star1 := chart.TuVi
	star2 := chart.ThaiDuong

	b.Run("IsCompatibleWith", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = star1.IsCompatibleWith(&star2)
		}
	})

	b.Run("GetElementName", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = star1.GetElementName()
		}
	})

	b.Run("String", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = star1.String()
		}
	})
}
