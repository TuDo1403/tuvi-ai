package tools

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"tuvi/internal/core/calendar"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/project"
)

func timeCoordFromArgs(args chartArgs, required bool) (project.TimeCoord, error) {
	if args.Time == nil {
		if required {
			return project.TimeCoord{}, fmt.Errorf("time.year is required")
		}
		return project.TimeCoord{}, nil
	}
	return projectTimeCoordFromTimeArgs(*args.Time, required)
}

func projectTimeCoordFromTimeArgs(input timeArgs, required bool) (project.TimeCoord, error) {
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	calendarMode := strings.ToLower(strings.TrimSpace(input.Calendar))
	if mode == "" {
		mode = calendarMode
	}
	if mode == "" {
		mode = "engine_coord"
	}
	if mode == "relative" {
		relative := normalizeSearch(input.Relative)
		if relative == "" || relative == "today" || relative == "hom nay" || relative == "now" || relative == "bay gio" || relative == "current" || relative == "this month" || relative == "thang nay" {
			mode = "current"
		}
	}

	if mode == "current" {
		tz := strings.TrimSpace(input.Timezone)
		if tz == "" {
			tz = "Asia/Ho_Chi_Minh"
		}
		loc, err := time.LoadLocation(tz)
		if err != nil {
			return project.TimeCoord{}, fmt.Errorf("time.timezone %q is unknown", tz)
		}
		now := time.Now().In(loc)
		lunar := calendar.SolarToLunar(now.Day(), int(now.Month()), now.Year())
		input.Year = lunar.Year
		input.Month = lunar.Month
		input.Day = lunar.Day
		input.Hour = now.Hour()
		mode = "engine_coord"
	}

	if mode == "solar" {
		if input.Year <= 0 {
			return project.TimeCoord{}, fmt.Errorf("time.year is required for solar projection")
		}
		if input.Month != 0 || input.Day != 0 {
			if input.Month == 0 || input.Day == 0 {
				return project.TimeCoord{}, fmt.Errorf("time.month and time.day are both required for solar projection conversion")
			}
			if !validSolarDate(input.Day, input.Month, input.Year) {
				return project.TimeCoord{}, fmt.Errorf("time solar date is invalid")
			}
			lunar := calendar.SolarToLunar(input.Day, input.Month, input.Year)
			input.Year = lunar.Year
			input.Month = lunar.Month
			input.Day = lunar.Day
		}
		mode = "engine_coord"
	}

	if mode != "engine_coord" && mode != "lunar" {
		return project.TimeCoord{}, fmt.Errorf("time.calendar must be solar, lunar, or engine_coord")
	}
	t := project.TimeCoord{Year: input.Year}
	if required && t.Year <= 0 {
		return project.TimeCoord{}, fmt.Errorf("time.year is required")
	}
	if t.Year < 0 {
		return project.TimeCoord{}, fmt.Errorf("time.year must be positive")
	}
	if input.Month < 0 || input.Month > 12 {
		return project.TimeCoord{}, fmt.Errorf("time.month must be between 1 and 12")
	}
	if input.Day < 0 || input.Day > 30 {
		return project.TimeCoord{}, fmt.Errorf("time.day must be between 1 and 30")
	}
	if input.Day > 0 && input.Month == 0 {
		return project.TimeCoord{}, fmt.Errorf("time.day requires time.month")
	}
	if input.Hour < 0 || input.Hour > 23 {
		return project.TimeCoord{}, fmt.Errorf("time.hour must be between 0 and 23")
	}
	t.Month = uint8(input.Month)
	t.Day = uint8(input.Day)
	t.Hour = uint8(input.Hour)
	return t, nil
}

func (s *Server) callCalendarResolve(args map[string]any) (CallResult, error) {
	parsed, err := decodeTimeArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	mode := strings.ToLower(strings.TrimSpace(parsed.Mode))
	if mode == "" {
		mode = strings.ToLower(strings.TrimSpace(parsed.Calendar))
	}
	if mode == "" {
		mode = "solar"
	}
	tz := strings.TrimSpace(parsed.Timezone)
	if tz == "" {
		tz = "Asia/Ho_Chi_Minh"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return errorResult(fmt.Errorf("calendar.resolve: unknown timezone %q", tz)), nil
	}

	solarDay, solarMonth, solarYear := parsed.Day, parsed.Month, parsed.Year
	hour, minute := parsed.Hour, parsed.Minute
	lunar := calendar.LunarDate{Day: parsed.Day, Month: parsed.Month, Year: parsed.Year, Leap: parsed.LeapMonth}
	source := mode
	relative := normalizeSearch(parsed.Relative)
	relativeGranularity := ""
	if mode == "relative" {
		relativeGranularity = calendarRelativeGranularity(relative)
	}
	if mode == "relative" && relativeGranularity != "" {
		mode = "current"
	}

	switch mode {
	case "current":
		now := time.Now().In(loc)
		solarDay, solarMonth, solarYear = now.Day(), int(now.Month()), now.Year()
		hour, minute = now.Hour(), now.Minute()
		lunar = calendar.SolarToLunar(solarDay, solarMonth, solarYear)
	case "solar":
		if !validSolarDate(solarDay, solarMonth, solarYear) {
			return errorResult(fmt.Errorf("calendar.resolve: invalid solar date")), nil
		}
		if hour < 0 || hour > 23 {
			return errorResult(fmt.Errorf("calendar.resolve: hour must be between 0 and 23")), nil
		}
		if minute < 0 || minute > 59 {
			return errorResult(fmt.Errorf("calendar.resolve: minute must be between 0 and 59")), nil
		}
		lunar = calendar.SolarToLunar(solarDay, solarMonth, solarYear)
	case "lunar", "engine_coord":
		if lunar.Year <= 0 {
			return errorResult(fmt.Errorf("calendar.resolve: lunar year must be positive")), nil
		}
		if lunar.Month < 1 || lunar.Month > 12 {
			return errorResult(fmt.Errorf("calendar.resolve: lunar month must be between 1 and 12")), nil
		}
		if lunar.Day < 1 || lunar.Day > 30 {
			return errorResult(fmt.Errorf("calendar.resolve: lunar day must be between 1 and 30")), nil
		}
		solarDay, solarMonth, solarYear = lunar.ToSolar()
	default:
		return errorResult(fmt.Errorf("calendar.resolve: mode must be current, solar, lunar, engine_coord, or relative")), nil
	}

	yearStem, yearBranch := calendar.YearStemBranch(lunar.Year)
	hourBranch := calendar.HourBranch(hour)
	projection := timeArgs{
		Calendar:  "engine_coord",
		Timezone:  tz,
		Year:      lunar.Year,
		Month:     lunar.Month,
		Day:       lunar.Day,
		Hour:      hour,
		Minute:    minute,
		LeapMonth: lunar.Leap,
	}
	switch relativeGranularity {
	case "year":
		projection.Month = 0
		projection.Day = 0
		projection.Hour = 0
		projection.Minute = 0
	case "month":
		projection.Day = 0
		projection.Hour = 0
		projection.Minute = 0
	case "day":
		projection.Hour = 0
		projection.Minute = 0
	}
	granularity := calendarGranularity(parsed, mode)
	if relativeGranularity != "" {
		granularity = relativeGranularity
	}
	payload := CalendarResolvePayload{
		Solar: CalendarDateDTO{
			Year:     solarYear,
			Month:    solarMonth,
			Day:      solarDay,
			Hour:     hour,
			Minute:   minute,
			Timezone: tz,
		},
		Lunar: CalendarDateDTO{
			Year:      lunar.Year,
			Month:     lunar.Month,
			Day:       lunar.Day,
			Hour:      hour,
			Minute:    minute,
			Timezone:  tz,
			LeapMonth: lunar.Leap,
		},
		CanChi: CalendarCanChiDTO{
			Year:         lexicon.Vietnamese.Stem(yearStem) + " " + lexicon.Vietnamese.Branch(yearBranch),
			YearStemID:   stemID(yearStem),
			YearBranchID: branchID(yearBranch),
			HourBranch:   lexicon.Vietnamese.Branch(hourBranch),
			HourBranchID: branchID(hourBranch),
		},
		ProjectionTime: CalendarProjectionDTO{
			Calendar:  projection.Calendar,
			Timezone:  projection.Timezone,
			Year:      projection.Year,
			Month:     projection.Month,
			Day:       projection.Day,
			Hour:      projection.Hour,
			Minute:    projection.Minute,
			LeapMonth: projection.LeapMonth,
		},
		Granularity: granularity,
		Source:      source,
	}
	return jsonResult(payload)
}

func decodeTimeArgs(args map[string]any) (timeArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return timeArgs{}, err
	}
	var parsed timeArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return timeArgs{}, err
	}
	return parsed, nil
}

func calendarGranularity(t timeArgs, mode string) string {
	relative := normalizeSearch(t.Relative)
	if strings.Contains(relative, "now") || strings.Contains(relative, "bay gio") || strings.Contains(relative, "gio nay") {
		return "hour"
	}
	if mode == "current" || t.Day > 0 {
		return "day"
	}
	if t.Month > 0 {
		return "month"
	}
	if t.Year > 0 {
		return "year"
	}
	return "none"
}

func calendarRelativeGranularity(relative string) string {
	switch relative {
	case "", "today", "hom nay", "current":
		return "day"
	case "now", "bay gio", "gio nay", "this hour", "hour":
		return "hour"
	case "this month", "thang nay", "current month", "month":
		return "month"
	case "this year", "nam nay", "current year", "year":
		return "year"
	default:
		return ""
	}
}
