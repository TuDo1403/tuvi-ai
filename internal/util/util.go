package util

import "slices"

func Combine(input []int, r int) [][]int {
	var result [][]int

	var helper func(start int, comb []int)
	helper = func(start int, comb []int) {
		if len(comb) == r {
			// Make a copy to avoid reference issues
			combCopy := slices.Clone(comb)
			result = append(result, combCopy)
			return
		}
		for i := start; i < len(input); i++ {
			helper(i+1, append(comb, input[i]))
		}
	}

	helper(0, []int{})
	return result
}

func Contains(a [][]int, b []int) bool {
	for _, item := range a {
		if Compare(item, b) {
			return true
		}
	}
	return false
}

func Compare(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}

	matchCount := 0
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			if a[i] == b[j] {
				matchCount++
			}
		}
	}

	return matchCount == len(a)
}
