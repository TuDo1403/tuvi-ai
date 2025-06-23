package chart_test

import (
	"encoding/json"
	"testing"
	"tuvi/internal/tool/chart"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test data based on the actual curl response provided by the user
const SampleAPIResponse = `{
	"Info": {
		"AmDuong": "Dương Nam",
		"VTMenh": 11,
		"CanNam": 0,
		"ChiNam": 8,
		"SoCuc": 0,
		"GioCC": "Bính Thân",
		"GioCCNH": 6,
		"NgayCC": "Tân Mùi",
		"NgayCCNH": 5,
		"ThangCC": "Kỷ Mão",
		"ThangCCNH": 5,
		"Gio": "Thân",
		"Ngay": 9,
		"Thang": 2,
		"Nam": "Canh Thìn",
		"NguyetHan": "1",
		"Cuc2": 3,
		"Tuoi": 26,
		"Tuoi2": 25,
		"NamHan": "Ất Tị",
		"NguHanhHan": 6,
		"Cuc": "Mộc tam cục",
		"CucNH": 3,
		"MenhCuc": "BẠCH LẬP KIM",
		"MenhCuc2": 4,
		"ChuMenh": "Liêm trinh",
		"ChuThan": "Văn xương",
		"SaoChuCuc": "Tham lang",
		"DiemHuyenKhi": "-8.01",
		"DiemCungKhi": "-8",
		"LaiNhanCung": "Tử tức",
		"NguyenThan": "Tử tức, Phu thê"
	},
	"Cac_cung": [
		{
			"Name": "Phụ mẫu",
			"Than": 0,
			"SoCuc": 13,
			"Tuan": 1,
			"Triet": 0,
			"LuuTuan": 0,
			"LuuTriet": 0,
			"nChinhTinh": 1,
			"ChinhTinh": [
				{
					"Name": "Liêm trinh",
					"Status": "V",
					"NguHanh": 6
				}
			],
			"nSaoTot": 6,
			"Saotot": [
				{
					"Name": "Lộc tồn",
					"NguHanh": 5,
					"Type": 3,
					"Highline": 1,
					"Status": ""
				},
				{
					"Name": "Bác sĩ",
					"NguHanh": 2,
					"Type": 3,
					"Highline": 0,
					"Status": ""
				}
			],
			"nSaoXau": 2,
			"Saoxau": [
				{
					"Name": "Quan phù",
					"NguHanh": 6,
					"Type": 3,
					"Highline": 0,
					"Status": ""
				}
			],
			"TrangSinh": "Tuyệt",
			"TrangSinhNH": 5,
			"ThangHan": 3,
			"LuuDaiHan": 1,
			"LuuDaiHanTen": "ĐV. Bào",
			"LuuTieuHanTen": "TV. Tử",
			"LocNhap": null,
			"KyNhap": null,
			"QuyenNhap": null,
			"KhoaNhap": null,
			"TieuHan": "Dần",
			"CanCung": 4,
			"ChiCung": 0,
			"NguHanhCung": 2
		},
		{
			"Name": "Mệnh",
			"Than": 0,
			"SoCuc": 3,
			"Tuan": 0,
			"Triet": 0,
			"LuuTuan": 0,
			"LuuTriet": 0,
			"nChinhTinh": 0,
			"ChinhTinh": [],
			"nSaoTot": 1,
			"Saotot": [
				{
					"Name": "Thiếu âm",
					"NguHanh": 2,
					"Type": 3,
					"Highline": 0,
					"Status": "H"
				}
			],
			"nSaoXau": 4,
			"Saoxau": [
				{
					"Name": "Quan phủ",
					"NguHanh": 6,
					"Type": 3,
					"Highline": 0,
					"Status": ""
				},
				{
					"Name": "Đà la",
					"NguHanh": 4,
					"Type": 3,
					"Highline": 1,
					"Status": "Đ"
				}
			],
			"TrangSinh": "Mộ",
			"TrangSinhNH": 5,
			"ThangHan": 2,
			"LuuDaiHan": 1,
			"LuuDaiHanTen": "ĐV. Thê",
			"LuuTieuHanTen": "TV. Tài",
			"LocNhap": null,
			"KyNhap": null,
			"QuyenNhap": null,
			"KhoaNhap": null,
			"TieuHan": "Sửu",
			"CanCung": 3,
			"ChiCung": 11,
			"NguHanhCung": 3
		}
	]
}`

// TestParseAPIResponse tests parsing of the actual API response data
func TestParseAPIResponse(t *testing.T) {
	var rawData chart.RawChartData
	err := json.Unmarshal([]byte(SampleAPIResponse), &rawData)
	require.NoError(t, err, "Failed to unmarshal API response")

	// Test basic info parsing
	t.Run("ParseChartInfo", func(t *testing.T) {
		info := rawData.Info

		// Basic demographic information
		assert.Equal(t, "Dương Nam", info.YinYang, "YinYang should be parsed correctly")
		assert.Equal(t, 11, info.AscendantPos, "AscendantPos should be parsed correctly")
		assert.Equal(t, "Bính Thân", info.HourStemBranch, "HourStemBranch should be parsed correctly")
		assert.Equal(t, "Thân", info.Time, "Time should be parsed correctly")

		// Birth date information
		assert.Equal(t, 9, info.Day, "Day should be parsed correctly")
		assert.Equal(t, 2, info.Month, "Month should be parsed correctly")
		assert.Equal(t, "Canh Thìn", info.Year, "Year should be parsed correctly")

		// Age calculations
		assert.Equal(t, 26, info.LunarAge, "LunarAge should be parsed correctly")
		assert.Equal(t, 25, info.SolarAge, "SolarAge should be parsed correctly")

		// Astrological calculations
		assert.Equal(t, "Mộc tam cục", info.Fate, "Fate should be parsed correctly")
		assert.Equal(t, 3, info.FateElem, "FateElem should be parsed correctly")
		assert.Equal(t, "BẠCH LẬP KIM", info.DestinyFate, "DestinyFate should be parsed correctly")
		assert.Equal(t, chart.Element(4), info.SelfElement, "SelfElement should be parsed correctly")

		// Rulers and key stars
		assert.Equal(t, "Liêm trinh", info.DestinyRuler, "DestinyRuler should be parsed correctly")
		assert.Equal(t, "Văn xương", info.BodyRuler, "BodyRuler should be parsed correctly")
		assert.Equal(t, "Tham lang", info.FateStarRuler, "FateStarRuler should be parsed correctly")

		// Mystical calculations
		assert.Equal(t, "-8.01", info.MysticalPoint, "MysticalPoint should be parsed correctly")
		assert.Equal(t, "-8", info.PalacePoint, "PalacePoint should be parsed correctly")
		assert.Equal(t, "Tử tức", info.ReceptionPalace, "ReceptionPalace should be parsed correctly")
		assert.Equal(t, "Tử tức, Phu thê", info.OriginalBody, "OriginalBody should be parsed correctly")
	})

	// Test palaces parsing
	t.Run("ParsePalaces", func(t *testing.T) {
		palaces := rawData.Palaces
		require.Len(t, palaces, 2, "Should have 2 palaces in sample data")

		// Test first palace (Phụ mẫu)
		palace1 := palaces[0]
		assert.Equal(t, "Phụ mẫu", palace1.GetName(), "First palace name should be correct")
		assert.Equal(t, 0, palace1.GetBody(), "Body should be parsed correctly")
		assert.Equal(t, 13, palace1.GetDecadePeriod(), "DecadePeriod should be parsed correctly")
		assert.Equal(t, 1, palace1.GetPatrol(), "Patrol should be parsed correctly")
		assert.Equal(t, 0, palace1.GetWithdrawal(), "Withdrawal should be parsed correctly")

		// Test main stars in first palace
		assert.Equal(t, 1, palace1.GetNumMainStars(), "Should have 1 main star")
		require.Len(t, palace1.GetMainStars(), 1, "MainStars array should have 1 element")
		mainStar := palace1.GetMainStars()[0]
		assert.Equal(t, "Liêm trinh", mainStar.Name, "Main star name should be correct")
		assert.Equal(t, chart.Element(6), mainStar.Element, "Main star element should be correct")
		assert.Equal(t, "V", string(*mainStar.Status), "Main star status should be correct")

		// Test good stars in first palace
		assert.Equal(t, 6, palace1.GetNumGoodStars(), "Should have 6 good stars")
		require.Len(t, palace1.GetGoodStars(), 2, "GoodStars array should have 2 elements in sample")
		goodStar := palace1.GetGoodStars()[0]
		assert.Equal(t, "Lộc tồn", goodStar.Name, "Good star name should be correct")
		assert.Equal(t, chart.Element(5), goodStar.Element, "Good star element should be correct")
		assert.Equal(t, 1, *goodStar.Highlight, "Good star highlight should be correct")

		// Test bad stars in first palace
		assert.Equal(t, 2, palace1.GetNumBadStars(), "Should have 2 bad stars")
		require.Len(t, palace1.GetBadStars(), 1, "BadStars array should have 1 element in sample")
		badStar := palace1.GetBadStars()[0]
		assert.Equal(t, "Quan phù", badStar.Name, "Bad star name should be correct")
		assert.Equal(t, chart.Element(6), badStar.Element, "Bad star element should be correct")
		assert.Equal(t, 0, *badStar.Highlight, "Bad star highlight should be correct")

		// Test life cycle and other properties
		assert.Equal(t, "Tuyệt", palace1.GetLifeCycle(), "LifeCycle should be parsed correctly")
		assert.Equal(t, 5, palace1.GetLifeCycleElem(), "LifeCycleElem should be parsed correctly")
		assert.Equal(t, 3, palace1.GetMonthlyPeriod(), "MonthlyPeriod should be parsed correctly")
		assert.Equal(t, "ĐV. Bào", palace1.GetFlowingDecadeN(), "FlowingDecadeN should be parsed correctly")
		assert.Equal(t, "TV. Tử", palace1.GetFlowingYearlyN(), "FlowingYearlyN should be parsed correctly")
		assert.Equal(t, chart.EarthlyBranch("Dần"), palace1.GetYearlyPeriod(), "YearlyPeriod should be parsed correctly")

		// Test second palace (Mệnh - Destiny palace)
		palace2 := palaces[1]
		assert.Equal(t, "Mệnh", palace2.GetName(), "Second palace name should be correct")
		assert.Equal(t, 1, palace2.GetNumMainStars(), "Destiny palace should have 1 main star (VCD when empty)")
		assert.Len(t, palace2.GetMainStars(), 1, "MainStars should have VCD when no main stars present")
		assert.Equal(t, "Vô chính diệu", palace2.GetMainStars()[0].Name, "Should have VCD as main star when empty")
		assert.Equal(t, 1, palace2.GetNumGoodStars(), "Should have 1 good star")
		assert.Equal(t, 4, palace2.GetNumBadStars(), "Should have 4 bad stars")
		assert.Equal(t, "Mộ", palace2.GetLifeCycle(), "LifeCycle should be correct")
		assert.Equal(t, chart.EarthlyBranch("Sửu"), palace2.GetYearlyPeriod(), "YearlyPeriod should be correct")
	})

	// Test transformation parameters
	t.Run("ValidateTransformationStars", func(t *testing.T) {
		// Check that all transformation star fields are properly handled as null/nil
		for _, palace := range rawData.Palaces {
			assert.Nil(t, palace.GetWealthIn(), "WealthIn should be nil when null in JSON")
			assert.Nil(t, palace.GetTabooIn(), "TabooIn should be nil when null in JSON")
			assert.Nil(t, palace.GetPowerIn(), "PowerIn should be nil when null in JSON")
			assert.Nil(t, palace.GetFameIn(), "FameIn should be nil when null in JSON")
		}
	})
}

// TestAPIClientChartRequest tests the ChartRequest struct used for API calls
func TestAPIClientChartRequest(t *testing.T) {
	// Test creating a ChartRequest from the curl parameters
	req := chart.ChartRequest{
		Name:          "Tử Vi Cổ Học", // from hoten parameter
		Solar:         1,              // from isDuong=1
		Male:          1,              // from isNam=1
		EarthlyBranch: 0,              // from gio=0
		Day:           14,             // from ngay=14
		Month:         3,              // from thang=3
		Year:          2000,           // from nam=2000
		Hour:          15,             // from gioDH=15
		Minute:        45,             // from gioDM=45
		TargetYear:    2025,           // from namHan=2025
	}

	// Validate the request parameters
	assert.Equal(t, "Tử Vi Cổ Học", req.Name, "Name should match curl parameter")
	assert.Equal(t, 1, req.Solar, "Solar should be 1 for solar calendar")
	assert.Equal(t, 1, req.Male, "Male should be 1 for male gender")
	assert.Equal(t, 0, req.EarthlyBranch, "EarthlyBranch should match curl parameter")
	assert.Equal(t, 14, req.Day, "Day should match curl parameter")
	assert.Equal(t, 3, req.Month, "Month should match curl parameter")
	assert.Equal(t, 2000, req.Year, "Year should match curl parameter")
	assert.Equal(t, 15, req.Hour, "Hour should match curl parameter")
	assert.Equal(t, 45, req.Minute, "Minute should match curl parameter")
	assert.Equal(t, 2025, req.TargetYear, "TargetYear should match curl parameter")
}

// TestStarElementValidation tests that star elements are properly parsed
func TestStarElementValidation(t *testing.T) {
	var rawData chart.RawChartData
	err := json.Unmarshal([]byte(SampleAPIResponse), &rawData)
	require.NoError(t, err)

	// Special stars that can have Unknown element (value 7)
	specialStars := map[string]bool{
		"Vô chính diệu": true,
		"Tuần":          true,
		"Triệt":         true,
	}

	// Test that all star elements are valid
	for _, palace := range rawData.Palaces {
		// Check main stars
		for _, star := range palace.GetMainStars() {
			if specialStars[star.Name] {
				assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 7,
					"Special star element should be between 1-7, got %d for star %s", star.Element, star.Name)
			} else {
				assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 6,
					"Star element should be between 1-6, got %d for star %s", star.Element, star.Name)
			}
		}

		// Check good stars
		for _, star := range palace.GetGoodStars() {
			if specialStars[star.Name] {
				assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 7,
					"Special star element should be between 1-7, got %d for star %s", star.Element, star.Name)
			} else {
				assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 6,
					"Star element should be between 1-6, got %d for star %s", star.Element, star.Name)
			}
		}

		// Check bad stars
		for _, star := range palace.GetBadStars() {
			if specialStars[star.Name] {
				assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 7,
					"Special star element should be between 1-7, got %d for star %s", star.Element, star.Name)
			} else {
				assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 6,
					"Star element should be between 1-6, got %d for star %s", star.Element, star.Name)
			}
		}
	}
}

// TestPalaceCountValidation tests that star counts match actual arrays
func TestPalaceCountValidation(t *testing.T) {
	var rawData chart.RawChartData
	err := json.Unmarshal([]byte(SampleAPIResponse), &rawData)
	require.NoError(t, err)

	for i, palace := range rawData.Palaces {
		t.Run(palace.GetName(), func(t *testing.T) {
			// Note: The API sometimes returns different counts than actual arrays
			// This is a known behavior where nSaoTot might show total count but Saotot shows partial

			// Special case: If API has 0 main stars but GetMainStars() returns VCD, that's correct TuVi behavior
			if palace.NumMainStars == 0 && len(palace.GetMainStars()) == 1 && palace.GetMainStars()[0].Name == "Vô chính diệu" {
				// This is expected - empty palaces get VCD automatically
			} else {
				assert.GreaterOrEqual(t, palace.NumMainStars, len(palace.GetMainStars()),
					"NumMainStars should be >= actual MainStars length for palace %d (%s)", i, palace.GetName())
			}

			assert.GreaterOrEqual(t, palace.GetNumGoodStars(), len(palace.GetGoodStars()),
				"NumGoodStars should be >= actual GoodStars length for palace %d (%s)", i, palace.GetName())
			assert.GreaterOrEqual(t, palace.GetNumBadStars(), len(palace.GetBadStars()),
				"NumBadStars should be >= actual BadStars length for palace %d (%s)", i, palace.GetName())
		})
	}
}

// TestAPIResponseStructure tests the overall structure integrity
func TestAPIResponseStructure(t *testing.T) {
	var rawData chart.RawChartData
	err := json.Unmarshal([]byte(SampleAPIResponse), &rawData)
	require.NoError(t, err, "API response should parse without errors")

	// Test that Info section exists and has required fields
	assert.NotEmpty(t, rawData.Info.YinYang, "YinYang should not be empty")
	assert.NotEmpty(t, rawData.Info.Year, "Year should not be empty")
	assert.NotEmpty(t, rawData.Info.Fate, "Fate should not be empty")
	assert.NotEmpty(t, rawData.Info.DestinyRuler, "DestinyRuler should not be empty")

	// Test that Palaces section exists and is not empty
	assert.NotEmpty(t, rawData.Palaces, "Palaces should not be empty")

	// Test that each palace has a valid name
	for i, palace := range rawData.Palaces {
		assert.NotEmpty(t, palace.GetName(), "Palace %d should have a name", i)
		assert.NotEmpty(t, palace.GetLifeCycle(), "Palace %d should have a LifeCycle", i)
		assert.NotEmpty(t, palace.GetYearlyPeriod(), "Palace %d should have a YearlyPeriod", i)
	}
}
