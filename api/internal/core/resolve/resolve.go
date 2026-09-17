package resolve

import (
	"fmt"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

// ResolveChart projects an immutable natal chart through a convention,
// returning one ResolvedPlacement per nc.Placements entry in the same order.
// It is pure: nc is never mutated.
func ResolveChart(nc *chart.NatalChart, conv convention.Convention) ([]ResolvedPlacement, error) {
	out := make([]ResolvedPlacement, len(nc.Placements))
	for i, p := range nc.Placements {
		def, ok := conv.Registry.Star(p.ID)
		if !ok {
			return nil, fmt.Errorf("resolve: star %d not in convention registry", p.ID)
		}

		brightness := conv.Brightness(p.ID, p.At).Value

		// Find natal transforms for this star (zero value if absent).
		var transforms canon.TransformBits
		for _, t := range nc.Transforms {
			if t.Star == p.ID {
				transforms = t.Bits
				break
			}
		}

		out[i] = ResolvedPlacement{
			Placement:  p,
			Brightness: brightness,
			Strength: EffectiveStrength{
				BaseBrightness: brightness,
				Modifiers:      modifiersFor(p, transforms, nc),
			},
			Transforms: transforms,
			Class:      def.Kind,
			Order:      def.DefaultOrder,
		}
	}
	return out, nil
}

// modifiersFor builds the slice of StrengthModifiers for one placement.
// Returns nil (not an empty slice) when there are no modifiers, so callers
// can distinguish "no modifiers" from "modifiers present" without allocation.
func modifiersFor(p chart.Placement, transforms canon.TransformBits, nc *chart.NatalChart) []StrengthModifier {
	var mods []StrengthModifier

	// Tuần/Triệt: any MarkerSpan that covers this placement's seat.
	for _, m := range nc.Markers {
		if !m.Affects(p.At) {
			continue
		}
		var kind canon.ModifierKind
		var note string
		switch m.Kind {
		case canon.MarkerTuan:
			kind = canon.ModifierTuan
			note = "Tuần over seat"
		case canon.MarkerTriet:
			kind = canon.ModifierTriet
			note = "Triệt over seat"
		default:
			// Unknown marker kind — skip rather than emit a zero-Kind modifier.
			continue
		}
		mods = append(mods, StrengthModifier{
			Kind:   kind,
			Source: m.Source,
			Rule:   m.Rule,
			Delta:  -1,
			Note:   note,
		})
	}

	// Natal Hóa Kỵ: the birth-year stem afflicts this star.
	if transforms.Has(canon.LayerNatal, canon.TransformKy) {
		mods = append(mods, StrengthModifier{
			Kind:   canon.ModifierHoaKy,
			Source: p.Source,
			Rule:   p.Rule,
			Delta:  -1,
			Note:   "natal Hóa Kỵ",
		})
	}

	return mods // nil when nothing appended
}
