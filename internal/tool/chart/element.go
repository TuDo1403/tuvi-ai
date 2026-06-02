package chart

// Element represents the five elements in Chinese philosophy
type Element int

// IsCompatibleWith checks if this star is compatible with another star's element
// Uses Wu Xing (Five Elements) compatibility theory
func (e Element) IsCompatibleWith(other Element) bool {
	// Same element is always compatible
	if e == other {
		return true
	}

	// Wu Xing compatibility: generating cycle (相生)
	switch e {
	case Wood:
		return other == Fire // Wood feeds Fire
	case Fire:
		return other == Earth // Fire creates Earth (ash)
	case Earth:
		return other == Metal // Earth contains Metal
	case Metal:
		return other == Water // Metal collects Water
	case Water:
		return other == Wood // Water nourishes Wood
	default:
		return false
	}
}
