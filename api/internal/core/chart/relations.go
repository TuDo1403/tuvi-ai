// Package chart holds the immutable natal chart model and the relationship
// algebra over the fixed Earthly-Branch ring. Relationships are pure modular
// arithmetic on canonical branch positions — never stored, never able to drift.
// They use canonical ring order, NOT the visual board layout.
package chart

import "tuvi/internal/core/canon"

// Opposition returns the directly-opposing seat (xung chiếu), 6 seats away.
func Opposition(b canon.Branch) canon.Branch { return b.Add(6) }

// Triad returns the three seats of a trine (tam hợp): b and b±4.
func Triad(b canon.Branch) [3]canon.Branch {
	return [3]canon.Branch{b, b.Add(4), b.Add(-4)}
}

// ViewingSet returns the four seats a palace is judged with
// (tam phương tứ chính): the trine {b, b±4} plus the opposition {b+6}.
func ViewingSet(b canon.Branch) [4]canon.Branch {
	return [4]canon.Branch{b, b.Add(4), b.Add(-4), b.Add(6)}
}

// Harmony returns the secondary-harmony partner (nhị hợp): (1 - b) mod 12.
func Harmony(b canon.Branch) canon.Branch {
	return canon.Branch((1 - int(b) + canon.BranchCount) % canon.BranchCount)
}

// Flanking returns the two adjacent seats (giáp): b-1 and b+1.
func Flanking(b canon.Branch) (left, right canon.Branch) {
	return b.Add(-1), b.Add(1)
}
