package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
)

func TestMajorCycleDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	checked := 0
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)
		require.Greaterf(t, oc.Age, 0, "%s oracle age", f.Name)

		want, ok := oc.ActiveMajorPalace()
		require.Truef(t, ok, "%s missing ĐV. Mệnh marker", f.Name)

		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch

		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		got, err := project.ActiveMajorCycle(nc, oc.Age)
		require.NoErrorf(t, err, "major cycle %s age %d", f.Name, oc.Age)
		require.Equalf(t, want, got.Palace, "%s active major cycle age=%d", f.Name, oc.Age)
		checked++
	}
	require.Greater(t, checked, 30)
}

func TestCrossYearFixtureCoverage(t *testing.T) {
	byYear := map[int]int{}
	for _, f := range LoadFixtures(t) {
		byYear[f.Input.NamHan]++
	}

	require.GreaterOrEqualf(t, byYear[2026], 30, "default annual fixture coverage")
	for _, year := range []int{2020, 2023, 2030} {
		require.GreaterOrEqualf(t, byYear[year], 3, "cross-year annual fixture coverage for %d", year)
	}
}

func TestMinorCycleDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	checked := 0
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		want, ok := oc.ActiveMinorPalace()
		require.Truef(t, ok, "%s missing TV. Mệnh marker", f.Name)

		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch

		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		got, err := project.ActiveMinorCycle(nc, f.Input.NamHan)
		require.NoErrorf(t, err, "minor cycle %s year %d", f.Name, f.Input.NamHan)
		require.Equalf(t, want, got.Palace, "%s active minor cycle", f.Name)
		checked++
	}
	require.Greater(t, checked, 30)
}

func TestMonthlyCycleDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	checked := 0
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch

		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		for month := 1; month <= 12; month++ {
			want, ok := oc.ActiveMonthlyPalace(month)
			require.Truef(t, ok, "%s missing tháng hạn %d marker", f.Name, month)

			got, err := project.ActiveMonthlyCycle(nc, f.Input.NamHan, uint8(month))
			require.NoErrorf(t, err, "monthly cycle %s year %d month %d", f.Name, f.Input.NamHan, month)
			require.Equalf(t, want, got.Palace, "%s active monthly cycle month=%d", f.Name, month)

			view, err := project.Project(nc, project.TimeCoord{Year: f.Input.NamHan, Month: uint8(month)}, conv)
			require.NoErrorf(t, err, "project monthly %s year %d month %d", f.Name, f.Input.NamHan, month)
			require.Equalf(t, want, view.Cycles.Monthly.Palace, "%s projected monthly cycle month=%d", f.Name, month)
			checked++
		}
	}
	require.Greater(t, checked, 500)
}

func TestAnnualStarsDifferential(t *testing.T) {
	checked := 0
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch

		want := map[canon.StarID]canon.Branch{}
		for _, seat := range oc.Seats {
			for _, p := range seat.Placements {
				if p.Layer != canon.LayerAnnual || annualTransformName(p.RawName) {
					continue
				}
				require.Truef(t, p.Known, "%s unknown annual star %q", f.Name, p.RawName)
				if prev, ok := want[p.Star]; ok {
					require.Equalf(t, prev, seat.Branch, "%s duplicate annual star %q", f.Name, p.RawName)
					continue
				}
				want[p.Star] = seat.Branch
			}
		}
		require.Greaterf(t, len(want), 20, "%s annual oracle star count", f.Name)

		got := map[canon.StarID]canon.Branch{}
		for _, p := range ansao.PlaceAnnualStars(f.Input.NamHan, int(s.LunarMonth), s.HourBranch, ansao.Forward(oc.Polarity, oc.Male)) {
			require.Equalf(t, canon.LayerAnnual, p.Source.Layer, "%s annual source layer", f.Name)
			got[p.ID] = p.At
		}

		require.Equalf(t, want, got, "%s annual placements", f.Name)
		checked += len(want)
	}
	require.Greater(t, checked, 700)
}

func TestAnnualTuHoaDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	hoa := []struct {
		t    canon.Transform
		name string
	}{
		{canon.TransformLoc, "L.Hóa lộc"},
		{canon.TransformQuyen, "L.Hóa quyền"},
		{canon.TransformKhoa, "L.Hóa khoa"},
		{canon.TransformKy, "L.Hóa kỵ"},
	}
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		pos := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			pos[p.ID] = p.At
		}

		transforms := ansao.AnnualTuHoa(f.Input.NamHan)
		require.Lenf(t, transforms, canon.TransformCount, "%s annual Tứ Hóa count", f.Name)
		for i, h := range hoa {
			st := transforms[i]
			require.Truef(t, st.Bits.Has(canon.LayerAnnual, h.t), "%s: %s annual bit", f.Name, h.name)
			got, ok := pos[st.Star]
			require.Truef(t, ok, "%s: %s host star %d not placed", f.Name, h.name, st.Star)
			want, ok := cohocTuHoaBranch(f.Cohoc, h.name)
			require.Truef(t, ok, "%s: cohoc missing %s", f.Name, h.name)
			require.Equalf(t, want, got, "%s: %s host palace", f.Name, h.name)
		}
	}
}

func TestProjectedChartViewDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	checked := 0
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		view, err := project.Project(nc, project.TimeCoord{Year: f.Input.NamHan}, conv)
		require.NoErrorf(t, err, "project %s", f.Name)
		wantMajor, ok := oc.ActiveMajorPalace()
		require.Truef(t, ok, "%s missing ĐV. Mệnh marker", f.Name)
		require.Equalf(t, wantMajor, view.Cycles.Major.Palace, "%s active major palace", f.Name)
		wantMinor, ok := oc.ActiveMinorPalace()
		require.Truef(t, ok, "%s missing TV. Mệnh marker", f.Name)
		require.Equalf(t, wantMinor, view.Cycles.Minor.Palace, "%s active minor palace", f.Name)

		wantAnnual := map[canon.StarID]canon.Branch{}
		for _, seat := range oc.Seats {
			for _, p := range seat.Placements {
				if p.Layer == canon.LayerAnnual && p.Known && !annualTransformName(p.RawName) {
					wantAnnual[p.Star] = seat.Branch
				}
			}
		}
		gotAnnual := map[canon.StarID]canon.Branch{}
		for _, p := range view.Effective {
			if p.Source.Layer == canon.LayerAnnual {
				gotAnnual[p.ID] = p.At
			}
		}
		require.Equalf(t, wantAnnual, gotAnnual, "%s projected annual placements", f.Name)

		for _, h := range []struct {
			t    canon.Transform
			name string
		}{
			{canon.TransformLoc, "L.Hóa lộc"},
			{canon.TransformQuyen, "L.Hóa quyền"},
			{canon.TransformKhoa, "L.Hóa khoa"},
			{canon.TransformKy, "L.Hóa kỵ"},
		} {
			wantBranch, ok := cohocTuHoaBranch(f.Cohoc, h.name)
			require.Truef(t, ok, "%s missing %s", f.Name, h.name)
			requireAnnualTransformAt(t, view.Effective, h.t, wantBranch, f.Name, h.name)
		}
		checked++
	}
	require.Greater(t, checked, 30)
}

func annualTransformName(name string) bool {
	switch name {
	case "L.Hóa lộc", "L.Hóa quyền", "L.Hóa khoa", "L.Hóa kỵ":
		return true
	default:
		return false
	}
}

func requireAnnualTransformAt(t *testing.T, placements []resolve.ResolvedPlacement, transform canon.Transform, branch canon.Branch, fixture, name string) {
	t.Helper()
	for _, p := range placements {
		if p.At == branch && p.Transforms.Has(canon.LayerAnnual, transform) {
			return
		}
	}
	require.Failf(t, "missing annual transform", "%s %s at branch %d", fixture, name, branch)
}
