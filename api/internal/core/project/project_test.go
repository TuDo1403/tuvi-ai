package project

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/resolve"
)

func TestActiveMajorCycleSelectsSeatByAge(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(15, 8, 1990, 12, 0, true), conv)
	require.NoError(t, err)

	for _, seat := range nc.Seats {
		for _, age := range []int{int(seat.MajorStartAge), int(seat.MajorStartAge) + 9} {
			got, err := ActiveMajorCycle(nc, age)
			require.NoErrorf(t, err, "age %d", age)
			require.Equalf(t, seat.Branch, got.Palace, "age %d", age)
			require.Equal(t, canon.LayerMajorCycle, got.Layer)
			require.Equal(t, seat.Stem, got.Stem)
		}
	}
}

func TestActiveAnnualCycleUsesLegacyMajorRelativeWalk(t *testing.T) {
	for _, tc := range []struct {
		name    string
		birth   int
		startAt func(int) int
		want    canon.Branch
	}{
		{
			name:    "forward major cycle",
			birth:   1990,
			startAt: func(i int) int { return 5 + 10*i },
			want:    canon.BranchThan,
		},
		{
			name:    "reverse major cycle",
			birth:   1940,
			startAt: func(i int) int { return 115 - 10*i },
			want:    canon.BranchTuat,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nc := &chart.NatalChart{
				Subject: chart.Subject{Year: tc.birth},
			}
			for i := 0; i < canon.BranchCount; i++ {
				b := canon.Branch(i)
				nc.Seats[b] = chart.Seat{
					Branch:        b,
					Stem:          canon.Stem(i % canon.StemCount),
					MajorStartAge: uint8(tc.startAt(i)),
				}
			}

			got, err := ActiveAnnualCycle(nc, 2026)
			require.NoError(t, err)

			require.Equal(t, canon.LayerAnnual, got.Layer)
			require.Equal(t, tc.want, got.Palace)
			require.Equal(t, nc.Seats[tc.want].Stem, got.Stem)
			require.Equal(t, canon.BranchNgo, got.Branch)
		})
	}
}

func TestProjectBuildsProjectedViewAndDoesNotMutateChart(t *testing.T) {
	conv := convention.CohocVNReference()
	subject := ansao.SubjectFromSolar(15, 8, 1990, 12, 0, true)
	nc, err := ansao.Build(subject, conv)
	require.NoError(t, err)
	beforePlacements := append([]canon.StarID(nil), placementIDs(nc.Placements)...)
	annual := ansao.PlaceAnnualStars(2026, int(subject.LunarMonth), subject.HourBranch, nc.Meta.Forward)

	view, err := Project(nc, TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)

	require.Same(t, nc, view.Natal)
	require.Equal(t, TimeCoord{Year: 2026}, view.Time)
	require.Len(t, view.Effective, len(nc.Placements)+len(annual))
	require.Len(t, view.Markers, len(nc.Markers)+len(ansao.PlaceAnnualMarkers(2026)))

	annualCount := 0
	for _, rp := range view.Effective {
		if rp.Source.Layer == canon.LayerAnnual {
			annualCount++
		}
	}
	require.Equal(t, len(annual), annualCount)

	wantMajor, err := ActiveMajorCycle(nc, 2026-subject.Year+1)
	require.NoError(t, err)
	wantAnnual, err := ActiveAnnualCycle(nc, 2026)
	require.NoError(t, err)
	require.Equal(t, wantMajor, view.Cycles.Major)
	require.Equal(t, wantAnnual, view.Cycles.Annual)
	require.Equal(t, canon.LayerMinorCycle, view.Cycles.Minor.Layer)
	require.Equal(t, canon.BranchThin, view.Cycles.Minor.Palace)
	require.Equal(t, canon.BranchNgo, view.Cycles.Minor.Branch)
	requireTransformOnAnyPlacement(t, view.Effective, ansao.AnnualTuHoa(2026)[0])
	requireTransformOnAnyPlacement(t, view.Effective, ansao.MajorCycleTuHoa(wantMajor.Stem)[0])
	require.Equal(t, beforePlacements, placementIDs(nc.Placements))
}

func TestActiveDailyCycleWalksClockwiseFromMonthly(t *testing.T) {
	conv := convention.CohocVNReference()
	subject := ansao.SubjectFromSolar(15, 8, 1990, 12, 0, true)
	nc, err := ansao.Build(subject, conv)
	require.NoError(t, err)

	monthly, err := ActiveMonthlyCycle(nc, 2026, 4)
	require.NoError(t, err)
	daily, err := ActiveDailyCycle(nc, 2026, 4, 10)
	require.NoError(t, err)

	require.Equal(t, canon.LayerDaily, daily.Layer)
	require.Equal(t, monthly.Palace.Add(9), daily.Palace)
	require.Equal(t, monthly.Branch.Add(9), daily.Branch)
	require.Equal(t, nc.Seats[daily.Palace].Stem, daily.Stem)
}

func TestProjectRejectsMissingYear(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromLunar(15, 6, 1990, false, 12, true), conv)
	require.NoError(t, err)
	nc.Subject.Year = 0

	_, err = Project(nc, TimeCoord{Year: 2026}, conv)
	require.ErrorContains(t, err, "subject year")
}

func placementIDs(ps []chart.Placement) []canon.StarID {
	out := make([]canon.StarID, len(ps))
	for i, p := range ps {
		out[i] = p.ID
	}
	return out
}

func requireTransformOnAnyPlacement(t *testing.T, placements []resolve.ResolvedPlacement, transform chart.StarTransform) {
	t.Helper()
	for _, p := range placements {
		if p.ID == transform.Star && p.Transforms&transform.Bits != 0 {
			return
		}
	}
	require.Failf(t, "missing transform", "star %d bits %d", transform.Star, transform.Bits)
}
