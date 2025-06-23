package tool

import (
	"time"
)

// AgentInterface defines the interface that agents must implement for tool integration
type AgentInterface interface {
	ProcessUserQuery(query string) (string, error)
	GetName() string
	Close() error
}

// TuViChartParams holds parameters for generating a TuVi chart
type TuViChartParams struct {
	Birth struct {
		Minute  int
		Hour    int
		Day     int
		Month   int
		Year    int
		IsSolar bool
	}
	Query struct {
		Day     int
		Month   int
		Year    int
		IsSolar bool
	}
	IsMale bool
}

// TimeShiftParams holds parameters for time shifting operations
type TimeShiftParams struct {
	Years   int
	Months  int
	Weeks   int
	Days    int
	Hours   int
	RefTime time.Time
	Layout  string
}
