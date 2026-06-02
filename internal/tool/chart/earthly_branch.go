package chart

// Represents the 12 earthly branches
type EarthlyBranch string

const (
	Ti   EarthlyBranch = "Tí"
	Suu  EarthlyBranch = "Sửu"
	Dan  EarthlyBranch = "Dần"
	Mao  EarthlyBranch = "Mão"
	Thin EarthlyBranch = "Thìn"
	Ty   EarthlyBranch = "Tị"
	Ngo  EarthlyBranch = "Ngọ"
	Mui  EarthlyBranch = "Mùi"
	Than EarthlyBranch = "Thân"
	Dau  EarthlyBranch = "Dậu"
	Tuat EarthlyBranch = "Tuất"
	Hoi  EarthlyBranch = "Hợi"
)

var earthlyBranches = []EarthlyBranch{
	Ti,   // 0
	Suu,  // 1
	Dan,  // 2
	Mao,  // 3
	Thin, // 4
	Ty,   // 5
	Ngo,  // 6
	Mui,  // 7
	Than, // 8
	Dau,  // 9
	Tuat, // 10
	Hoi,  // 11
}

// GetEarthlyBranchFromHourAndMinute calculates the EarthlyBranch index based on hour and minute
func GetEarthlyBranchFromHourAndMinute(hour, minute int) (int, EarthlyBranch) {
	if hour < 0 || hour > 23 {
		return -1, ""
	}
	if minute < 0 || minute > 59 {
		return -1, ""
	}

	// Convert hour to minutes and add current minute
	totalMinutes := (hour%24)*60 + minute

	// Add 60 minute offset to align with traditional Chinese hours
	// Calculate 2-hour period index (1440 = minutes in day, 120 = minutes in 2 hours)
	// Add 1 hour (60 min) offset and get 2-hour period (120 min)
	index := (totalMinutes + 60) % 1440 / 120

	// Get the earthly branch for the current 2-hour period
	earthlyBranch := earthlyBranches[index]

	// Adjust index by subtracting 8 (Dần branch offset)
	// Use modulo arithmetic to handle wrap-around and negative numbers
	n := len(earthlyBranches)
	index = ((index - 8) + n) % n

	return index, earthlyBranch
}

// GetEarthlyBranch returns the EarthlyBranch at the given index
func GetEarthlyBranch(index int) EarthlyBranch {
	if index < 0 {
		return ""
	}
	return earthlyBranches[(index+8)%len(earthlyBranches)]
}

func (eb EarthlyBranch) String() string {
	return string(eb)
}
