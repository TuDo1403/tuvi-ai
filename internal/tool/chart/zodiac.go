package chart

// Element represents the five elements in Chinese philosophy
type Element int

const (
	_ Element = iota + 1
	Water
	Wood
	Metal
	Earth
	Fire
	Unknown
)

var elementNames = map[Element]string{
	Water: "Water",
	Wood:  "Wood",
	Fire:  "Fire",
	Earth: "Earth",
	Metal: "Metal",
}

func (e Element) String() string {
	if name, ok := elementNames[e]; ok {
		return name
	}
	return "Unknown"
}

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

	index := ((hour%24)*60 + minute + 60) % 1440 / 120
	earthlyBranch := earthlyBranches[index]
	n := len(earthlyBranches)
	index = ((index-8)%n + n) % n
	return index, earthlyBranch
}

// GetEarthlyBranch returns the EarthlyBranch at the given index
func GetEarthlyBranch(index int) EarthlyBranch {
	if index < 0 {
		return ""
	}
	return earthlyBranches[(index+8)%len(earthlyBranches)]
}

func (c EarthlyBranch) String() string {
	return string(c)
}
