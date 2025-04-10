package chart_test

import (
	"fmt"
	"testing"
	"tuvi/internal/chart"
)

func TestGetCombinations(t *testing.T) {
	chartData := getExample()
	if chartData == nil {
		t.Fatal("Failed to get example chart")
	}

	combinations := chartData.GetCombinations(chart.DestinyPalace)
	fmt.Printf("Combinations for %s:\n", chart.DestinyPalace.String())
	if len(combinations) == 0 {
		t.Fatal("Expected combinations, got none")
	}
	for _, combination := range combinations {
		fmt.Println(combination)
	}

	combinations = chartData.GetCombinations(chart.SpousePalace)
	fmt.Printf("Combinations for %s:\n", chart.SpousePalace.String())
	if len(combinations) == 0 {
		t.Fatal("Expected combinations, got none")
	}
	for _, combination := range combinations {
		fmt.Println(combination)
	}

	combinations = chartData.GetCombinations(chart.BlessingPalace)
	fmt.Printf("Combinations for %s:\n", chart.BlessingPalace.String())
	if len(combinations) == 0 {
		t.Fatal("Expected combinations, got none")
	}
	for _, combination := range combinations {
		fmt.Println(combination)
	}
}

func TestGetSupportingPalaces(t *testing.T) {
	// Example chart data
	chartData := chart.Chart{
		Palaces: []chart.Palace{
			{Name: "Phụ mẫu"},
			{Name: "Phúc đức"},
			{Name: "Điền trạch"},
			{Name: "Quan lộc"},
			{Name: "Nô bộc"},
			{Name: "Thiên di"},
			{Name: "Tật ách"},
			{Name: "Tài bạch"},
			{Name: "Tử tức"},
			{Name: "Phu thê"},
			{Name: "Huynh đệ"},
			{Name: "Mệnh"},
		},
	}

	test := []struct {
		palace   chart.PalaceType
		expected []chart.Palace
	}{
		{
			palace: chart.DestinyPalace,
			expected: []chart.Palace{
				{Name: "Mệnh"},
				{Name: "Tài bạch"},
				{Name: "Quan lộc"},
				{Name: "Thiên di"},
			},
		},
		{
			palace: chart.WealthPalace,
			expected: []chart.Palace{
				{Name: "Tài bạch"},
				{Name: "Quan lộc"},
				{Name: "Mệnh"},
				{Name: "Phúc đức"},
			},
		},
		{
			palace: chart.BlessingPalace,
			expected: []chart.Palace{
				{Name: "Phúc đức"},
				{Name: "Phu thê"},
				{Name: "Thiên di"},
				{Name: "Tài bạch"},
			},
		},
		{
			palace: chart.ParentsPalace,
			expected: []chart.Palace{
				{Name: "Phụ mẫu"},
				{Name: "Tử tức"},
				{Name: "Nô bộc"},
				{Name: "Tật ách"},
			},
		},
	}

	palace := chart.DestinyPalace
	supportingPalaces := chartData.GetSupportingPalaces(palace)

	if len(supportingPalaces) != 4 {
		t.Errorf("Expected 4 trine palaces, got %d", len(supportingPalaces))
	}
	for _, tc := range test {
		t.Run(fmt.Sprintf("GetSupportingPalaces(%v)", tc.palace), func(t *testing.T) {
			supportingPalaces := chartData.GetSupportingPalaces(tc.palace)
			if len(supportingPalaces) != len(tc.expected) {
				t.Errorf("Expected %d trine palaces, got %d", len(tc.expected), len(supportingPalaces))
			}
			for i, palace := range supportingPalaces {
				if palace.Name != tc.expected[i].Name {
					t.Errorf("Expected palace %d to be %s, got %s", i, tc.expected[i].Name, palace.Name)
				}
			}
		})
	}

}

func ExampleGet() {
	getExample()
	fmt.Printf("Done")
	// -Output: Done
}

func getExample() (c *chart.Chart) {
	fullName := "TuDo"
	isGregorianDate := 1    // 1: Dương lịch, 0: Âm lịch
	isMale := 1             // 1: Nam, 0: Nữ
	earthlyBranchIndex := 0 // Non-zero if `isGregorianDate` == 0
	birthDay := 25
	birthMonth := 3
	birthYear := 2000
	themeId := 0
	showLuuThaiTue := 1 // 1: Có Lưu Thái Tuế, 0: Không có
	birthHour := 15
	birthMinute := 45
	targetYear := 2025
	autoPlaceTuHoa := 1
	showFourHoa := 1
	showOtherLuuStars := 1

	return chart.NewChart(fullName, isGregorianDate, isMale, earthlyBranchIndex, birthDay, birthMonth, birthYear, themeId, showLuuThaiTue, birthHour, birthMinute, targetYear, autoPlaceTuHoa, showFourHoa, showOtherLuuStars)
}
