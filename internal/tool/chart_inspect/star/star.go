package star

import (
	"fmt"
	"tuvi/internal/tool/chart_inspect/element"
)

type Star struct {
	Name      string          `json:"Name"`
	Element   element.Element `json:"NguHanh"`
	Type      *StarType       `json:"Type,omitempty"`
	Highlight *int            `json:"Highline,omitempty"`
	Status    *StarStatus     `json:"Status,omitempty"`
}

func (s *Star) String() string {
	status := ""
	if s.Status != nil && *s.Status != "" {
		status = fmt.Sprintf(" (%s)", *s.Status)
	}

	return s.Name + status
}

type StarType int

const (
	_ StarType = iota + 2
	FixedStar
	_ StarType = iota + 3
	FlyingStar
)

type StarStatus string

func (s *StarStatus) String() string {
	if s == nil {
		return ""
	}
	return string(*s)
}

func (s *StarStatus) IsDacDia() bool {
	if s == nil {
		return false
	}
	return *s == "Đ"
}

func (s *StarStatus) IsBinhDia() bool {
	if s == nil {
		return false
	}
	return *s == "B"
}

func (s *StarStatus) IsHamDia() bool {
	if s == nil {
		return false
	}
	return *s == "H"
}

func (s *StarStatus) IsMieuVuong() bool {
	if s == nil {
		return false
	}
	return *s == "M"
}
