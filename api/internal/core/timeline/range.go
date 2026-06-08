package timeline

import (
	"fmt"
	"time"

	"tuvi/internal/core/chart"
)

func NormalizeRange(nc *chart.NatalChart, r Range, nowYear int) (Range, error) {
	if nc == nil {
		return Range{}, fmt.Errorf("timeline: nil natal chart")
	}
	if nc.Subject.Year <= 0 {
		return Range{}, fmt.Errorf("timeline: missing subject year")
	}
	if r.Mode == "" {
		r.Mode = RangeAge
	}
	if nowYear <= 0 {
		nowYear = time.Now().Year()
	}

	switch r.Mode {
	case RangeAge:
		if r.FromAge == 0 && r.ToAge == 0 {
			r.FromAge = 15
			r.ToAge = 80
		}
		if r.FromAge < 1 {
			r.FromAge = 1
		}
		if r.ToAge < r.FromAge {
			return Range{}, fmt.Errorf("timeline: from_age %d must be <= to_age %d", r.FromAge, r.ToAge)
		}
		r.FromYear = nc.Subject.Year + r.FromAge - 1
		r.ToYear = nc.Subject.Year + r.ToAge - 1
	case RangeYear:
		if r.FromYear <= 0 || r.ToYear <= 0 {
			return Range{}, fmt.Errorf("timeline: from_year and to_year are required for year range")
		}
		if r.FromYear > r.ToYear {
			return Range{}, fmt.Errorf("timeline: from_year %d must be <= to_year %d", r.FromYear, r.ToYear)
		}
		r.FromAge = r.FromYear - nc.Subject.Year + 1
		r.ToAge = r.ToYear - nc.Subject.Year + 1
		if r.FromAge < 1 {
			return Range{}, fmt.Errorf("timeline: from_year %d is before supported birth year %d", r.FromYear, nc.Subject.Year)
		}
	case RangeRelative:
		if r.AnchorYear <= 0 {
			r.AnchorYear = nowYear
		}
		if r.Years <= 0 {
			return Range{}, fmt.Errorf("timeline: years must be positive for relative range")
		}
		switch r.Direction {
		case "", "future":
			r.Direction = "future"
			r.FromYear = r.AnchorYear
			r.ToYear = r.AnchorYear + r.Years
		case "past":
			r.FromYear = r.AnchorYear - r.Years
			r.ToYear = r.AnchorYear
		default:
			return Range{}, fmt.Errorf("timeline: unknown relative direction %q", r.Direction)
		}
		return NormalizeRange(nc, Range{
			Mode:      RangeYear,
			FromYear:  r.FromYear,
			ToYear:    r.ToYear,
			FromMonth: r.FromMonth,
			ToMonth:   r.ToMonth,
			FromDay:   r.FromDay,
			ToDay:     r.ToDay,
			FromHour:  r.FromHour,
			ToHour:    r.ToHour,
		}, nowYear)
	case RangeLifetime:
		r.FromAge = 1
		r.ToAge = 120
		r.FromYear = nc.Subject.Year
		r.ToYear = nc.Subject.Year + 119
	default:
		return Range{}, fmt.Errorf("timeline: unsupported range mode %q", r.Mode)
	}
	return r, nil
}
