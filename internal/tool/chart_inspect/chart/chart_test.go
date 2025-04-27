package chart_test

import (
	"fmt"
	"os"
	"testing"
	"time"
	"tuvi/internal/tool/chart_inspect/chart"
	"tuvi/internal/tool/chart_inspect/palace"
	"tuvi/internal/tool/lunar_solar"

	"github.com/ethereum/go-ethereum/log"
)

func getExample() (c *chart.Chart) {
	isGregorianDate := 1 // 1: Dương lịch, 0: Âm lịch
	isMale := 1          // 1: Nam, 0: Nữ
	birthDay := 14
	birthMonth := 3
	birthYear := 2000
	// showLuuThaiTue := 1 // 1: Có Lưu Thái Tuế, 0: Không có
	birthHour := 15
	birthMinute := 30
	targetYear := 2025
	// autoPlaceTuHoa := 1
	// showFourHoa := 1
	// showOtherLuuStars := 1

	return chart.NewChart(isGregorianDate, isMale, birthHour, birthMinute, birthDay, birthMonth, birthYear, targetYear)
}

func TestGetChartDetailAtSpecificTime(t *testing.T) {
	/* ───── logging ───── */
	logger := log.NewLogger(log.NewTerminalHandlerWithLevel(os.Stdout, log.LevelTrace, true))
	log.SetDefault(logger)

	c := getExample()
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	// Example date: 21/04/2025 (solar date)
	day, month, year := 0, 0, 2025
	sdd, smm, syy, _ := lunar_solar.SolarToLunar(day, month, year, 7.0)
	fmt.Printf("Lunar date: %d/%d/%d\n", sdd, smm, syy)
	cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail := c.GetChartDetailAtSpecificTime(sdd, smm, syy)
	if cDetail == "" || tvDetail == "" || nvDetail == "" || thDetail == "" || lnDetail == "" || dvDetail == "" {
		t.Fatal("Expected chart details, got nil")
	}

	fmt.Printf("Dai Van detail: \n%s\n", dvDetail)
	fmt.Printf("Luu Nien detail: \n%s\n", lnDetail)
	fmt.Printf("Tieu Han detail: \n%s\n", thDetail)

	fmt.Printf("Chart detail: \n%s\n", cDetail)
	fmt.Printf("Nguyet Van detail: \n%s\n", nvDetail)
	fmt.Printf("Thoi Van detail: \n%s\n", tvDetail)
}

func TestFindThoiVanPalaceAtMonth(t *testing.T) {
	curr := time.Now()
	c := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	curr = time.Now()
	tests := []struct {
		day   int
		month int
		pName string
	}{
		{23, 3, "Huynh đệ"},
		{24, 3, "Mệnh"},
		{25, 3, "Phụ mẫu"},
		{21, 3, "Tử tức"},
	}

	for _, test := range tests {
		_, thp := c.FindThoiVanPalaceAtMonth(test.day, test.month)
		if thp == nil {
			t.Fatalf("Expected to find Thoi Van, got nil for month %d", test.month)
		}
		fmt.Printf("Thoi Van at %d/%d: %s\n", test.day, test.month, thp.Name)
		fmt.Println("Finding Thoi Van took:", time.Since(curr))
		if thp.Name != test.pName {
			t.Fatalf("Expected Thoi Van to be %v, got %v", test.pName, thp.Name)
		}
	}
}

func TestFindNguyetVanPalaceAtMonth(t *testing.T) {
	curr := time.Now()
	c := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	curr = time.Now()
	tests := []struct {
		month int
		chi   string
	}{
		{1, "Tí"},
		{2, "Sửu"},
		{3, "Dần"},
		{4, "Mão"},
	}

	for _, test := range tests {
		_, nvp := c.FindNguyetVanPalaceAtMonth(test.month)
		if nvp == nil {
			t.Fatalf("Expected to find Nguyet Van, got nil for month %d", test.month)
		}
		fmt.Printf("Nguyet Van at month %d: %s\n", test.month, nvp.Name)
		fmt.Println("Finding Nguyet Van took:", time.Since(curr))
		if nvp.NguyetVan != test.month {
			t.Fatalf("Expected Nguyet Van to be %v, got %v", test.month, nvp.NguyetVan)
		}
	}
}

func TestFindTieuHanPalaceAtYear(t *testing.T) {
	curr := time.Now()
	c := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	curr = time.Now()
	tests := []struct {
		year int
		chi  string
	}{
		{2023, "Mão"},
		{2025, "Tị"},
		{2024, "Thìn"},
		{2026, "Ngọ"},
	}

	for _, test := range tests {
		_, thp, _ := c.FindTieuHanPalaceAtYear(test.year)
		if thp == nil {
			t.Fatalf("Expected to find Tieu Han, got nil for year %d", test.year)
		}
		fmt.Printf("Tieu Han at year %d: %s\n", test.year, thp.Name)
		fmt.Println("Finding Tieu Han took:", time.Since(curr))
		if thp.TieuHan.String() != test.chi {
			t.Fatalf("Expected Tieu Han to be %s, got %s", test.chi, thp.TieuHan.String())
		}
	}
}

func TestFindLuuNienPalaceAtAge(t *testing.T) {
	/* ───── logging ───── */
	logger := log.NewLogger(log.NewTerminalHandlerWithLevel(os.Stdout, log.LevelTrace, true))
	log.SetDefault(logger)

	curr := time.Now()
	c := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	curr = time.Now()
	tests := []struct {
		age      int
		expected string
	}{
		{26, "Tài bạch"},
		{25, "Tật ách"},
		{27, "Tử tức"},
		{24, "Tài bạch"},
		{23, "Phúc đức"},
		{33, "Điền trạch"},
		{32, "Phúc đức"},
	}

	for _, test := range tests {
		_, luuNien := c.FindLuuNienPalaceAtAge(test.age)
		if luuNien == nil {
			t.Fatalf("Expected to find Luu Nien, got nil for age %d", test.age)
		}
		fmt.Printf("Luu Nien at age %d: %s\n", test.age, luuNien.Name)
		fmt.Println("Finding Luu Nien took:", time.Since(curr))
		if luuNien.Name != test.expected {
			t.Fatalf("Expected Luu Nien to be %s, got %s", test.expected, luuNien.Name)
		}
	}
}

func TestFindDaiVanAtAge(t *testing.T) {
	curr := time.Now()
	c := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	curr = time.Now()
	age := 25
	_, daiVan := c.FindDaiVanPalaceAtAge(age)
	if daiVan == nil {
		t.Fatal("Expected to find Dai Van, got nil")
	}
	fmt.Printf("Dai Van at age %d: %s\n", age, daiVan.Name)
	fmt.Println("Finding Dai Van took:", time.Since(curr))
	if daiVan.Name != palace.BlessingPalace.String() {
		t.Fatalf("Expected Dai Van to be %s, got %s", palace.BlessingPalace.String(), daiVan.Name)
	}

	age = 33
	_, daiVan = c.FindDaiVanPalaceAtAge(age)
	if daiVan == nil {
		t.Fatal("Expected to find Dai Van, got nil")
	}
	fmt.Printf("Dai Van at age %d: %s\n", age, daiVan.Name)
	fmt.Println("Finding Dai Van took:", time.Since(curr))
	if daiVan.Name != palace.PropertyPalace.String() {
		t.Fatalf("Expected Dai Van to be %s, got %s", palace.PropertyPalace.String(), daiVan.Name)
	}

	age = 75
	_, daiVan = c.FindDaiVanPalaceAtAge(age)
	if daiVan == nil {
		t.Fatal("Expected to find Dai Van, got nil")
	}
	fmt.Printf("Dai Van at age %d: %s\n", age, daiVan.Name)
	fmt.Println("Finding Dai Van took:", time.Since(curr))
	if daiVan.Name != palace.HealthPalace.String() {
		t.Fatalf("Expected Dai Van to be %s, got %s", palace.HealthPalace.String(), daiVan.Name)
	}
}

func TestIntoDetail(t *testing.T) {
	curr := time.Now()
	c := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	curr = time.Now()
	for _, p := range c.Palaces {
		fmt.Printf("\nPalace %s:\n", p.Name)
		palaceDetail := c.IntoDetail(&p)
		if palaceDetail == "" {
			t.Fatal("Expected palace detail, got nil")
		}
		fmt.Println(palaceDetail)
	}
	fmt.Println("Fetching palace details took:", time.Since(curr))
}

func TestGetPalaceMainStarsStandingPosition(t *testing.T) {
	curr := time.Now()
	c := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))
	if c == nil {
		t.Fatal("Failed to get example chart")
	}
	curr = time.Now()
	for _, p := range c.Palaces {
		fmt.Printf("\nMain stars for %s:\n", p.Name)
		mainStars := c.GetMainStarStandingPosition(&p)
		if len(mainStars) == 0 {
			t.Fatal("Expected main stars, got none")
		}
		fmt.Println("Main stars:", mainStars)
	}
	fmt.Println("Fetching main stars took:", time.Since(curr))
}

func TestGetCombinations(t *testing.T) {
	curr := time.Now()
	chartData := getExample()
	fmt.Println("Fetching example chart data took:", time.Since(curr))

	if chartData == nil {
		t.Fatal("Failed to get example chart")
	}

	curr = time.Now()

	for _, p := range chartData.Palaces {
		fmt.Printf("\nCombinations for %s:\n", p.Name)
		combinations := chartData.GetCombinations(&p)
		if len(combinations) == 0 {
			t.Fatal("Expected combinations, got none")
		}
		for _, combination := range combinations {
			fmt.Println(combination.String())
		}
	}

	fmt.Println("Fetching combinations took:", time.Since(curr))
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
