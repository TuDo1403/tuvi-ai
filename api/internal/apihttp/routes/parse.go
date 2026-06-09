package routes

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/project"
)

func parseTimeCoord(r *http.Request, requireYear bool) (project.TimeCoord, bool, error) {
	q := r.URL.Query()
	yearText := strings.TrimSpace(q.Get("year"))
	if yearText == "" {
		if requireYear {
			return project.TimeCoord{}, false, fmt.Errorf("year is required")
		}
		return project.TimeCoord{}, false, nil
	}

	year, err := strconv.Atoi(yearText)
	if err != nil || year <= 0 {
		return project.TimeCoord{}, false, fmt.Errorf("year must be a positive integer")
	}
	t := project.TimeCoord{Year: year}

	if value := strings.TrimSpace(q.Get("month")); value != "" {
		month, err := strconv.Atoi(value)
		if err != nil || month < 1 || month > 12 {
			return project.TimeCoord{}, false, fmt.Errorf("month must be between 1 and 12")
		}
		t.Month = uint8(month)
	}
	if value := strings.TrimSpace(q.Get("day")); value != "" {
		day, err := strconv.Atoi(value)
		if err != nil || day < 1 || day > 31 {
			return project.TimeCoord{}, false, fmt.Errorf("day must be between 1 and 31")
		}
		t.Day = uint8(day)
	}
	if value := strings.TrimSpace(q.Get("hour")); value != "" {
		hour, err := strconv.Atoi(value)
		if err != nil || hour < 0 || hour > 23 {
			return project.TimeCoord{}, false, fmt.Errorf("hour must be between 0 and 23")
		}
		t.Hour = uint8(hour)
	}
	return t, true, nil
}

func parseRole(raw string) (canon.PalaceRole, error) {
	value := normalizePathToken(raw)
	if value == "" {
		return 0, fmt.Errorf("role is required")
	}
	if n, err := strconv.Atoi(value); err == nil {
		if n >= 0 && n < canon.RoleCount {
			return canon.PalaceRole(n), nil
		}
		return 0, fmt.Errorf("role id must be between 0 and %d", canon.RoleCount-1)
	}

	aliases := map[string]canon.PalaceRole{
		"self":       canon.RoleSelf,
		"menh":       canon.RoleSelf,
		"siblings":   canon.RoleSiblings,
		"huynh de":   canon.RoleSiblings,
		"spouse":     canon.RoleSpouse,
		"phu the":    canon.RoleSpouse,
		"children":   canon.RoleChildren,
		"tu tuc":     canon.RoleChildren,
		"wealth":     canon.RoleWealth,
		"tai bach":   canon.RoleWealth,
		"health":     canon.RoleHealth,
		"tat ach":    canon.RoleHealth,
		"travel":     canon.RoleTravel,
		"thien di":   canon.RoleTravel,
		"friends":    canon.RoleFriends,
		"no boc":     canon.RoleFriends,
		"career":     canon.RoleCareer,
		"quan loc":   canon.RoleCareer,
		"property":   canon.RoleProperty,
		"dien trach": canon.RoleProperty,
		"fortune":    canon.RoleFortune,
		"phuc duc":   canon.RoleFortune,
		"parents":    canon.RoleParents,
		"phu mau":    canon.RoleParents,
	}
	if role, ok := aliases[value]; ok {
		return role, nil
	}
	return 0, fmt.Errorf("unknown palace role %q", raw)
}

func roleScopeID(role canon.PalaceRole) string {
	ids := [...]string{"self", "siblings", "spouse", "children", "wealth", "health", "travel", "friends", "career", "property", "fortune", "parents"}
	if int(role) < 0 || int(role) >= len(ids) {
		return "unknown"
	}
	return ids[role]
}

func normalizePathToken(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.ReplaceAll(value, "-", " ")
	value = strings.ReplaceAll(value, "_", " ")
	for strings.Contains(value, "  ") {
		value = strings.ReplaceAll(value, "  ", " ")
	}
	return value
}

func subjectFromRequest(req ChartRequest) (chart.Subject, error) {
	if req.Hour < 0 || req.Hour > 23 {
		return chart.Subject{}, fmt.Errorf("hour must be between 0 and 23")
	}
	if req.Minute < 0 || req.Minute > 59 {
		return chart.Subject{}, fmt.Errorf("minute must be between 0 and 59")
	}

	mode := strings.ToLower(strings.TrimSpace(req.Calendar))
	if mode == "" {
		mode = "solar"
		if req.BirthDateIsSolar != nil && !*req.BirthDateIsSolar {
			mode = "lunar"
		}
	}

	switch mode {
	case "solar":
		if !validSolarDate(req.Day, req.Month, req.Year) {
			return chart.Subject{}, fmt.Errorf("invalid solar date")
		}
		return ansao.SubjectFromSolar(req.Day, req.Month, req.Year, req.Hour, req.Minute, req.Male), nil
	case "lunar":
		if req.Year <= 0 {
			return chart.Subject{}, fmt.Errorf("lunar year must be positive")
		}
		if req.Month < 1 || req.Month > 12 {
			return chart.Subject{}, fmt.Errorf("lunar month must be between 1 and 12")
		}
		if req.Day < 1 || req.Day > 30 {
			return chart.Subject{}, fmt.Errorf("lunar day must be between 1 and 30")
		}
		return ansao.SubjectFromLunar(req.Day, req.Month, req.Year, req.LeapMonth, req.Hour, req.Male), nil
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
