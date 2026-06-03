package chart

import "tuvi/internal/core/canon"

// NapAmElement returns the nạp-âm Five-Element of a can-chi pair via the Hà-Đồ
// number method: stem number (Giáp/Ất=1 … Nhâm/Quý=5) + branch number
// (Tý/Sửu/Ngọ/Mùi=1, Dần/Mão/Thân/Dậu=2, Thìn/Tỵ/Tuất/Hợi=3), reduced by 5 if >5,
// then 1→Mộc, 2→Kim, 3→Thủy, 4→Hỏa, 5→Thổ.
func NapAmElement(stem canon.Stem, branch canon.Branch) canon.Element {
	stemNum := int(stem)/2 + 1
	branchNum := (int(branch)%6)/2 + 1
	sum := stemNum + branchNum
	if sum > 5 {
		sum -= 5
	}
	return [5]canon.Element{
		canon.ElementWood, canon.ElementMetal, canon.ElementWater,
		canon.ElementFire, canon.ElementEarth,
	}[sum-1]
}

// BureauFromElement maps a nạp-âm element to its Cục.
func BureauFromElement(e canon.Element) Bureau {
	switch e {
	case canon.ElementWater:
		return BureauWater2
	case canon.ElementWood:
		return BureauWood3
	case canon.ElementMetal:
		return BureauMetal4
	case canon.ElementEarth:
		return BureauEarth5
	case canon.ElementFire:
		return BureauFire6
	default:
		return BureauUnknown
	}
}

// BureauNumber is the Cục number (2..6); 0 for BureauUnknown.
func BureauNumber(b Bureau) int {
	switch b {
	case BureauWater2:
		return 2
	case BureauWood3:
		return 3
	case BureauMetal4:
		return 4
	case BureauEarth5:
		return 5
	case BureauFire6:
		return 6
	default:
		return 0
	}
}
