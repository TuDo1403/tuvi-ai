package project

import (
	"fmt"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/resolve"
)

type TimeCoord struct {
	Year  int
	Month uint8
	Day   uint8
	Hour  uint8
}

type CycleOverlay struct {
	Layer  canon.SourceLayer
	Palace canon.Branch
	Stem   canon.Stem
	Branch canon.Branch
}

type ActiveCycles struct {
	Major   CycleOverlay
	Annual  CycleOverlay
	Minor   CycleOverlay
	Monthly CycleOverlay
	Daily   CycleOverlay
}

type ChartView struct {
	Natal     *chart.NatalChart
	Time      TimeCoord
	Cycles    ActiveCycles
	Effective []resolve.ResolvedPlacement
	BySeat    [canon.BranchCount]chart.Range
	Markers   []chart.MarkerSpan
}

func ActiveMajorCycle(nc *chart.NatalChart, age int) (CycleOverlay, error) {
	if nc == nil {
		return CycleOverlay{}, fmt.Errorf("project: nil natal chart")
	}
	if age <= 0 {
		return CycleOverlay{}, fmt.Errorf("project: invalid age %d", age)
	}
	for _, seat := range nc.Seats {
		start := int(seat.MajorStartAge)
		if start <= 0 {
			continue
		}
		if age >= start && age < start+10 {
			return CycleOverlay{
				Layer:  canon.LayerMajorCycle,
				Palace: seat.Branch,
				Stem:   seat.Stem,
				Branch: seat.Branch,
			}, nil
		}
	}
	return CycleOverlay{}, fmt.Errorf("project: no active major cycle for age %d", age)
}

func ActiveAnnualCycle(nc *chart.NatalChart, year int) (CycleOverlay, error) {
	if nc == nil {
		return CycleOverlay{}, fmt.Errorf("project: nil natal chart")
	}
	if year <= 0 {
		return CycleOverlay{}, fmt.Errorf("project: missing projection year")
	}
	if nc.Subject.Year <= 0 {
		return CycleOverlay{}, fmt.Errorf("project: missing subject year")
	}

	age := year - nc.Subject.Year + 1
	major, err := ActiveMajorCycle(nc, age)
	if err != nil {
		return CycleOverlay{}, err
	}

	palace := major.Palace
	step := age - int(nc.Seats[palace].MajorStartAge)
	if step > 0 {
		palace = palace.Add(6)
	}
	if step > 1 {
		direction := 1
		if nc.Seats[palace.Add(1)].MajorStartAge < nc.Seats[palace].MajorStartAge {
			direction = -1
		}
		palace = palace.Add(-direction)
		for i := 2; i < step; i++ {
			palace = palace.Add(direction)
		}
	}

	_, yearBranch := calendar.YearStemBranch(year)
	return CycleOverlay{
		Layer:  canon.LayerAnnual,
		Palace: palace,
		Stem:   nc.Seats[palace].Stem,
		Branch: yearBranch,
	}, nil
}

func ActiveMinorCycle(nc *chart.NatalChart, year int) (CycleOverlay, error) {
	if nc == nil {
		return CycleOverlay{}, fmt.Errorf("project: nil natal chart")
	}
	if year <= 0 {
		return CycleOverlay{}, fmt.Errorf("project: missing projection year")
	}

	start, ok := minorCycleStart(nc.Subject.YearBranch)
	if !ok {
		return CycleOverlay{}, fmt.Errorf("project: unsupported birth-year branch %d", nc.Subject.YearBranch)
	}
	_, yearBranch := calendar.YearStemBranch(year)
	delta := int(yearBranch) - int(nc.Subject.YearBranch)
	if !nc.Subject.Male {
		delta = -delta
	}
	palace := start.Add(delta)
	return CycleOverlay{
		Layer:  canon.LayerMinorCycle,
		Palace: palace,
		Stem:   nc.Seats[palace].Stem,
		Branch: yearBranch,
	}, nil
}

func ActiveMonthlyCycle(nc *chart.NatalChart, year int, month uint8) (CycleOverlay, error) {
	if month < 1 || month > 12 {
		return CycleOverlay{}, fmt.Errorf("project: invalid projection month %d", month)
	}
	if nc == nil {
		return CycleOverlay{}, fmt.Errorf("project: nil natal chart")
	}
	if nc.Subject.LunarMonth < 1 || nc.Subject.LunarMonth > 12 {
		return CycleOverlay{}, fmt.Errorf("project: invalid subject lunar month %d", nc.Subject.LunarMonth)
	}

	minor, err := ActiveMinorCycle(nc, year)
	if err != nil {
		return CycleOverlay{}, err
	}

	monthOne := minor.Palace.Add(-(int(nc.Subject.LunarMonth) - 1)).Add(int(nc.Subject.HourBranch))
	palace := monthOne.Add(int(month) - 1)
	return CycleOverlay{
		Layer:  canon.LayerMonthly,
		Palace: palace,
		Stem:   nc.Seats[palace].Stem,
		Branch: canon.BranchDan.Add(int(month) - 1),
	}, nil
}

func ActiveDailyCycle(nc *chart.NatalChart, year int, month uint8, day uint8) (CycleOverlay, error) {
	if day < 1 || day > 30 {
		return CycleOverlay{}, fmt.Errorf("project: invalid projection day %d", day)
	}
	monthly, err := ActiveMonthlyCycle(nc, year, month)
	if err != nil {
		return CycleOverlay{}, err
	}
	palace := monthly.Palace.Add(int(day) - 1)
	return CycleOverlay{
		Layer:  canon.LayerDaily,
		Palace: palace,
		Stem:   nc.Seats[palace].Stem,
		Branch: monthly.Branch.Add(int(day) - 1),
	}, nil
}

func NatalView(nc *chart.NatalChart, conv convention.Convention) (ChartView, error) {
	if nc == nil {
		return ChartView{}, fmt.Errorf("project: nil natal chart")
	}
	effective, err := resolve.ResolveChart(nc, conv)
	if err != nil {
		return ChartView{}, err
	}
	return ChartView{
		Natal:     nc,
		Effective: effective,
		BySeat:    nc.BySeat,
		Markers:   nc.Markers,
	}, nil
}

func Project(nc *chart.NatalChart, t TimeCoord, conv convention.Convention) (ChartView, error) {
	if nc == nil {
		return ChartView{}, fmt.Errorf("project: nil natal chart")
	}
	if t.Year <= 0 {
		return ChartView{}, fmt.Errorf("project: missing projection year")
	}
	if nc.Subject.Year <= 0 {
		return ChartView{}, fmt.Errorf("project: missing subject year")
	}

	major, err := ActiveMajorCycle(nc, t.Year-nc.Subject.Year+1)
	if err != nil {
		return ChartView{}, err
	}
	minor, err := ActiveMinorCycle(nc, t.Year)
	if err != nil {
		return ChartView{}, err
	}
	var monthly CycleOverlay
	if t.Month != 0 {
		monthly, err = ActiveMonthlyCycle(nc, t.Year, t.Month)
		if err != nil {
			return ChartView{}, err
		}
	}
	var daily CycleOverlay
	if t.Day != 0 {
		if t.Month == 0 {
			return ChartView{}, fmt.Errorf("project: projection day requires projection month")
		}
		daily, err = ActiveDailyCycle(nc, t.Year, t.Month, t.Day)
		if err != nil {
			return ChartView{}, err
		}
	}
	annual, err := ActiveAnnualCycle(nc, t.Year)
	if err != nil {
		return ChartView{}, err
	}

	placements := make([]chart.Placement, 0, len(nc.Placements)+24)
	placements = append(placements, nc.Placements...)
	placements = append(placements, ansao.PlaceAnnualStars(t.Year, int(nc.Subject.LunarMonth), nc.Subject.HourBranch, nc.Meta.Forward)...)
	sorted, bySeat := chart.IndexBySeat(placements)

	markers := make([]chart.MarkerSpan, 0, len(nc.Markers)+2)
	markers = append(markers, nc.Markers...)
	markers = append(markers, ansao.PlaceAnnualMarkers(t.Year)...)

	projected := *nc
	projected.Placements = sorted
	projected.BySeat = bySeat
	projected.Markers = markers
	projected.Transforms = mergeTransforms(
		nc.Transforms,
		ansao.MajorCycleTuHoa(major.Stem),
		ansao.AnnualTuHoa(t.Year),
	)

	effective, err := resolve.ResolveChart(&projected, conv)
	if err != nil {
		return ChartView{}, err
	}

	return ChartView{
		Natal:     nc,
		Time:      t,
		Cycles:    ActiveCycles{Major: major, Annual: annual, Minor: minor, Monthly: monthly, Daily: daily},
		Effective: effective,
		BySeat:    bySeat,
		Markers:   markers,
	}, nil
}

func minorCycleStart(yearBranch canon.Branch) (canon.Branch, bool) {
	switch yearBranch {
	case canon.BranchDan, canon.BranchNgo, canon.BranchTuat:
		return canon.BranchThin, true
	case canon.BranchThan, canon.BranchTy, canon.BranchThin:
		return canon.BranchTuat, true
	case canon.BranchTi, canon.BranchDau, canon.BranchSuu:
		return canon.BranchMui, true
	case canon.BranchHoi, canon.BranchMao, canon.BranchMui:
		return canon.BranchSuu, true
	default:
		return 0, false
	}
}

func mergeTransforms(groups ...[]chart.StarTransform) []chart.StarTransform {
	order := make([]canon.StarID, 0, canon.TransformCount*len(groups))
	byStar := map[canon.StarID]canon.TransformBits{}
	for _, group := range groups {
		for _, transform := range group {
			if _, ok := byStar[transform.Star]; !ok {
				order = append(order, transform.Star)
			}
			byStar[transform.Star] |= transform.Bits
		}
	}

	out := make([]chart.StarTransform, 0, len(order))
	for _, star := range order {
		out = append(out, chart.StarTransform{Star: star, Bits: byStar[star]})
	}
	return out
}
