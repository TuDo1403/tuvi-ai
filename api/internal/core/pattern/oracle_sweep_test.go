package pattern

import (
	"fmt"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/oracle"
)

func TestOracleFixturePatternFocusSweep(t *testing.T) {
	conv := convention.CohocVNReference()
	fixtures := oracle.LoadFixtures(t)
	require.NotEmpty(t, fixtures)

	var checkedCharts int
	var checkedMatches int
	hitIDs := map[ID]bool{}
	hitFocuses := map[canon.Branch]bool{}

	for _, f := range fixtures {
		oc, err := oracle.Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := oracleSweepSubjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch

		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		view, err := project.Project(nc, project.TimeCoord{Year: f.Input.NamHan}, conv)
		require.NoErrorf(t, err, "project %s", f.Name)

		wantMajor, ok := oc.ActiveMajorPalace()
		require.Truef(t, ok, "%s missing oracle major cycle", f.Name)
		require.Equalf(t, wantMajor, view.Cycles.Major.Palace, "%s active major cycle", f.Name)

		wantMinor, ok := oc.ActiveMinorPalace()
		require.Truef(t, ok, "%s missing oracle minor cycle", f.Name)
		require.Equalf(t, wantMinor, view.Cycles.Minor.Palace, "%s active minor cycle", f.Name)

		byFocus := map[canon.Branch][]FocusMatch{}
		for _, fm := range DetectByFocus(view) {
			require.Lessf(t, int(fm.Focus), canon.BranchCount, "%s focus branch", f.Name)
			require.NotEmptyf(t, fm.Match.ID, "%s focus %d empty pattern id", f.Name, fm.Focus)
			require.NotEmptyf(t, fm.Match.Name, "%s pattern %s empty name", f.Name, fm.Match.ID)
			require.NotEmptyf(t, fm.Match.Branches, "%s pattern %s empty branches", f.Name, fm.Match.ID)
			require.NotEmptyf(t, fm.Match.Explanation, "%s pattern %s empty explanation", f.Name, fm.Match.ID)
			for _, br := range fm.Match.Branches {
				require.Lessf(t, int(br), canon.BranchCount, "%s pattern %s branch %d", f.Name, fm.Match.ID, br)
			}
			for _, explanation := range fm.Match.Explanation {
				require.Truef(t, explanation.Matched, "%s pattern %s unmatched explanation", f.Name, fm.Match.ID)
				require.NotEmptyf(t, explanation.Branches, "%s pattern %s explanation empty branches", f.Name, fm.Match.ID)
				for _, br := range explanation.Branches {
					require.Lessf(t, int(br), canon.BranchCount, "%s pattern %s explanation branch %d", f.Name, fm.Match.ID, br)
				}
			}
			byFocus[fm.Focus] = append(byFocus[fm.Focus], fm)
			hitIDs[fm.Match.ID] = true
			hitFocuses[fm.Focus] = true
			checkedMatches++
		}

		require.Lenf(t, byFocus, canon.BranchCount, "%s must detect at least one source pattern from every focus palace; missing %v", f.Name, missingOracleSweepFocuses(byFocus))
		checkedCharts++
	}

	require.Greater(t, checkedCharts, 30)
	require.Greater(t, checkedMatches, checkedCharts*canon.BranchCount)
	require.Len(t, hitFocuses, canon.BranchCount)
	require.Greater(t, len(hitIDs), 20)
}

func oracleSweepSubjectOf(f oracle.Fixture) chart.Subject {
	if f.Input.Solar {
		return ansao.SubjectFromSolar(f.Input.Day, f.Input.Month, f.Input.Year, f.Input.Hour, f.Input.Minute, f.Input.Male)
	}
	return ansao.SubjectFromLunar(f.Input.Day, f.Input.Month, f.Input.Year, false, f.Input.Hour, f.Input.Male)
}

func missingOracleSweepFocuses(byFocus map[canon.Branch][]FocusMatch) []string {
	var missing []string
	for i := 0; i < canon.BranchCount; i++ {
		br := canon.Branch(i)
		if len(byFocus[br]) == 0 {
			missing = append(missing, fmt.Sprint(br))
		}
	}
	sort.Strings(missing)
	return missing
}
