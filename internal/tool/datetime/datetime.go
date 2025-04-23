package datetime

import (
	"strings"
	"time"
)

// RelativeRequest describes how far you want to move away from Ref.
// Positive numbers mean “in the future”, negative numbers mean “in the past”.
type RelativeRequest struct {
	Years, Months, Weeks, Days int
	Hours                      int
	// Optional.  If not supplied, we assume time.Now() in Local().
	Ref time.Time
	// Optional output layout.  Leave blank to just return time.Time.
	Layout string // e.g. time.RFC3339, "02-01-2006", …
}

// Shift applies the requested offsets and returns both the raw time.Time
// and the formatted string (empty if req.Layout == "").
func Shift(req RelativeRequest) (time.Time, string) {
	ref := req.Ref
	if ref.IsZero() { // default to “now” in local TZ
		ref = time.Now()
	}

	// Years / Months first – AddDate handles month-end rollover.
	ref = ref.AddDate(req.Years, req.Months+req.Weeks*4, req.Days)

	// Hours via duration.
	ref = ref.Add(time.Duration(req.Hours) * time.Hour)

	if req.Layout == "" {
		return ref, ""
	}
	return ref, ref.Format(req.Layout)
}

// Next returns Shift(Years: n) -- handy for “next year”, “next 3 months”, …
func Next(amount int, unit string) time.Time {
	switch strings.ToLower(unit) {
	case "year", "years":
		t, _ := Shift(RelativeRequest{Years: amount})
		return t
	case "month", "months":
		t, _ := Shift(RelativeRequest{Months: amount})
		return t
	case "week", "weeks":
		t, _ := Shift(RelativeRequest{Weeks: amount})
		return t
	case "day", "days":
		t, _ := Shift(RelativeRequest{Days: amount})
		return t
	default:
		panic("unsupported unit")
	}
}
