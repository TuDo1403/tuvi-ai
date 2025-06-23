package tool

import (
	"time"
)

// AgentInterface defines the contract for agents that can process user queries
type AgentInterface interface {
	ProcessUserQuery(query string) (string, error)
}

// DateParams represents date and time parameters in a more structured way
type DateParams struct {
	Day     int
	Month   int
	Year    int
	Hour    int
	Minute  int
	IsSolar bool
}

// TuViChartParams represents all parameters needed to generate a TuVi chart
type TuViChartParams struct {
	Birth  DateParams
	Query  DateParams
	IsMale bool
}

// TimeShiftParams represents parameters for time shifting operations
type TimeShiftParams struct {
	Years   int
	Months  int
	Weeks   int
	Days    int
	Hours   int
	RefTime time.Time
	Layout  string
}
