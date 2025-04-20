package star

import "tuvi/internal/tool/chart_inspect/element"

type Star struct {
	Name      string          `json:"Name"`
	Element   element.Element `json:"NguHanh"`
	Type      *StarType       `json:"Type,omitempty"`
	Highlight *int            `json:"Highline,omitempty"`
	Status    *string         `json:"Status,omitempty"`
}

type StarType int

const (
	_ StarType = iota + 2
	FixedStar
	_ StarType = iota + 3
	FlyingStar
)
