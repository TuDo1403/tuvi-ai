package lunar_solar_test

import (
	"fmt"
	"testing"
	"tuvi/internal/tool/lunar_solar"
)

// Add more functions here: JulianDayToDate, SolarToLunar, LunarToSolar etc.
// Due to length, functions are omitted. You can extend this template with the full implementation.

func TestSolarDataToZodiac(t *testing.T) {
	// Example date: 14/3/2000
	dd, mm, yy := 14, 3, 2000
	ldd, lmm, lyy, _ := lunar_solar.SolarToLunar(dd, mm, yy, 7.0)
	lunarStr := lunar_solar.SolarToLunarString(dd, mm, yy, 7.0)

	zodiacDD := lunar_solar.ZodiacDay(dd, mm, yy)
	zodiacMM := lunar_solar.ZodiacMonth(lmm, lyy)
	zodiacYY := lunar_solar.ZodiacYear(yy)

	fmt.Printf("Lunar date: %d/%d/%d\n", ldd, lmm, lyy)
	fmt.Printf("Lunar date string: %s\n", lunarStr)
	fmt.Printf("Zodiac Day: %s\n", zodiacDD)
	fmt.Printf("Zodiac Month: %s\n", zodiacMM)
	fmt.Printf("Zodiac Year: %s\n", zodiacYY)

	// Reverse to solar date
	lyy, err := lunar_solar.ParseZodiacYear(zodiacYY, 1950, 2025)
	if err != nil {
		t.Errorf("Error parsing Zodiac Year: %v", err)
	}

	fmt.Printf("Parsed Zodiac Year: %d\n", lyy)
}

// Test Function
func TestLunarToSolarConversion(t *testing.T) {
	// Example date: 14/3/2000

	dd, mm, yy := 14, 3, 2000
	ldd, lmm, lyy, leap := lunar_solar.SolarToLunar(dd, mm, yy, 7.0)
	fmt.Printf("Lunar date: %d/%d/%d\n", ldd, lmm, lyy)

	rdd, rmm, ryy := lunar_solar.LunarToSolar(ldd, lmm, lyy, leap, 7.0)

	// Assert reversed to solar date is the same
	if dd != rdd || mm != rmm || yy != ryy {
		t.Errorf("Expected solar date %d/%d/%d, got %d/%d/%d", dd, mm, yy, rdd, rmm, ryy)
	}

	lunarAge := lunar_solar.GetLunarAge(dd, mm, yy, 19, 4, 2025, 7.0)
	fmt.Printf("Lunar age: %d\n", lunarAge)

	dd, mm, yy = 19, 11, 2000
	ldd, lmm, lyy, leap = lunar_solar.SolarToLunar(dd, mm, yy, 7.0)
	fmt.Printf("Lunar date: %d/%d/%d\n", ldd, lmm, lyy)

	rdd, rmm, ryy = lunar_solar.LunarToSolar(ldd, lmm, lyy, leap, 7.0)
	// Assert reversed to solar date is the same
	if dd != rdd || mm != rmm || yy != ryy {
		t.Errorf("Expected solar date %d/%d/%d, got %d/%d/%d", dd, mm, yy, rdd, rmm, ryy)
	}

	lunarAge = lunar_solar.GetLunarAge(dd, mm, yy, 19, 4, 2025, 7.0)
	fmt.Printf("Lunar age: %d\n", lunarAge)
}
