package chart

import (
	"fmt"
	"strings"
)

// Star represents a TuVi astrological star
type Star struct {
	Name      string      `json:"Name"`
	Element   Element     `json:"NguHanh"`
	Type      *StarType   `json:"Type,omitempty"`
	Highlight *int        `json:"Highline,omitempty"`
	Status    *StarStatus `json:"Status,omitempty"`
}

type Stars []Star

// StarType categorizes stars as fixed or flying
type StarType int

const (
	_ StarType = iota + 2
	FixedStar
	_ StarType = iota + 3
	FlyingStar
)

// StarStatus represents the positional status of a star
type StarStatus string

// String returns a formatted string representation of the stars
func (ss Stars) String() string {
	stars := make([]string, len(ss))
	for i, star := range ss {
		stars[i] = star.String()
	}
	return strings.Join(stars, ", ")
}

// String returns a formatted string representation of the star
func (s Star) String() string {
	status := ""
	if s.Status != nil && *s.Status != "" {
		status = fmt.Sprintf(" (%s)", *s.Status)
	}
	return s.Name + status
}

// StarStatus behavior methods
func (s *StarStatus) String() string {
	if s == nil {
		return ""
	}
	return string(*s)
}

// IsExalted checks if the star is in "Đắc Địa" (exalted) position
func (s *StarStatus) IsExalted() bool {
	return s != nil && *s == "Đ"
}

// IsNeutral checks if the star is in "Bình Địa" (neutral) position
func (s *StarStatus) IsNeutral() bool {
	return s != nil && *s == "B"
}

// IsFallen checks if the star is in "Hãm Địa" (fallen) position
func (s *StarStatus) IsFallen() bool {
	return s != nil && *s == "H"
}

// IsStrong checks if the star is in "Miếu Vượng" (strong) position
func (s *StarStatus) IsStrong() bool {
	return s != nil && *s == "M"
}

// IsVisible checks if the star should be highlighted in analysis
func (s *Star) IsVisible() bool {
	return s.Highlight != nil && *s.Highlight > 0
}

// IsMainStar checks if this is a primary star
func (s *Star) IsMainStar() bool {
	return s.Type == nil // Main stars have no type specified
}

// IsFixedStar checks if this is a fixed (non-flying) star
func (s *Star) IsFixedStar() bool {
	return !s.IsFlyingStar()
}

// IsFlyingStar checks if this is a flying star
func (s *Star) IsFlyingStar() bool {
	return s.Type != nil && *s.Type == FlyingStar
}

// GetElementName returns the element name as a string
func (s *Star) GetElementName() string {
	switch s.Element {
	case Wood:
		return "Mộc"
	case Fire:
		return "Hỏa"
	case Earth:
		return "Thổ"
	case Metal:
		return "Kim"
	case Water:
		return "Thủy"
	default:
		return "Không xác định"
	}
}

// IsCompatibleWith checks if this star is compatible with another star's element
// Uses Wu Xing (Five Elements) compatibility theory
func (s *Star) IsCompatibleWith(other *Star) bool {
	// Same element is always compatible
	if s.Element == other.Element {
		return true
	}

	// Wu Xing compatibility: generating cycle (相生)
	switch s.Element {
	case Wood:
		return other.Element == Fire // Wood feeds Fire
	case Fire:
		return other.Element == Earth // Fire creates Earth (ash)
	case Earth:
		return other.Element == Metal // Earth contains Metal
	case Metal:
		return other.Element == Water // Metal collects Water
	case Water:
		return other.Element == Wood // Water nourishes Wood
	default:
		return false
	}
}
