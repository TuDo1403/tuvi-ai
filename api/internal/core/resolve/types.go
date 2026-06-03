// Package resolve is a pure projection layer: it reads an immutable
// *chart.NatalChart together with a convention.Convention and returns
// fully-resolved presentation rows. It MUST NOT mutate the chart.
package resolve

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

// StrengthScore is a signed integer score used for modifier deltas.
// Negative values denote afflictions; positive values denote boosts.
// Exact magnitudes are provisional — Kind/Source/Rule/Note carry the
// semantic meaning; a later tuning pass may adjust numeric weights.
type StrengthScore int8

// StrengthModifier records ONE interpretation-layer effect on a
// placement's effective strength. It is kept separate from the base
// brightness so that base brightness remains immutable (architectural law:
// Tuần/Triệt/Hóa Kỵ never fold into the brightness value).
type StrengthModifier struct {
	Kind   canon.ModifierKind
	Source chart.SourceRef
	Rule   canon.RuleID
	Delta  StrengthScore
	Note   string
}

// EffectiveStrength bundles base brightness with zero or more modifiers.
// BaseBrightness is the convention-table value; Modifiers list every
// interpretation-layer effect (Tuần, Triệt, Hóa Kỵ) in encounter order.
type EffectiveStrength struct {
	BaseBrightness canon.Brightness
	Modifiers      []StrengthModifier
}

// ResolvedPlacement is a placement with its convention-resolved
// presentation facts. It embeds the immutable Placement so callers can
// read the original ID/At/Source/Flags/Rule directly. Base brightness is
// stored redundantly on Brightness for quick access and is NEVER changed
// by Modifiers.
type ResolvedPlacement struct {
	chart.Placement
	// Brightness is the convention-table base brightness (same value as
	// Strength.BaseBrightness; provided here for convenient access). Neither
	// this nor Strength.BaseBrightness is modified after construction.
	Brightness canon.Brightness
	// Strength bundles the base brightness with any interpretation-layer
	// modifiers (Tuần, Triệt, Hóa Kỵ).
	Strength EffectiveStrength
	// Transforms carries the packed (layer, transform) bits for this star.
	// For a natal chart these are the Tứ Hóa conferred by the birth-year stem.
	Transforms canon.TransformBits
	// Class is the star kind (major/assist/benefic/malefic/misc) from the
	// convention registry.
	Class canon.StarKind
	// Order is the display-sort seed from the convention registry.
	Order uint16
}
