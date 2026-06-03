package resolve_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/resolve"
)

// giapConv returns the convention and a Giáp-year (2014) natal chart.
// Giáp → Liêm Trinh=Lộc, Phá Quân=Quyền, Vũ Khúc=Khoa, Thái Dương=Kỵ.
func giapChart(t *testing.T) (*giapChartData, error) {
	t.Helper()
	conv := convention.CohocVNReference()
	// 15/3/2014 (solar), hour=7 (Thìn), male — Giáp Ngọ year.
	s := ansao.SubjectFromSolar(15, 3, 2014, 7, 0, true)
	nc, err := ansao.Build(s, conv)
	if err != nil {
		return nil, err
	}
	resolved, err := resolve.ResolveChart(nc, conv)
	if err != nil {
		return nil, err
	}
	return &giapChartData{nc: nc, conv: conv, resolved: resolved}, nil
}

type giapChartData struct {
	nc       interface{}
	conv     convention.Convention
	resolved []resolve.ResolvedPlacement
}

func TestResolveChart_Count(t *testing.T) {
	conv := convention.CohocVNReference()
	s := ansao.SubjectFromSolar(15, 3, 2014, 7, 0, true)
	nc, err := ansao.Build(s, conv)
	require.NoError(t, err)

	resolved, err := resolve.ResolveChart(nc, conv)
	require.NoError(t, err)

	// One resolved placement per nc.Placements entry, in the same order.
	require.Len(t, resolved, len(nc.Placements))
	for i, rp := range resolved {
		require.Equal(t, nc.Placements[i].ID, rp.ID,
			"placement %d: ID mismatch", i)
		require.Equal(t, nc.Placements[i].At, rp.At,
			"placement %d: At mismatch", i)
	}
}

func TestResolveChart_BaseBrightnessMatchesConvention(t *testing.T) {
	conv := convention.CohocVNReference()
	s := ansao.SubjectFromSolar(15, 3, 2014, 7, 0, true)
	nc, err := ansao.Build(s, conv)
	require.NoError(t, err)

	resolved, err := resolve.ResolveChart(nc, conv)
	require.NoError(t, err)

	for _, rp := range resolved {
		want := conv.Brightness(rp.ID, rp.At).Value
		require.Equal(t, want, rp.Brightness,
			"star %d @ branch %d: Brightness mismatch", rp.ID, rp.At)
		require.Equal(t, want, rp.Strength.BaseBrightness,
			"star %d @ branch %d: Strength.BaseBrightness mismatch", rp.ID, rp.At)
	}
}

// TestResolveChart_MarkerModifier picks a placement that sits under a Tuần or
// Triệt marker and asserts: (a) the modifier is present, (b) the base brightness
// is NOT changed by the modifier.
func TestResolveChart_MarkerModifier(t *testing.T) {
	conv := convention.CohocVNReference()
	s := ansao.SubjectFromSolar(15, 3, 2014, 7, 0, true)
	nc, err := ansao.Build(s, conv)
	require.NoError(t, err)

	// Skip the test if this chart happens to have no markers (shouldn't happen in
	// practice — every chart has exactly one Tuần and one Triệt span).
	if len(nc.Markers) == 0 {
		t.Skip("no markers in test chart")
	}

	resolved, err := resolve.ResolveChart(nc, conv)
	require.NoError(t, err)

	// Build an index: branch → marker kinds covering it.
	markedBranches := map[canon.Branch][]canon.MarkerKind{}
	for _, m := range nc.Markers {
		for _, b := range m.Seats {
			markedBranches[b] = append(markedBranches[b], m.Kind)
		}
	}

	// Find a resolved placement on a marked branch and validate it.
	found := 0
	for _, rp := range resolved {
		kinds, ok := markedBranches[rp.At]
		if !ok {
			continue
		}
		found++

		// Base brightness is untouched by the modifier.
		wantBrightness := conv.Brightness(rp.ID, rp.At).Value
		require.Equal(t, wantBrightness, rp.Brightness,
			"star %d: brightness must not change due to marker", rp.ID)
		require.Equal(t, wantBrightness, rp.Strength.BaseBrightness,
			"star %d: Strength.BaseBrightness must not change due to marker", rp.ID)

		// At least one modifier must correspond to the marker(s) on this seat.
		modKinds := map[canon.ModifierKind]bool{}
		for _, mod := range rp.Strength.Modifiers {
			modKinds[mod.Kind] = true
		}
		for _, mk := range kinds {
			var want canon.ModifierKind
			switch mk {
			case canon.MarkerTuan:
				want = canon.ModifierTuan
			case canon.MarkerTriet:
				want = canon.ModifierTriet
			}
			require.True(t, modKinds[want],
				"star %d @ branch %d: expected modifier %v for marker %v",
				rp.ID, rp.At, want, mk)
		}
	}
	require.Greater(t, found, 0, "no placements on marked branches — test chart may need different date")
}

// TestResolveChart_HoaKy asserts that the natal Hóa Kỵ host has both the
// TransformKy bit set and a ModifierHoaKy StrengthModifier.
func TestResolveChart_HoaKy(t *testing.T) {
	conv := convention.CohocVNReference()
	// Giáp year → Thái Dương carries Hóa Kỵ.
	s := ansao.SubjectFromSolar(15, 3, 2014, 7, 0, true)
	nc, err := ansao.Build(s, conv)
	require.NoError(t, err)

	resolved, err := resolve.ResolveChart(nc, conv)
	require.NoError(t, err)

	// Find which star carries Hóa Kỵ from nc.Transforms.
	var kyHost canon.StarID
	for _, st := range nc.Transforms {
		if st.Bits.Has(canon.LayerNatal, canon.TransformKy) {
			kyHost = st.Star
		}
	}
	require.NotZero(t, kyHost, "no Hóa Kỵ host found in natal transforms")

	// Find the ResolvedPlacement for that star.
	var found *resolve.ResolvedPlacement
	for i := range resolved {
		if resolved[i].ID == kyHost {
			found = &resolved[i]
			break
		}
	}
	require.NotNil(t, found, "Hóa Kỵ host star %d not in resolved placements", kyHost)

	// TransformKy bit must be set.
	require.True(t, found.Transforms.Has(canon.LayerNatal, canon.TransformKy),
		"star %d: Transforms must have LayerNatal×TransformKy bit", kyHost)

	// ModifierHoaKy must be present.
	hasKy := false
	for _, mod := range found.Strength.Modifiers {
		if mod.Kind == canon.ModifierHoaKy {
			hasKy = true
		}
	}
	require.True(t, hasKy, "star %d: expected ModifierHoaKy in Strength.Modifiers", kyHost)
}

// TestResolveChart_TuHoaBits asserts that every natal transform is reflected in
// the matching ResolvedPlacement's Transforms field.
func TestResolveChart_TuHoaBits(t *testing.T) {
	conv := convention.CohocVNReference()
	// Giáp year: Lộc=Liêm Trinh, Quyền=Phá Quân, Khoa=Vũ Khúc, Kỵ=Thái Dương.
	s := ansao.SubjectFromSolar(15, 3, 2014, 7, 0, true)
	nc, err := ansao.Build(s, conv)
	require.NoError(t, err)

	resolved, err := resolve.ResolveChart(nc, conv)
	require.NoError(t, err)

	// Index resolved placements by StarID.
	byID := map[canon.StarID]resolve.ResolvedPlacement{}
	for _, rp := range resolved {
		byID[rp.ID] = rp
	}

	transforms := []canon.Transform{
		canon.TransformLoc, canon.TransformQuyen, canon.TransformKhoa, canon.TransformKy,
	}
	for i, st := range nc.Transforms {
		tr := transforms[i]
		rp, ok := byID[st.Star]
		require.Truef(t, ok, "natal transform star %d not in resolved placements", st.Star)
		require.Truef(t, rp.Transforms.Has(canon.LayerNatal, tr),
			"star %d: resolved Transforms missing bit for transform %d", st.Star, tr)
	}
}
