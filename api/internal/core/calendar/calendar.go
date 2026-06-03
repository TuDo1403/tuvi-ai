package calendar

// LunarDate is a Vietnamese lunar date. Leap marks a leap (nhuận) month.
type LunarDate struct {
	Day   int
	Month int
	Year  int
	Leap  bool
}

// SolarToLunar converts a Gregorian date to the Vietnamese lunar date (UTC+7).
func SolarToLunar(day, month, year int) LunarDate {
	d, m, y, leap := solarToLunar(day, month, year, timeZone)
	return LunarDate{Day: d, Month: m, Year: y, Leap: leap == 1}
}

// ToSolar converts the lunar date back to its Gregorian (day, month, year).
func (l LunarDate) ToSolar() (day, month, year int) {
	leap := 0
	if l.Leap {
		leap = 1
	}
	return lunarToSolar(l.Day, l.Month, l.Year, leap, timeZone)
}
