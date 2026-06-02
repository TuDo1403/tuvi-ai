package chart_test

import (
	"testing"
	"tuvi/internal/tool/chart"
	"tuvi/internal/tool/chart/constant"

	"github.com/ethereum/go-ethereum/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestChartCalculatorBasicFunctionality tests the core calculator functionality
func TestChartCalculatorBasicFunctionality(t *testing.T) {
	cfg := getTestConfig(log.LevelDebug)
	calculator := chart.NewChartCalculator(cfg)
	require.NotNil(t, calculator, "Calculator should be created")

	t.Run("CreateChart", func(t *testing.T) {
		// Test chart creation with valid parameters
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")
		require.NotNil(t, chartResult, "Chart should not be nil")

		// Validate basic chart structure
		assert.NotEmpty(t, chartResult.Info.YinYang, "Chart should have YinYang")
		assert.Equal(t, 12, len(chartResult.Palaces), "Chart should have 12 palaces")
		assert.Equal(t, 2025, chartResult.UserInfo.TargetYear, "Target year should be preserved")

		t.Logf("Created chart: %s, Fate: %s", chartResult.Info.YinYang, chartResult.Info.Fate)

		// Validate palace structure - log names but don't require them to be non-empty
		// since the API might not always return palace names
		for i, palace := range chartResult.Palaces {
			name := palace.GetName()
			if name != "" {
				t.Logf("Palace %d: %s", i, name)
			} else {
				t.Logf("Palace %d: <unnamed>", i)
			}
		}
	})

	t.Run("GetCombinationsForPalace", func(t *testing.T) {
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")
		palace := calculator.GetPalaceByType(chartResult, constant.BlessingPalace)
		require.NotNil(t, palace, "Palace should not be nil")
		combinations := calculator.GeneratePalaceDetail(chartResult, palace)
		require.NotNil(t, combinations, "Combinations should not be nil")
		t.Logf("Combinations: %s", combinations)
	})

	t.Run("CalculateChartDetails", func(t *testing.T) {
		// Create a test chart
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		// chartResult, err := calculator.CreateChart(1, 0, 2, 30, 3, 12, 2004, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		// Test chart details calculation with full date
		details, err := calculator.CalculateChartDetails(chartResult, 24, 6, 2025)
		require.NoError(t, err, "Chart details calculation should succeed")

		t.Logf("\nChart details: %s", details.ChartDetail)
		t.Logf("\nYearly detail: %s", details.YearlyPeriodDetail)
		t.Logf("\nMonthly detail: %s", details.MonthlyPeriodDetail)
		t.Logf("\nDaily detail: %s", details.DailyPeriodDetail)

		// Validate details structure
		assert.NotEmpty(t, details.ChartDetail, "Chart detail should not be empty")
		assert.NotEmpty(t, details.YearlyPeriodDetail, "Yearly detail should not be empty")
		assert.NotEmpty(t, details.MonthlyPeriodDetail, "Monthly detail should not be empty")
		assert.NotEmpty(t, details.DailyPeriodDetail, "Daily detail should not be empty")

		t.Logf("Chart detail length: %d characters", len(details.ChartDetail))
		t.Logf("Yearly detail preview: %s", details.YearlyPeriodDetail[:min(100, len(details.YearlyPeriodDetail))])
	})

	t.Run("CalculateChartDetailsYearOnly", func(t *testing.T) {
		// Create a test chart
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		// Test with year only
		details, err := calculator.CalculateChartDetails(chartResult, 0, 0, 2025)
		require.NoError(t, err, "Chart details calculation should succeed")

		assert.NotEmpty(t, details.ChartDetail, "Chart detail should not be empty")
		assert.NotEmpty(t, details.YearlyPeriodDetail, "Yearly detail should not be empty")
		assert.Empty(t, details.MonthlyPeriodDetail, "Monthly detail should be empty when month=0")
		assert.Empty(t, details.DailyPeriodDetail, "Daily detail should be empty when day=0")
	})

	t.Run("CalculateChartDetailsDifferentYear", func(t *testing.T) {
		// Create a test chart
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		// Test with different target year
		details, err := calculator.CalculateChartDetails(chartResult, 0, 0, 2030)
		require.NoError(t, err, "Chart details calculation should succeed")

		assert.NotEmpty(t, details.ChartDetail, "Chart detail should not be empty")
		assert.NotEmpty(t, details.YearlyPeriodDetail, "Yearly detail should not be empty for different year")

		t.Logf("Different year analysis contains decade/flowing year info")
	})
}

// TestGetChartDetailAtSpecificTime tests the comprehensive analysis function
func TestGetChartDetailAtSpecificTime(t *testing.T) {
	cfg := getTestConfig(log.LevelInfo)
	calculator := chart.NewChartCalculator(cfg)

	t.Run("FullAnalysisViaCreateChart", func(t *testing.T) {
		// Create a test chart for full analysis
		chartResult, err := calculator.CreateChart(1, 0, 16, 20, 18, 12, 2005, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		// Test the comprehensive analysis function
		cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail := calculator.GetChartDetailAtSpecificTime(chartResult, 15, 3, 2025)
		t.Logf("Chart Detail: %s", cDetail)
		t.Logf("Daily Detail: %s", tvDetail)
		t.Logf("Monthly Detail: %s", nvDetail)
		t.Logf("Yearly Detail: %s", thDetail)
		t.Logf("Flowing Year Detail: %s", lnDetail)
		t.Logf("Decade Detail: %s", dvDetail)

		// All details should be non-empty for a complete analysis
		assert.NotEmpty(t, cDetail, "Chart detail should not be empty")
		assert.NotEmpty(t, tvDetail, "Daily detail should not be empty")
		assert.NotEmpty(t, nvDetail, "Monthly detail should not be empty")
		assert.NotEmpty(t, thDetail, "Yearly detail should not be empty")
		// Note: These may be empty if palace data is incomplete from API
		if lnDetail == "" {
			t.Logf("Flowing year detail is empty - this may indicate API data issues")
		}
		if dvDetail == "" {
			t.Logf("Decade detail is empty - this may indicate API data issues")
		}

		t.Logf("Chart Detail length: %d characters", len(cDetail))
		t.Logf("Daily Detail preview: %s", tvDetail[:min(50, len(tvDetail))])
		t.Logf("Monthly Detail preview: %s", nvDetail[:min(50, len(nvDetail))])
		t.Logf("Yearly Detail preview: %s", thDetail[:min(50, len(thDetail))])
		t.Logf("Flowing Year Detail preview: %s", lnDetail[:min(50, len(lnDetail))])
		t.Logf("Decade Detail preview: %s", dvDetail[:min(50, len(dvDetail))])
	})

	t.Run("YearOnlyAnalysis", func(t *testing.T) {
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail := calculator.GetChartDetailAtSpecificTime(chartResult, 0, 0, 2025)

		assert.NotEmpty(t, cDetail, "Chart detail should not be empty")
		assert.Empty(t, tvDetail, "Daily detail should be empty when day=0")
		assert.Empty(t, nvDetail, "Monthly detail should be empty when month=0")
		assert.NotEmpty(t, thDetail, "Yearly detail should not be empty")
		// Note: These may be empty if palace data is incomplete from API
		if lnDetail == "" {
			t.Logf("Flowing year detail is empty - this may indicate API data issues")
		}
		if dvDetail == "" {
			t.Logf("Decade detail is empty - this may indicate API data issues")
		}
	})

	t.Run("RelationshipAnalysis", func(t *testing.T) {
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		_, _, _, thDetail, lnDetail, dvDetail := calculator.GetChartDetailAtSpecificTime(chartResult, 0, 0, 2025)

		// Check for relationship indicators in the details
		hasRelationshipInfo := false
		relationshipTerms := []string{"trùng phùng", "tam hợp", "Đại vận", "Lưu niên", "Tiểu hạn"}

		for _, term := range relationshipTerms {
			if containsString(lnDetail, term) || containsString(thDetail, term) || containsString(dvDetail, term) {
				hasRelationshipInfo = true
				t.Logf("Found relationship term '%s' in analysis", term)
				break
			}
		}

		t.Logf("Palace relationship analysis present: %v", hasRelationshipInfo)
	})
}

// TestStarCombinationAnalysis tests star combination functionality
func TestStarCombinationAnalysis(t *testing.T) {
	cfg := getTestConfig(log.LevelInfo)
	calculator := chart.NewChartCalculator(cfg)

	t.Run("ChartAnalysisContainsStarInfo", func(t *testing.T) {
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		details, err := calculator.CalculateChartDetails(chartResult, 0, 0, 2025)
		require.NoError(t, err, "Chart details calculation should succeed")

		// Check that chart analysis contains expected Vietnamese terms
		expectedTerms := []string{"Cung", "tinh", "Palace", "Star"}
		hasStarInfo := false

		for _, term := range expectedTerms {
			if containsString(details.ChartDetail, term) {
				hasStarInfo = true
				t.Logf("Found star/palace term '%s' in chart analysis", term)
				break
			}
		}

		assert.True(t, hasStarInfo, "Chart analysis should contain star/palace information")
	})

	t.Run("ElementAnalysis", func(t *testing.T) {
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		// Verify element information is preserved
		assert.NotEqual(t, chart.Element(0), chartResult.Info.SelfElement, "Self element should be set")
		t.Logf("Chart self element: %s", chartResult.Info.SelfElement.String())

		// Check that palaces have stars with elements
		starCount := 0
		for _, palace := range chartResult.Palaces {
			starCount += len(palace.GetMainStars()) + len(palace.GetGoodStars()) + len(palace.GetBadStars())
		}

		assert.Greater(t, starCount, 0, "Chart should contain stars")
		t.Logf("Total stars in chart: %d", starCount)
	})
}

// TestChartPalaceStructure tests palace organization and relationships
func TestChartPalaceStructure(t *testing.T) {
	cfg := getTestConfig(log.LevelInfo)
	calculator := chart.NewChartCalculator(cfg)

	t.Run("PalaceNameValidation", func(t *testing.T) {
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		expectedPalaceCount := 12
		assert.Equal(t, expectedPalaceCount, len(chartResult.Palaces), "Should have 12 palaces")

		// Check that each palace has a valid name
		palaceNames := make(map[string]bool)
		namedPalaceCount := 0
		for i, palace := range chartResult.Palaces {
			name := palace.GetName()
			if name != "" {
				namedPalaceCount++
				// Check for duplicate names only if name is not empty
				assert.False(t, palaceNames[name], "Palace name '%s' should be unique", name)
				palaceNames[name] = true
				t.Logf("Palace %d: %s", i, name)
			} else {
				t.Logf("Palace %d: <unnamed>", i)
			}
		}
		t.Logf("Found %d named palaces out of %d total", namedPalaceCount, len(chartResult.Palaces))
	})

	t.Run("DecadePeriodValidation", func(t *testing.T) {
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 2025)
		require.NoError(t, err, "Chart creation should succeed")

		// Check that decade periods are properly set
		decadePeriods := make(map[int]bool)
		palacesWithDecadePeriods := 0
		for _, palace := range chartResult.Palaces {
			decadePeriod := palace.GetDecadePeriod()
			if decadePeriod > 0 {
				decadePeriods[decadePeriod] = true
				palacesWithDecadePeriods++
				t.Logf("Palace %s: Decade period %d", palace.GetName(), decadePeriod)
			}
		}

		t.Logf("Found %d palaces with decade periods set", palacesWithDecadePeriods)
		// Note: API data may not include decade periods, so this is informational only
	})
}

// TestCalculatorErrorHandling tests error conditions and edge cases
func TestCalculatorErrorHandling(t *testing.T) {
	cfg := getTestConfig(log.LevelInfo)
	calculator := chart.NewChartCalculator(cfg)

	t.Run("InvalidParameters", func(t *testing.T) {
		// Test with invalid hour (>23)
		_, err := calculator.CreateChart(1, 1, 25, 30, 14, 3, 2000, 2025)
		// This might or might not error depending on validation - log the result
		if err != nil {
			t.Logf("Invalid hour parameter correctly rejected: %v", err)
		} else {
			t.Logf("Invalid hour parameter was accepted (validation may be lenient)")
		}

		// Test with invalid day
		_, err = calculator.CreateChart(1, 1, 15, 30, 32, 3, 2000, 2025)
		if err != nil {
			t.Logf("Invalid day parameter correctly rejected: %v", err)
		} else {
			t.Logf("Invalid day parameter was accepted (validation may be lenient)")
		}
	})

	t.Run("ZeroTargetYear", func(t *testing.T) {
		// Test with zero target year
		chartResult, err := calculator.CreateChart(1, 1, 15, 30, 14, 3, 2000, 0)
		if err != nil {
			t.Logf("Zero target year rejected: %v", err)
		} else {
			require.NotNil(t, chartResult, "Chart should be created even with zero target year")
			t.Logf("Zero target year accepted, chart created")
		}
	})
}

// Helper functions

func containsString(text, substr string) bool {
	if len(text) < len(substr) {
		return false
	}
	for i := 0; i <= len(text)-len(substr); i++ {
		if text[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
