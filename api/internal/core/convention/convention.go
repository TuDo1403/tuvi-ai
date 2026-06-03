package convention

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/registry"
)

// TableSet holds the convention-specific tables. Placement and Transform are
// stubs here (filled in M1d); Brightness is populated now.
type TableSet struct {
	Brightness map[canon.StarID]BrightnessSpec
	Placement  PlacementTables
	Transform  TransformTables
}

// PlacementTables and TransformTables are placeholders for M1d (an-sao rules,
// tứ hóa-by-stem). Declared now so Convention's shape is stable.
type PlacementTables struct{}
type TransformTables struct{}

// Convention bundles a star registry with its tables under a stable ID.
type Convention struct {
	ID       canon.ConventionID
	Registry registry.StarRegistry
	Tables   TableSet
}

// Brightness resolves base brightness for (star, branch). A star with no table
// returns BrightnessNone; a table hole panics (FixedBrightness prevents holes).
func (c Convention) Brightness(star canon.StarID, b canon.Branch) BrightnessResult {
	spec, ok := c.Tables.Brightness[star]
	if !ok {
		return BrightnessResult{Value: canon.BrightnessNone, Rule: RuleBrightnessNone}
	}
	if b >= canon.BranchCount {
		panic("convention: branch out of range")
	}
	v := spec.Table[b]
	if v == canon.BrightnessInvalid {
		panic("convention: invalid brightness table")
	}
	return BrightnessResult{Value: v, Rule: spec.Rule}
}
