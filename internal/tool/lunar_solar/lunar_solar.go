// Package lunar provides functions to convert between solar (Gregorian) and lunar dates
// based on the algorithms from "Astronomical Algorithms" by Jean Meeus (1998).
package lunar_solar

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var HEAVENLY_STEMS = []string{"Giáp", "Ất", "Bính", "Đinh", "Mậu", "Kỷ", "Canh", "Tân", "Nhâm", "Quý"}
var EARTHLY_BRANCHES = []string{"Tí", "Sửu", "Dần", "Mão", "Thìn", "Tị", "Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi"}
var MONTHLY_BRANCHES = []string{"", "Dần", "Mão", "Thìn", "Tị", "Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi", "Tí", "Sửu"}

// JulianDayFromDate computes the integral Julian day number for a given Gregorian date.
func JulianDayFromDate(day, month, year int) int {
	tempA := (14 - month) / 12
	tempYear := year + 4800 - tempA
	tempMonth := month + 12*tempA - 3
	julian := day + (153*tempMonth+2)/5 + 365*tempYear + tempYear/4 - tempYear/100 + tempYear/400 - 32045
	if julian < 2299161 {
		julian = day + (153*tempMonth+2)/5 + 365*tempYear + tempYear/4 - 32083
	}
	return julian
}

// JulianDayToDate converts a Julian day number to a Gregorian date (day, month, year).
func JulianDayToDate(jd int) (day, month, year int) {
	var a, b, c int
	if jd > 2299160 {
		a = jd + 32044
		b = (4*a + 3) / 146097
		c = a - (b*146097)/4
	} else {
		b = 0
		c = jd + 32082
	}
	d0 := (4*c + 3) / 1461
	e := c - (1461*d0)/4
	m0 := (5*e + 2) / 153
	day = e - (153*m0+2)/5 + 1
	month = m0 + 3 - 12*(m0/10)
	year = b*100 + d0 - 4800 + (m0 / 10)
	return
}

// newMoon computes the Julian day (floating) of the k-th new moon since 1900 Jan 0.5.
func newMoon(k int) float64 {
	t := float64(k) / 1236.85
	t2 := t * t
	t3 := t2 * t
	d2r := math.Pi / 180.0
	jd := 2415020.75933 + 29.53058868*float64(k) + 0.0001178*t2 - 0.000000155*t3
	jd += 0.00033 * math.Sin((166.56+132.87*t-0.009173*t2)*d2r)
	m := 359.2242 + 29.10535608*float64(k) - 0.0000333*t2 - 0.00000347*t3
	mprime := 306.0253 + 385.81691806*float64(k) + 0.0107306*t2 + 0.00001236*t3
	mp := 21.2964 + 390.67050646*float64(k) - 0.0016528*t2 - 0.00000239*t3
	corr := (0.1734-0.000393*t)*math.Sin(m*d2r) + 0.0021*math.Sin(2*m*d2r)
	corr += -0.4068*math.Sin(mprime*d2r) + 0.0161*math.Sin(2*mprime*d2r)
	corr += -0.0004 * math.Sin(3*mprime*d2r)
	corr += 0.0104*math.Sin(2*mp*d2r) - 0.0051*math.Sin((m+mp)*d2r)
	corr += -0.0074*math.Sin((m-mp)*d2r) + 0.0004*math.Sin((2*mp+m)*d2r)
	corr += -0.0004*math.Sin((2*mp-m)*d2r) - 0.0006*math.Sin((2*mp+mprime)*d2r)
	corr += 0.0010*math.Sin((2*mp-mprime)*d2r) + 0.0005*math.Sin((2*mprime+m)*d2r)
	var delta float64
	if t < -11 {
		delta = 0.001 + 0.000839*t + 0.0002261*t2 - 0.00000845*t3 - 0.000000081*t*t3
	} else {
		delta = -0.000278 + 0.000265*t + 0.000262*t2
	}
	return jd + corr - delta
}

// sunLongitude returns the sun's true longitude (in radians) for a given Julian day.
func sunLongitude(jdn float64) float64 {
	t := (jdn - 2451545.0) / 36525.0
	t2 := t * t
	d2r := math.Pi / 180.0
	M := 357.52910 + 35999.05030*t - 0.0001559*t2 - 0.00000048*t*t2
	L0 := 280.46645 + 36000.76983*t + 0.0003032*t2
	DL := (1.914600 - 0.004817*t - 0.000014*t2) * math.Sin(M*d2r)
	DL += (0.019993 - 0.000101*t) * math.Sin(2*M*d2r)
	DL += 0.000290 * math.Sin(3*M*d2r)
	L := L0 + DL
	return L*d2r - 2*math.Pi*math.Floor(L*d2r/(2*math.Pi))
}

// getSunLongitude returns the sun segment (0-11) at local midnight.
func getSunLongitude(dayNumber int, timeZone float64) int {
	return int(sunLongitude(float64(dayNumber)-0.5-timeZone/24.0) / math.Pi * 6)
}

// getNewMoonDay returns the Julian day number of the k-th new moon in a timezone.
func getNewMoonDay(k int, timeZone float64) int {
	return int(newMoon(k) + 0.5 + timeZone/24.0)
}

// getLunarMonth11 finds the Julian day of the 11th lunar month of the given year.
func getLunarMonth11(year int, timeZone float64) int {
	off := float64(JulianDayFromDate(31, 12, year)) - 2415021.0
	k := int(off / 29.530588853)
	nm := getNewMoonDay(k, timeZone)
	sl := getSunLongitude(nm, timeZone)
	if sl >= 9 {
		nm = getNewMoonDay(k-1, timeZone)
	}
	return nm
}

// getLeapMonthOffset finds the leap month offset after a11.
func getLeapMonthOffset(a11 int, timeZone float64) int {
	k := int((float64(a11)-2415021.076998695)/29.530588853 + 0.5)
	var last, arc int
	for i := 1; ; i++ {
		arc = getSunLongitude(getNewMoonDay(k+i, timeZone), timeZone)
		if arc == last || i >= 14 {
			return i - 1
		}
		last = arc
	}
}

// SolarToLunar converts a solar date to its corresponding lunar date.
func SolarToLunar(solarDay, solarMonth, solarYear int, timeZone float64) (int, int, int, int) {
	dayNumber := JulianDayFromDate(solarDay, solarMonth, solarYear)
	k := int((float64(dayNumber) - 2415021.076998695) / 29.530588853)
	monthStart := getNewMoonDay(k+1, timeZone)
	if monthStart > dayNumber {
		monthStart = getNewMoonDay(k, timeZone)
	}
	a11 := getLunarMonth11(solarYear, timeZone)
	b11 := a11
	var lunarYear int
	if a11 >= monthStart {
		lunarYear = solarYear
		a11 = getLunarMonth11(solarYear-1, timeZone)
	} else {
		lunarYear = solarYear + 1
		b11 = getLunarMonth11(solarYear+1, timeZone)
	}
	lunarDay := dayNumber - monthStart + 1
	diff := int((float64(monthStart) - float64(a11)) / 29.0)
	lunarLeap := 0
	lunarMonth := diff + 11
	if b11-a11 > 365 {
		leapDiff := getLeapMonthOffset(a11, timeZone)
		if diff >= leapDiff {
			lunarMonth = diff + 10
		}
		if diff == leapDiff {
			lunarLeap = 1
		}
	}
	if lunarMonth > 12 {
		lunarMonth -= 12
	}
	if lunarMonth >= 11 && diff < 4 {
		lunarYear--
	}
	return lunarDay, lunarMonth, lunarYear, lunarLeap
}

// LunarToSolar converts a lunar date to its corresponding solar date.
func LunarToSolar(lunarDay, lunarMonth, lunarYear, lunarLeap int, timeZone float64) (int, int, int) {
	var a11, b11 int
	if lunarMonth < 11 {
		a11 = getLunarMonth11(lunarYear-1, timeZone)
		b11 = getLunarMonth11(lunarYear, timeZone)
	} else {
		a11 = getLunarMonth11(lunarYear, timeZone)
		b11 = getLunarMonth11(lunarYear+1, timeZone)
	}
	k := int(0.5 + (float64(a11)-2415021.076998695)/29.530588853)
	off := lunarMonth - 11
	if off < 0 {
		off += 12
	}
	if b11-a11 > 365 {
		leapOff := getLeapMonthOffset(a11, timeZone)
		leapMonth := leapOff - 2
		if leapMonth < 0 {
			leapMonth += 12
		}
		if lunarLeap != 0 && lunarMonth != leapMonth {
			return 0, 0, 0
		} else if lunarLeap != 0 || off >= leapOff {
			off++
		}
	}
	monthStart := getNewMoonDay(k+off, timeZone)
	sd, sm, sy := JulianDayToDate(monthStart + lunarDay - 1)
	return sd, sm, sy
}

// DayInWeek returns the Vietnamese day name for a given Gregorian date.
func DayInWeek(day, month, year int) string {
	days := []string{"Thứ 2", "Thứ 3", "Thứ 4", "Thứ 5", "Thứ 6", "Thứ 7", "Chủ nhật"}
	jd := JulianDayFromDate(day, month, year)
	return days[jd%7]
}

// ZodiacYear returns the HEAVENLY_STEMS-EARTHLY_BRANCHES name for a given year.
func ZodiacYear(year int) string {
	can := HEAVENLY_STEMS[(year+6)%10]
	chi := EARTHLY_BRANCHES[(year+8)%12]
	return fmt.Sprintf("%s %s", can, chi)
}

// ZodiacMonth returns the HEAVENLY_STEMS-EARTHLY_BRANCHES name for a lunar month.
func ZodiacMonth(month, year int) string {
	can := HEAVENLY_STEMS[(year*12+month+3)%10]
	chi := MONTHLY_BRANCHES[month]
	return fmt.Sprintf("%s %s", can, chi)
}

// ZodiacDay returns the CAN-CHI name for a given date.
func ZodiacDay(day, month, year int) string {
	jd := JulianDayFromDate(day, month, year)
	can := HEAVENLY_STEMS[(jd+9)%10]
	chi := EARTHLY_BRANCHES[(jd+1)%12]
	return fmt.Sprintf("%s %s", can, chi)
}

// SolarToLunarString returns a formatted string for a solar date and its lunar equivalent.
func SolarToLunarString(day, month, year int, timeZone float64) string {
	lDay, lMonth, lYear, leap := SolarToLunar(day, month, year, timeZone)
	weekday := DayInWeek(day, month, year)
	yearZ := ZodiacYear(year)
	monthZ := ZodiacMonth(lMonth, lYear)
	dayZ := ZodiacDay(day, month, year)
	leapStr := ""
	if leap == 1 {
		leapStr = " (Nhuận)"
	}
	return fmt.Sprintf("%s - %d/%d/%d AL%s; ngày: %s - tháng: %s - năm: %s",
		weekday, lDay, lMonth, lYear, leapStr, dayZ, monthZ, yearZ)
}

// GetLunarAge calculates the lunar age from a birth date to a reference date.
func GetLunarAge(birthDay, birthMonth, birthYear, refDay, refMonth, refYear int, timeZone float64) int {
	_, _, bYear, _ := SolarToLunar(birthDay, birthMonth, birthYear, timeZone)
	_, _, cYear, _ := SolarToLunar(refDay, refMonth, refYear, timeZone)
	age := cYear - bYear
	// if cMonth < bMonth || (cMonth == bMonth && cDay < bDay) {
	// 	age--
	// }
	return age
}

// ParseZodiacYear parses a CAN-CHI zodiac year string and returns the cycle index (lower, upper).
func ParseZodiacYear(z string, lower, upper int) (int, error) {
	parts := strings.Fields(z)
	if len(parts) != 2 {
		return 0, errors.New("invalid zodiac year format")
	}
	canStr, chiStr := parts[0], parts[1]
	canIdx, chiIdx := -1, -1
	for i, v := range HEAVENLY_STEMS {
		if strings.EqualFold(v, canStr) {
			canIdx = i
			break
		}
	}
	for i, v := range EARTHLY_BRANCHES {
		if strings.EqualFold(v, chiStr) {
			chiIdx = i
			break
		}
	}
	if canIdx < 0 || chiIdx < 0 {
		return 0, errors.New("unknown zodiac year characters")
	}
	// prefer brute-force search in 60-year cycle
	// constraints: (y+6)%10 == canIdx, (y+8)%12 == chiIdx
	for y := lower; y < upper; y++ {
		if (y+6)%10 == canIdx && (y+8)%12 == chiIdx {
			return y, nil
		}
	}
	return 0, errors.New("no matching year in 60-year cycle")
}
