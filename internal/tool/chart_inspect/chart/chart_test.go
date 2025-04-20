package chart_test

import (
	"fmt"
	"testing"
	"tuvi/internal/tool/chart_inspect/chart"
	"tuvi/internal/tool/chart_inspect/palace"
)

func TestGetCombinations(t *testing.T) {
	chartData := getExample()
	if chartData == nil {
		t.Fatal("Failed to get example chart")
	}

	for _, p := range chartData.Palaces {
		fmt.Printf("\nCombinations for %s:\n", p.Name)
		combinations := chartData.GetCombinations(p)
		if len(combinations) == 0 {
			t.Fatal("Expected combinations, got none")
		}
		for _, combination := range combinations {
			fmt.Println(combination.String())
		}
	}
}

func TestGetSupportingPalaces(t *testing.T) {
	// Example chart data
	chartData := chart.Chart{
		Palaces: []palace.Palace{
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
		palace   palace.PalaceType
		expected []palace.Palace
	}{
		{
			palace: palace.DestinyPalace,
			expected: []palace.Palace{
				{Name: "Mệnh"},
				{Name: "Tài bạch"},
				{Name: "Quan lộc"},
				{Name: "Thiên di"},
			},
		},
		{
			palace: palace.WealthPalace,
			expected: []palace.Palace{
				{Name: "Tài bạch"},
				{Name: "Quan lộc"},
				{Name: "Mệnh"},
				{Name: "Phúc đức"},
			},
		},
		{
			palace: palace.BlessingPalace,
			expected: []palace.Palace{
				{Name: "Phúc đức"},
				{Name: "Phu thê"},
				{Name: "Thiên di"},
				{Name: "Tài bạch"},
			},
		},
		{
			palace: palace.ParentsPalace,
			expected: []palace.Palace{
				{Name: "Phụ mẫu"},
				{Name: "Tử tức"},
				{Name: "Nô bộc"},
				{Name: "Tật ách"},
			},
		},
	}

	tPl := palace.DestinyPalace
	supportingPalaces := chartData.GetSupportingPalaces(chartData.WherePalace(tPl))

	if len(supportingPalaces) != 4 {
		t.Errorf("Expected 4 trine palaces, got %d", len(supportingPalaces))
	}
	for _, tc := range test {
		t.Run(fmt.Sprintf("GetSupportingPalaces(%v)", tc.palace), func(t *testing.T) {
			supportingPalaces := chartData.GetSupportingPalaces(chartData.WherePalace(tc.palace))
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

func TestGet(t *testing.T) {
	c := getExample()
	for _, palace := range c.Palaces {
		palace.GetFixedStars()
	}

	fmt.Printf("Done")
	// -Output: Done
}

func getExample() (c *chart.Chart) {
	isGregorianDate := 1    // 1: Dương lịch, 0: Âm lịch
	isMale := 1             // 1: Nam, 0: Nữ
	earthlyBranchIndex := 0 // Non-zero if `isGregorianDate` == 0
	birthDay := 25
	birthMonth := 3
	birthYear := 2000
	showLuuThaiTue := 1 // 1: Có Lưu Thái Tuế, 0: Không có
	birthHour := 15
	birthMinute := 45
	targetYear := 2025
	autoPlaceTuHoa := 1
	showFourHoa := 1
	showOtherLuuStars := 1

	return chart.NewChart(isGregorianDate, isMale, earthlyBranchIndex, birthHour, birthMinute, birthDay, birthMonth, birthYear, showLuuThaiTue, targetYear, autoPlaceTuHoa, showFourHoa, showOtherLuuStars)
}
