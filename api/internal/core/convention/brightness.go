// Package convention holds versioned, school-specific tables (brightness now;
// placement + transform later) and the StarRegistry, behind a Convention value.
// Brightness is a (convention, star, branch)-pure, table-backed resolver.
package convention

import "tuvi/internal/core/canon"

// RuleBrightnessNone is the provenance rule returned when a star has no
// brightness table entry under a convention.
const RuleBrightnessNone canon.RuleID = "brightness.none"

// BrightnessSpec is a star's full brightness table under one convention.
type BrightnessSpec struct {
	Kind  canon.BrightnessRuleKind
	Table [canon.BranchCount]canon.Brightness // index = Branch
	Rule  canon.RuleID                        // provenance / audit
}

// BrightnessResult is a resolved brightness with its provenance.
type BrightnessResult struct {
	Value canon.Brightness
	Rule  canon.RuleID
}

// B is a terse branch-list literal helper.
func B(bs ...canon.Branch) []canon.Branch { return bs }

// FixedBrightness builds a fully-specified branch table. It panics if any seat
// is assigned twice or left unassigned — a load-time guard against table holes.
func FixedBrightness(rule canon.RuleID, mieu, vuong, dac, binh, ham []canon.Branch) BrightnessSpec {
	var table [canon.BranchCount]canon.Brightness // zero = BrightnessInvalid
	put := func(bs []canon.Branch, v canon.Brightness) {
		for _, b := range bs {
			if b >= canon.BranchCount {
				panic("convention: branch out of range")
			}
			if table[b] != canon.BrightnessInvalid {
				panic("convention: duplicate brightness branch")
			}
			table[b] = v
		}
	}
	put(mieu, canon.BrightnessMieu)
	put(vuong, canon.BrightnessVuong)
	put(dac, canon.BrightnessDac)
	put(binh, canon.BrightnessBinh)
	put(ham, canon.BrightnessHam)
	for _, v := range table {
		if v == canon.BrightnessInvalid {
			panic("convention: missing brightness branch")
		}
	}
	return BrightnessSpec{Kind: canon.BrightnessRuleFixedBranchTable, Table: table, Rule: rule}
}

// KnownBrightness builds a materialized branch table from confirmed seats only.
// Unlisted seats resolve to BrightnessNone, not Invalid, so partial source data
// can be represented without guessing unsupported brightness values.
func KnownBrightness(rule canon.RuleID, mieu, vuong, dac, binh, ham []canon.Branch) BrightnessSpec {
	var table [canon.BranchCount]canon.Brightness
	var assigned [canon.BranchCount]bool
	for i := range table {
		table[i] = canon.BrightnessNone
	}
	put := func(bs []canon.Branch, v canon.Brightness) {
		for _, b := range bs {
			if b >= canon.BranchCount {
				panic("convention: branch out of range")
			}
			if assigned[b] {
				panic("convention: duplicate brightness branch")
			}
			assigned[b] = true
			table[b] = v
		}
	}
	put(mieu, canon.BrightnessMieu)
	put(vuong, canon.BrightnessVuong)
	put(dac, canon.BrightnessDac)
	put(binh, canon.BrightnessBinh)
	put(ham, canon.BrightnessHam)
	return BrightnessSpec{Kind: canon.BrightnessRuleFixedBranchTable, Table: table, Rule: rule}
}
