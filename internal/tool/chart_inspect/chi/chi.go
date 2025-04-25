package chi

type Chi string

const (
	Ti   Chi = "Tí"
	Suu  Chi = "Sửu"
	Dan  Chi = "Dần"
	Mao  Chi = "Mão"
	Thin Chi = "Thìn"
	Ty   Chi = "Tị"
	Ngo  Chi = "Ngọ"
	Mui  Chi = "Mùi"
	Than Chi = "Thân"
	Dau  Chi = "Dậu"
	Tuat Chi = "Tuất"
	Hoi  Chi = "Hợi"
)

var (
	chis = []Chi{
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
)

func GetChiFromHourAndMinute(hour, minute int) (int, Chi) {
	if hour < 0 || hour > 23 {
		return -1, ""
	}
	if minute < 0 || minute > 59 {
		return -1, ""
	}

	index := ((hour%24)*60 + minute + 60) % 1440 / 120
	chi := chis[index]
	n := len(chis)
	index = ((index-8)%n + n) % n
	return index, chi
}

func GetChi(index int) Chi {
	if index < 0 {
		return ""
	}

	return chis[(index+8)%len(chis)]
}

func (c Chi) String() string {
	return string(c)
}
