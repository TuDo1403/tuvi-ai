// Package calendar converts between the Gregorian (solar) calendar and the
// Vietnamese lunar calendar (UTC+7), and derives can-chi and the hour branch.
// The astronomical core is the Meeus/Hồ-Ngọc-Đức algorithm, ported verbatim from
// the project's prior implementation. Pure: no I/O.
package calendar

import "math"

// timeZone is Vietnam (UTC+7); the VN lunar calendar is computed at this offset.
const timeZone = 7.0

func julianDayFromDate(day, month, year int) int {
	tempA := (14 - month) / 12
	tempYear := year + 4800 - tempA
	tempMonth := month + 12*tempA - 3
	julian := day + (153*tempMonth+2)/5 + 365*tempYear + tempYear/4 - tempYear/100 + tempYear/400 - 32045
	if julian < 2299161 {
		julian = day + (153*tempMonth+2)/5 + 365*tempYear + tempYear/4 - 32083
	}
	return julian
}

func julianDayToDate(jd int) (day, month, year int) {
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

func getSunLongitude(dayNumber int, tz float64) int {
	return int(sunLongitude(float64(dayNumber)-0.5-tz/24.0) / math.Pi * 6)
}

func getNewMoonDay(k int, tz float64) int {
	return int(newMoon(k) + 0.5 + tz/24.0)
}

func getLunarMonth11(year int, tz float64) int {
	off := float64(julianDayFromDate(31, 12, year)) - 2415021.0
	k := int(off / 29.530588853)
	nm := getNewMoonDay(k, tz)
	sl := getSunLongitude(nm, tz)
	if sl >= 9 {
		nm = getNewMoonDay(k-1, tz)
	}
	return nm
}

func getLeapMonthOffset(a11 int, tz float64) int {
	k := int((float64(a11)-2415021.076998695)/29.530588853 + 0.5)
	var last, arc int
	for i := 1; ; i++ {
		arc = getSunLongitude(getNewMoonDay(k+i, tz), tz)
		if arc == last || i >= 14 {
			return i - 1
		}
		last = arc
	}
}

func solarToLunar(solarDay, solarMonth, solarYear int, tz float64) (int, int, int, int) {
	dayNumber := julianDayFromDate(solarDay, solarMonth, solarYear)
	k := int((float64(dayNumber) - 2415021.076998695) / 29.530588853)
	monthStart := getNewMoonDay(k+1, tz)
	if monthStart > dayNumber {
		monthStart = getNewMoonDay(k, tz)
	}
	a11 := getLunarMonth11(solarYear, tz)
	b11 := a11
	var lunarYear int
	if a11 >= monthStart {
		lunarYear = solarYear
		a11 = getLunarMonth11(solarYear-1, tz)
	} else {
		lunarYear = solarYear + 1
		b11 = getLunarMonth11(solarYear+1, tz)
	}
	lunarDay := dayNumber - monthStart + 1
	diff := int((float64(monthStart) - float64(a11)) / 29.0)
	lunarLeap := 0
	lunarMonth := diff + 11
	if b11-a11 > 365 {
		leapDiff := getLeapMonthOffset(a11, tz)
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

func lunarToSolar(lunarDay, lunarMonth, lunarYear, lunarLeap int, tz float64) (int, int, int) {
	var a11, b11 int
	if lunarMonth < 11 {
		a11 = getLunarMonth11(lunarYear-1, tz)
		b11 = getLunarMonth11(lunarYear, tz)
	} else {
		a11 = getLunarMonth11(lunarYear, tz)
		b11 = getLunarMonth11(lunarYear+1, tz)
	}
	k := int(0.5 + (float64(a11)-2415021.076998695)/29.530588853)
	off := lunarMonth - 11
	if off < 0 {
		off += 12
	}
	if b11-a11 > 365 {
		leapOff := getLeapMonthOffset(a11, tz)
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
	monthStart := getNewMoonDay(k+off, tz)
	sd, sm, sy := julianDayToDate(monthStart + lunarDay - 1)
	return sd, sm, sy
}
