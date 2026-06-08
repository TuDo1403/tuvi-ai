package timeline

import (
	"fmt"
	"sort"

	"tuvi/internal/core/calendar"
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
	out := make([]IndexedPeriod, 0, (normalized.ToYear-normalized.FromYear+1)*12)
	for year := normalized.FromYear; year <= normalized.ToYear; year++ {
		for month := fromMonth; month <= toMonth; month++ {
			view, err := project.Project(req.Chart, project.TimeCoord{Year: year, Month: uint8(month)}, req.Convention)
			if err != nil {
				return nil, err
			}
			period := periodKeyForTime(req, view, year, month, 0, 0, GrainMonth)
			indexed := newIndexedPeriod(period)
			addCycleFacts(req, &indexed, view, topicBranch, true)
			addPlacementFacts(req, &indexed, view, topicBranch)
			addTransformFacts(req, &indexed, view, topicBranch)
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
				addCycleFacts(req, &indexed, view, topicBranch, true)
				addPlacementFacts(req, &indexed, view, topicBranch)
				addTransformFacts(req, &indexed, view, topicBranch)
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
					addCycleFacts(req, &indexed, view, topicBranch, true)
					addPlacementFacts(req, &indexed, view, topicBranch)
					addTransformFacts(req, &indexed, view, topicBranch)
					out = append(out, indexed)
				}
			}
		}
	}
	return out, nil
}

func buildYearIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
	out := make([]IndexedPeriod, 0, normalized.ToYear-normalized.FromYear+1)
	for year := normalized.FromYear; year <= normalized.ToYear; year++ {
		view, err := project.Project(req.Chart, project.TimeCoord{Year: year}, req.Convention)
		if err != nil {
			return nil, err
		}
		period := periodKeyForYear(req, view, year)
		indexed := newIndexedPeriod(period)
		addCycleFacts(req, &indexed, view, topicBranch, true)
		addPlacementFacts(req, &indexed, view, topicBranch)
		addTransformFacts(req, &indexed, view, topicBranch)
		out = append(out, indexed)
	}
	return out, nil
}

func buildMajorCycleIndex(req SearchRequest, normalized Range, topicBranch canon.Branch) ([]IndexedPeriod, error) {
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
		addCycleFacts(req, &indexed, view, topicBranch, false)
		addPlacementFacts(req, &indexed, view, topicBranch)
		addTransformFacts(req, &indexed, view, topicBranch)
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
		ByRole:      make(map[canon.PalaceRole][]int),
		ByTransform: make(map[canon.Transform][]int),
		ByLayer:     make(map[canon.SourceLayer][]int),
	}
}

func addFact(period *IndexedPeriod, fact Fact) {
	idx := len(period.Facts)
	period.Facts = append(period.Facts, fact)
	period.ByKind[fact.Kind] = append(period.ByKind[fact.Kind], idx)
	if fact.Star != canon.StarNone {
		period.ByStar[fact.Star] = append(period.ByStar[fact.Star], idx)
	}
	period.ByRole[fact.Role] = append(period.ByRole[fact.Role], idx)
	if fact.Kind == FactTransform {
		period.ByTransform[fact.Transform] = append(period.ByTransform[fact.Transform], idx)
	}
	period.ByLayer[fact.Layer] = append(period.ByLayer[fact.Layer], idx)
}

func addCycleFacts(req SearchRequest, indexed *IndexedPeriod, view project.ChartView, topicBranch canon.Branch, includeAnnual bool) {
	major := view.Cycles.Major
	majorRole := req.Chart.Seats[major.Palace].Role
	addFact(indexed, Fact{
		ID:              fmt.Sprintf("ev_%s_cycle_major_%d_%d", periodID(indexed.Key), indexed.Key.MajorFromAge, indexed.Key.MajorToAge),
		Kind:            FactCycle,
		Period:          indexed.Key,
		Cycle:           CycleMajor,
		Layer:           canon.LayerMajorCycle,
		Role:            majorRole,
		Branch:          major.Palace,
		RelationToTopic: relationBetween(topicBranch, major.Palace),
		Strength:        relationStrength(relationBetween(topicBranch, major.Palace)),
	})
	if !includeAnnual {
		return
	}
	minor := view.Cycles.Minor
	minorRole := req.Chart.Seats[minor.Palace].Role
	addFact(indexed, Fact{
		ID:              fmt.Sprintf("ev_%s_cycle_minor_%d", periodID(indexed.Key), indexed.Key.Year),
		Kind:            FactCycle,
		Period:          indexed.Key,
		Cycle:           CycleMinor,
		Layer:           canon.LayerMinorCycle,
		Role:            minorRole,
		Branch:          minor.Palace,
		RelationToTopic: relationBetween(topicBranch, minor.Palace),
		Strength:        relationStrength(relationBetween(topicBranch, minor.Palace)),
	})
	annual := view.Cycles.Annual
	annualRole := req.Chart.Seats[annual.Palace].Role
	addFact(indexed, Fact{
		ID:              fmt.Sprintf("ev_%s_cycle_annual_%d", periodID(indexed.Key), indexed.Key.Year),
		Kind:            FactCycle,
		Period:          indexed.Key,
		Cycle:           CycleAnnual,
		Layer:           canon.LayerAnnual,
		Role:            annualRole,
		Branch:          annual.Palace,
		RelationToTopic: relationBetween(topicBranch, annual.Palace),
		Strength:        relationStrength(relationBetween(topicBranch, annual.Palace)),
	})
	if view.Time.Month != 0 {
		monthly := view.Cycles.Monthly
		monthlyRole := req.Chart.Seats[monthly.Palace].Role
		addFact(indexed, Fact{
			ID:              fmt.Sprintf("ev_%s_cycle_monthly_%d_%02d", periodID(indexed.Key), indexed.Key.Year, indexed.Key.Month),
			Kind:            FactCycle,
			Period:          indexed.Key,
			Cycle:           CycleMonthly,
			Layer:           canon.LayerMonthly,
			Role:            monthlyRole,
			Branch:          monthly.Palace,
			RelationToTopic: relationBetween(topicBranch, monthly.Palace),
			Strength:        relationStrength(relationBetween(topicBranch, monthly.Palace)),
		})
	}
	if view.Time.Day != 0 {
		daily := view.Cycles.Daily
		dailyRole := req.Chart.Seats[daily.Palace].Role
		addFact(indexed, Fact{
			ID:              fmt.Sprintf("ev_%s_cycle_daily_%d_%02d_%02d", periodID(indexed.Key), indexed.Key.Year, indexed.Key.Month, indexed.Key.Day),
			Kind:            FactCycle,
			Period:          indexed.Key,
			Cycle:           CycleDaily,
			Layer:           canon.LayerDaily,
			Role:            dailyRole,
			Branch:          daily.Palace,
			RelationToTopic: relationBetween(topicBranch, daily.Palace),
			Strength:        relationStrength(relationBetween(topicBranch, daily.Palace)),
		})
	}
}

func addPlacementFacts(req SearchRequest, indexed *IndexedPeriod, view project.ChartView, topicBranch canon.Branch) {
	for placementIndex, placement := range view.Effective {
		role := req.Chart.Seats[placement.At].Role
		relation := relationBetween(topicBranch, placement.At)
		addFact(indexed, Fact{
			ID:              fmt.Sprintf("ev_%s_placement_%s_star_%d_%d", periodID(indexed.Key), SourceLayerID(placement.Source.Layer), placement.ID, placementIndex),
			Kind:            FactPlacement,
			Period:          indexed.Key,
			Layer:           placement.Source.Layer,
			Role:            role,
			Branch:          placement.At,
			Star:            placement.ID,
			StarClass:       placement.Class,
			RelationToTopic: relation,
			Strength:        relationStrength(relation),
		})
	}
}

func addTransformFacts(req SearchRequest, indexed *IndexedPeriod, view project.ChartView, topicBranch canon.Branch) {
	for placementIndex, placement := range view.Effective {
		for _, layer := range []canon.SourceLayer{canon.LayerNatal, canon.LayerMajorCycle, canon.LayerAnnual} {
			sourceStem, sourceBranch, ok := transformSource(req, view, layer, indexed.Key.Year)
			if !ok {
				continue
			}
			for transform := canon.TransformLoc; transform < canon.TransformCount; transform++ {
				if !placement.Transforms.Has(layer, transform) {
					continue
				}
				toRole := req.Chart.Seats[placement.At].Role
				fromRole := req.Chart.Seats[sourceBranch].Role
				relation := relationBetween(topicBranch, placement.At)
				addFact(indexed, Fact{
					ID:              fmt.Sprintf("ev_%s_transform_%s_%s_star_%d_%d", periodID(indexed.Key), SourceLayerID(layer), TransformID(transform), placement.ID, placementIndex),
					Kind:            FactTransform,
					Period:          indexed.Key,
					Layer:           layer,
					Role:            toRole,
					Branch:          placement.At,
					Star:            placement.ID,
					StarClass:       placement.Class,
					Transform:       transform,
					FromRole:        fromRole,
					FromBranch:      sourceBranch,
					ToRole:          toRole,
					ToBranch:        placement.At,
					RelationToTopic: relation,
					Strength:        relationStrength(relation),
					Polarity:        transformPolarity(transform),
				})
				_ = sourceStem
			}
		}
	}
}

func transformSource(req SearchRequest, view project.ChartView, layer canon.SourceLayer, year int) (canon.Stem, canon.Branch, bool) {
	switch layer {
	case canon.LayerNatal:
		return req.Chart.Subject.YearStem, req.Chart.Subject.YearBranch, true
	case canon.LayerMajorCycle:
		return view.Cycles.Major.Stem, view.Cycles.Major.Palace, true
	case canon.LayerAnnual:
		if year <= 0 {
			year = view.Time.Year
		}
		stem, branch := calendar.YearStemBranch(year)
		return stem, branch, true
	default:
		return 0, 0, false
	}
}

func periodID(period PeriodKey) string {
	switch period.Kind {
	case GrainMajorCycle:
		return fmt.Sprintf("major_%d_%d", period.MajorFromAge, period.MajorToAge)
	case GrainMonth:
		return fmt.Sprintf("month_%d_%02d", period.Year, period.Month)
	case GrainDay:
		return fmt.Sprintf("day_%d_%02d_%02d", period.Year, period.Month, period.Day)
	case GrainHour:
		return fmt.Sprintf("hour_%d_%02d_%02d_%02d", period.Year, period.Month, period.Day, period.Hour)
	default:
		return fmt.Sprintf("year_%d", period.Year)
	}
}

func monthBounds(r Range) (int, int, error) {
	from, to := r.FromMonth, r.ToMonth
	if from == 0 {
		from = 1
	}
	if to == 0 {
		to = 12
	}
	if from < 1 || from > 12 || to < 1 || to > 12 || from > to {
		return 0, 0, fmt.Errorf("timeline: month range must be within 1..12 and from_month <= to_month")
	}
	return from, to, nil
}

func dayBounds(r Range) (int, int, error) {
	from, to := r.FromDay, r.ToDay
	if from == 0 {
		from = 1
	}
	if to == 0 {
		to = 30
	}
	if from < 1 || from > 30 || to < 1 || to > 30 || from > to {
		return 0, 0, fmt.Errorf("timeline: day range must be within 1..30 and from_day <= to_day")
	}
	return from, to, nil
}

func hourBounds(r Range) (int, int, error) {
	from, to := r.FromHour, r.ToHour
	if to == 0 && from == 0 {
		return 0, 23, nil
	}
	if to == 0 {
		to = from
	}
	if from < 0 || from > 23 || to < 0 || to > 23 || from > to {
		return 0, 0, fmt.Errorf("timeline: hour range must be within 0..23 and from_hour <= to_hour")
	}
	return from, to, nil
}

func SourceLayerID(layer canon.SourceLayer) string {
	switch layer {
	case canon.LayerNatal:
		return "natal"
	case canon.LayerMajorCycle:
		return "major_cycle"
	case canon.LayerAnnual:
		return "annual"
	case canon.LayerMonthly:
		return "monthly"
	case canon.LayerDaily:
		return "daily"
	case canon.LayerHourly:
		return "hourly"
	case canon.LayerMinorCycle:
		return "minor_cycle"
	default:
		return "unknown"
	}
}

func TransformID(transform canon.Transform) string {
	switch transform {
	case canon.TransformLoc:
		return "loc"
	case canon.TransformQuyen:
		return "quyen"
	case canon.TransformKhoa:
		return "khoa"
	case canon.TransformKy:
		return "ky"
	default:
		return "unknown"
	}
}

func transformPolarity(transform canon.Transform) string {
	if transform == canon.TransformKy {
		return "pressure"
	}
	return "support"
}
