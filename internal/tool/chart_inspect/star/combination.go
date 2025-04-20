package star

import (
	"sync"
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
	Name            string
	Stars           []Star
	EvalStars       []Star
	Methods         []CombineMethod
	CombinationType CombinationType
	EvaluateFn      EvaluateFn
}

type EvaluateFn func(got, want []Star, opt any) bool

func (ct CombinationType) String() string {
	switch ct {
	case SpecialEffect:
		return "[Bộ]"
	case MainCombination:
		return "[Cách]"
	case LocTonCircle:
		return "[Vòng Lộc Tồn]"
	case ThaiTueCircle:
		return "[Vòng Thái Tuế]"
	case TrangSinhCircle:
		return "[Vòng Tràng Sinh]"
	default:
		return "Unknown Combination Type"
	}
}

func (sc *StarCombination) String() string {
	return sc.CombinationType.String() + " " + sc.Name
}
func FindCombinations(opt any, mainStars, opposingStars, supportingStars []Star) []StarCombination {
	trineStars := append(mainStars, supportingStars...)

	foundCh := make(chan StarCombination, len(Combinations))
	var wg sync.WaitGroup

	for _, comb := range Combinations {
		wg.Add(1)
		go func(comb StarCombination) {
			defer wg.Done()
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
				if util.Match(allCombinations, comb.Stars, opt, contains) {
					// Check if all required stars are present
					if len(comb.EvalStars) > 0 {
						if comb.EvaluateFn != nil && !comb.EvaluateFn(mainStars, comb.EvalStars, opt) {
							continue // Skip this method if required stars are not present
						} else if comb.EvaluateFn == nil && !contains(mainStars, comb.EvalStars, opt) {
							continue // Skip if default has not been met
						}
					}
					foundCh <- comb
					break // Found a match; exit method loop to avoid duplicates
				}
			}
		}(comb)
	}

	wg.Wait()
	close(foundCh)

	var foundCombs []StarCombination
	for comb := range foundCh {
		foundCombs = append(foundCombs, comb)
	}

	if len(foundCombs) == 0 {
		return nil
	}
	return foundCombs
}
