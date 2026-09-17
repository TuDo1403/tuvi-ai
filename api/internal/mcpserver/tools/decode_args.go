package tools

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/chart"
)

func decodeChartArgs(args map[string]any) (chartArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return chartArgs{}, err
	}
	var parsed chartArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return chartArgs{}, err
	}
	return parsed, nil
}

func subjectFromArgs(args chartArgs) (chart.Subject, error) {
	if args.Hour < 0 || args.Hour > 23 {
		return chart.Subject{}, fmt.Errorf("hour must be between 0 and 23")
	}
	if args.Minute < 0 || args.Minute > 59 {
		return chart.Subject{}, fmt.Errorf("minute must be between 0 and 59")
	}
	mode := strings.ToLower(strings.TrimSpace(args.Calendar))
	if mode == "" {
		mode = "solar"
		if args.BirthDateIsSolar != nil && !*args.BirthDateIsSolar {
			mode = "lunar"
		}
	}
	switch mode {
	case "solar":
		if !validSolarDate(args.Day, args.Month, args.Year) {
			return chart.Subject{}, fmt.Errorf("invalid solar date")
		}
		return ansao.SubjectFromSolar(args.Day, args.Month, args.Year, args.Hour, args.Minute, args.Male), nil
	case "lunar":
		if args.Year <= 0 {
			return chart.Subject{}, fmt.Errorf("lunar year must be positive")
		}
		if args.Month < 1 || args.Month > 12 {
			return chart.Subject{}, fmt.Errorf("lunar month must be between 1 and 12")
		}
		if args.Day < 1 || args.Day > 30 {
			return chart.Subject{}, fmt.Errorf("lunar day must be between 1 and 30")
		}
		return ansao.SubjectFromLunar(args.Day, args.Month, args.Year, args.LeapMonth, args.Hour, args.Male), nil
	default:
		return chart.Subject{}, fmt.Errorf("calendar must be solar or lunar")
	}
}

func validSolarDate(day, month, year int) bool {
	if year <= 0 || month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Year() == year && int(t.Month()) == month && t.Day() == day
}
