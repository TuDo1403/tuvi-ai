package chart

const (
	_ Element = iota + 1
	Water
	Wood
	Metal
	Earth
	Fire
	Unknown
)

func (e Element) String() string {
	switch e {
	case Water:
		return "Water"
	case Wood:
		return "Wood"
	case Fire:
		return "Fire"
	case Earth:
		return "Earth"
	case Metal:
		return "Metal"
	default:
		return "Unknown"
	}
}
