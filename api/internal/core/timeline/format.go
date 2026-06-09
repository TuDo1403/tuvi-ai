package timeline

import (
	"fmt"
	"tuvi/internal/core/canon"
)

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
