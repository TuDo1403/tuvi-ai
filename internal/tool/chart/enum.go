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
		return "Thủy"
	case Wood:
		return "Mộc"
	case Fire:
		return "Hỏa"
	case Earth:
		return "Thổ"
	case Metal:
		return "Kim"
	default:
		return "Không xác định"
	}
}
