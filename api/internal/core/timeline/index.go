package timeline

import (
	"fmt"
	"sort"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/project"
)

func buildIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
	switch req.Grain {
	case GrainYear:
		return buildYearIndex(req, normalized, topicBranch)
	case GrainMonth:
		return buildMonthIndex(req, normalized, topicBranch)
	case GrainDay:
		return buildDayIndex(req, normalized, topicBranch)
	case GrainHour:
		return buildHourIndex(req, normalized, topicBranch)
	case GrainMajorCycle:
		return buildMajorCycleIndex(req, normalized, topicBranch)
	default:
		return nil, fmt.Errorf("timeline: unsupported grain %q", req.Grain)
	}
}

func buildMonthIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
	fromMonth, toMonth, err := monthBounds(normalized)
	if err != nil {
		return nil, err
	}
	needs := factNeedsForQuery(req.Query)
	out := make([]IndexedPeriod, 0, (normalized.ToYear-normalized.FromYear+1)*12)
	for year := normalized.FromYear; year <= normalized.ToYear; year++ {
		for month := fromMonth; month <= toMonth; month++ {
			view, err := project.Project(req.Chart, project.TimeCoord{Year: year, Month: uint8(month)}, req.Convention)
			if err != nil {
				return nil, err
			}
			period := periodKeyForTime(req, view, year, month, 0, 0, GrainMonth)
			indexed := newIndexedPeriod(period)
			addNeededFacts(req, &indexed, view, topicBranch, true, needs)
			out = append(out, indexed)
		}
	}
	return out, nil
}

func buildDayIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
	fromMonth, toMonth, err := monthBounds(normalized)
	if err != nil {
		return nil, err
	}
	fromDay, toDay, err := dayBounds(normalized)
	if err != nil {
		return nil, err
	}
	needs := factNeedsForQuery(req.Query)
	out := make([]IndexedPeriod, 0, (normalized.ToYear-normalized.FromYear+1)*12*30)
	for year := normalized.FromYear; year <= normalized.ToYear; year++ {
		for month := fromMonth; month <= toMonth; month++ {
			for day := fromDay; day <= toDay; day++ {
				view, err := project.Project(req.Chart, project.TimeCoord{Year: year, Month: uint8(month), Day: uint8(day)}, req.Convention)
				if err != nil {
					return nil, err
				}
				period := periodKeyForTime(req, view, year, month, day, 0, GrainDay)
				indexed := newIndexedPeriod(period)
				addNeededFacts(req, &indexed, view, topicBranch, true, needs)
				out = append(out, indexed)
			}
		}
	}
	return out, nil
}

func buildHourIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
	fromMonth, toMonth, err := monthBounds(normalized)
	if err != nil {
		return nil, err
	}
	fromDay, toDay, err := dayBounds(normalized)
	if err != nil {
		return nil, err
	}
	fromHour, toHour, err := hourBounds(normalized)
	if err != nil {
		return nil, err
	}
	needs := factNeedsForQuery(req.Query)
	out := make([]IndexedPeriod, 0, (normalized.ToYear-normalized.FromYear+1)*12*30*24)
	for year := normalized.FromYear; year <= normalized.ToYear; year++ {
		for month := fromMonth; month <= toMonth; month++ {
			for day := fromDay; day <= toDay; day++ {
				for hour := fromHour; hour <= toHour; hour++ {
					view, err := project.Project(req.Chart, project.TimeCoord{Year: year, Month: uint8(month), Day: uint8(day), Hour: uint8(hour)}, req.Convention)
					if err != nil {
						return nil, err
					}
					period := periodKeyForTime(req, view, year, month, day, hour, GrainHour)
					indexed := newIndexedPeriod(period)
					addNeededFacts(req, &indexed, view, topicBranch, true, needs)
					out = append(out, indexed)
				}
			}
		}
	}
	return out, nil
}

func buildYearIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
	needs := factNeedsForQuery(req.Query)
	out := make([]IndexedPeriod, 0, normalized.ToYear-normalized.FromYear+1)
	for year := normalized.FromYear; year <= normalized.ToYear; year++ {
		view, err := project.Project(req.Chart, project.TimeCoord{Year: year}, req.Convention)
		if err != nil {
			return nil, err
		}
		period := periodKeyForYear(req, view, year)
		indexed := newIndexedPeriod(period)
		addNeededFacts(req, &indexed, view, topicBranch, true, needs)
		out = append(out, indexed)
	}
	return out, nil
}

func buildMajorCycleIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
	needs := factNeedsForQuery(req.Query)
	type cycleSeat struct {
		start int
		seat  canon.Branch
	}
	cycles := make([]cycleSeat, 0, canon.BranchCount)
	for _, seat := range req.Chart.Seats {
		start := int(seat.MajorStartAge)
		if start <= 0 {
			continue
		}
		end := start + 9
		if start <= normalized.ToAge && end >= normalized.FromAge {
			cycles = append(cycles, cycleSeat{start: start, seat: seat.Branch})
		}
	}
	sort.Slice(cycles, func(i, j int) bool {
		return cycles[i].start < cycles[j].start
	})

	out := make([]IndexedPeriod, 0, len(cycles))
	for _, cycle := range cycles {
		year := req.Chart.Subject.Year + cycle.start - 1
		view, err := project.Project(req.Chart, project.TimeCoord{Year: year}, req.Convention)
		if err != nil {
			return nil, err
		}
		period := periodKeyForYear(req, view, year)
		period.Kind = GrainMajorCycle
		period.Year = 0
		period.Age = 0
		indexed := newIndexedPeriod(period)
		addNeededFacts(req, &indexed, view, topicBranch, false, needs)
		out = append(out, indexed)
	}
	return out, nil
}

func periodKeyForYear(req SearchRequest, view project.ChartView, year int) PeriodKey {
	return periodKeyForTime(req, view, year, 0, 0, 0, GrainYear)
}

func periodKeyForTime(req SearchRequest, view project.ChartView, year int, month int, day int, hour int, kind Grain) PeriodKey {
	age := year - req.Chart.Subject.Year + 1
	majorBranch := view.Cycles.Major.Palace
	majorStart := int(req.Chart.Seats[majorBranch].MajorStartAge)
	return PeriodKey{
		Kind:         kind,
		Year:         year,
		Month:        month,
		Day:          day,
		Hour:         hour,
		Age:          age,
		MajorFromAge: majorStart,
		MajorToAge:   majorStart + 9,
		MajorRole:    req.Chart.Seats[majorBranch].Role,
		MajorBranch:  majorBranch,
	}
}

func newIndexedPeriod(key PeriodKey) IndexedPeriod {
	return IndexedPeriod{
		Key:         key,
		ByKind:      make(map[FactKind][]int),
		ByStar:      make(map[canon.StarID][]int),
		ByTransform: make(map[canon.Transform][]int),
	}
}

func addFact(period *IndexedPeriod, fact Fact) {
	idx := len(period.Facts)
	period.Facts = append(period.Facts, fact)
	period.ByKind[fact.Kind] = append(period.ByKind[fact.Kind], idx)
	if fact.Star != canon.StarNone {
		period.ByStar[fact.Star] = append(period.ByStar[fact.Star], idx)
	}
	if fact.Kind == FactTransform {
		period.ByTransform[fact.Transform] = append(period.ByTransform[fact.Transform], idx)
	}
}
