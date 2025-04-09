package chart_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"
	"tuvi/internal/chart"
)

func TestGetCombinations(t *testing.T) {
	chartData := getExample()
	if chartData == nil {
		t.Fatal("Failed to get example chart")
	}

	combinations := chartData.GetCombinations(chart.HealthPalace)
	fmt.Printf("Combinations for %s:\n", chart.HealthPalace.String())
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
	client := &http.Client{}

	endpoint := "https://tuvi.cohoc.net/Core.html"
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
	chartLayoutId := 0
	targetYear := 2025
	autoPlaceTuHoa := 1
	showFourHoa := 1
	showOtherLuuStars := 1

	url := fmt.Sprintf(
		"%s?&hoten=%s&isDuong=%d&isNam=%d&gio=%d&ngay=%d&thang=%d&nam=%d&mau=%d&luuthaitue=%d&gioDH=%d&gioDM=%d&kieuls=%d&namHan=%d&anTuHoa=%d&check4Hoa=%d&checkLuuKhac=%d",
		endpoint, fullName, isGregorianDate, isMale, earthlyBranchIndex, birthDay, birthMonth, birthYear, themeId, showLuuThaiTue, birthHour, birthMinute, chartLayoutId, targetYear, autoPlaceTuHoa, showFourHoa, showOtherLuuStars,
	)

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
	var parsedResp chart.Chart
	err = json.Unmarshal(body, &parsedResp)
	if err != nil {
		log.Fatal("Error parsing JSON", "error", err)
	}

	return &parsedResp
}
