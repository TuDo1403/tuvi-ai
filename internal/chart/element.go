package chart

type Element int

const (
	_ Element = iota + 1
	WATER
	WOOD
	METAL
	EARTH
	FIRE
)

var elementName = map[Element]string{
	WATER: "Thủy",
	WOOD:  "Mộc",
	FIRE:  "Hỏa",
	EARTH: "Thổ",
	METAL: "Kim",
}

func (e Element) String() string {
	if name, ok := elementName[e]; ok {
		return name
	}
	return "Unknown"
}
