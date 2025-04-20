package star

import (
	"tuvi/internal/util"
)

type CombineMethod int

const (
	_           CombineMethod = iota
	Conjunction               // Dong Cung
	Opposition                // Doi Cung
	Trine                     // Tam Hợp
)

type CombinationType int

const (
	SpecialEffect CombinationType = iota
	MainCombination
	LocTonCircle    // Vong Loc Ton
	ThaiTueCircle   // Vong Thai Tue
	TrangSinhCircle // Vong Trang Sinh
)

type RequireOperator int

const (
	Or RequireOperator = iota
	And
)

type StarCombination struct {
	Name             string
	Stars            []Star
	RequiredStars    []Star
	RequiredOperator RequireOperator
	Methods          []CombineMethod
	CombinationType  CombinationType
}

func (ct CombinationType) String() string {
	switch ct {
	case SpecialEffect:
		return "Bộ -"
	case MainCombination:
		return "Cách -"
	case LocTonCircle:
		return "Vòng Lộc Tồn -"
	case ThaiTueCircle:
		return "Vòng Thái Tuế -"
	case TrangSinhCircle:
		return "Vòng Tràng Sinh -"
	default:
		return "Unknown Combination Type"
	}
}

func (sc *StarCombination) String() string {
	return sc.CombinationType.String() + " " + sc.Name
}

func FindCombinations(mainStars, opposingStars, supportingStars []Star) []StarCombination {
	trineStars := append(mainStars, supportingStars...)

	foundCombs := make([]StarCombination, 0)

	for _, comb := range Combinations {
		for _, method := range comb.Methods {
			var starIds []Star
			switch method {
			case Conjunction:
				starIds = mainStars
			case Opposition:
				starIds = opposingStars
			case Trine:
				starIds = trineStars
			default:
				continue
			}

			allCombinations := util.Combine(starIds, len(comb.Stars))
			if util.Match(allCombinations, comb.Stars, allNameEqual) {
				// Check if all required stars are present
				if len(comb.RequiredStars) > 0 {
					var cmpFn func(a, b []Star) bool
					switch comb.RequiredOperator {
					case Or:
						cmpFn = util.Any
					case And:
						cmpFn = util.All
					}

					if !cmpFn(mainStars, comb.RequiredStars) {
						continue // Skip this combination if required stars are not present
					}
				}

				foundCombs = append(foundCombs, comb)
				break // Exit the loop if we found a match to avoid duplicates
			}
		}
	}

	if len(foundCombs) == 0 {
		return nil
	}

	return foundCombs
}

func allNameEqual(a, b []Star) bool {
	if len(a) != len(b) {
		return false
	}

	eqCount := 0

	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			if a[i].Name == b[j].Name {
				eqCount++
			}
		}
	}

	return eqCount == len(a)
}
