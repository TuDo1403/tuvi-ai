// Package chart holds the immutable natal chart model and the relationship
// algebra over the fixed Earthly-Branch ring. Relationships are pure modular
// arithmetic on canonical branch positions — never stored, never able to drift.
// They use canonical ring order, NOT the visual board layout.
package chart

import "tuvi/internal/core/canon"

// PlacementFlags carries per-placement booleans (reserved; e.g. lưu duplicates).
type PlacementFlags uint16

// Range is a contiguous window [Off, Off+Len) into a Placements slice.
type Range struct {
	Off uint16
	Len uint16
}

// SourceRef records which temporal layer (and which source can/chi) placed a star.
type SourceRef struct {
	Layer  canon.SourceLayer
	Year   int16 // 0 for natal
	Stem   canon.Stem
	Branch canon.Branch
}

// Placement is a normalized star placement — the SINGLE model for natal,
// đại vận, lưu niên, and flowing tứ hóa stars. Brightness/transforms are NOT
// stored here; they are resolved later (package resolve) from registry+convention.
type Placement struct {
	ID     canon.StarID
	At     canon.Branch
	Source SourceRef
	Flags  PlacementFlags
	Rule   canon.RuleID
}

// Seat is the permanent skeleton of a palace at a fixed branch position.
type Seat struct {
	Branch        canon.Branch
	Stem          canon.Stem
	Role          canon.PalaceRole
	Element       canon.Element // nạp âm; convention-derived (may be unset)
	MajorStartAge uint8         // đại vận start age (6,16,26…)
	LifeStage     canon.LifeStage
	IsBodySeat    bool // Thân cư here
}

// MarkerSpan models Tuần/Triệt as a boundary effect over two adjacent seats.
type MarkerSpan struct {
	Kind   canon.MarkerKind
	Seats  [2]canon.Branch
	Source SourceRef
	Rule   canon.RuleID
}

// Affects reports whether the span touches branch b.
func (m MarkerSpan) Affects(b canon.Branch) bool {
	return m.Seats[0] == b || m.Seats[1] == b
}

// StarTransform records a transform a chart confers on a specific star. Natal
// Tứ Hóa lives here rather than on Placement because it is a subject-derived
// fact, not a registry/convention resolution: the birth-year stem promotes four
// stars to Hóa Lộc/Quyền/Khoa/Kỵ. Bits are at the LayerNatal layer; a later
// resolve step merges these with đại-vận/lưu-niên transforms onto placements.
type StarTransform struct {
	Star canon.StarID
	Bits canon.TransformBits
}

// Bureau is the element class (Cục) that drives Tử Vi placement and đại vận.
type Bureau uint8

const (
	BureauUnknown Bureau = iota // not yet derived
	BureauWater2                // Thủy nhị cục
	BureauWood3                 // Mộc tam cục
	BureauMetal4                // Kim tứ cục
	BureauEarth5                // Thổ ngũ cục
	BureauFire6                 // Hỏa lục cục
)

// Subject is the birth input in lunar coordinates (solar→lunar is done in
// package calendar, a later plan). It is the immutable seed of a chart.
type Subject struct {
	Year       int
	LunarDay   uint8
	LunarMonth uint8
	LeapMonth  bool
	YearStem   canon.Stem
	YearBranch canon.Branch
	HourBranch canon.Branch
	Male       bool
}

// NatalMeta holds chart-level derived facts (filled by the an-sao engine later).
type NatalMeta struct {
	Polarity canon.Polarity
	Bureau   Bureau // BureauUnknown until the an-sao engine sets it
	Forward  bool   // đại hạn direction (thuận) from âm-dương × gender
}

// NatalChart is the immutable, timeless natal chart. Time-specific facts
// (đại vận/lưu niên overlays) are NEVER written here — they belong to a
// projected ChartView (later plan).
type NatalChart struct {
	Subject    Subject
	Convention canon.ConventionID
	Meta       NatalMeta
	Seats      [canon.BranchCount]Seat  // index = branch position
	Placements []Placement              // natal only; the sorted output of IndexBySeat (nil == empty chart)
	BySeat     [canon.BranchCount]Range // offsets into Placements; produced together with it by IndexBySeat
	Markers    []MarkerSpan
	Transforms []StarTransform               // natal Tứ Hóa (subject-derived); nil == none
	RoleAt     [canon.RoleCount]canon.Branch // role → branch (O(1) lookup)
	BodyAt     canon.Branch
	BuildHash  [32]byte
}

// NatalAt returns the natal placements on seat b (zero-allocation slice view).
func (c *NatalChart) NatalAt(b canon.Branch) []Placement {
	r := c.BySeat[b]
	return c.Placements[r.Off : r.Off+r.Len]
}

// SeatOf returns the branch a palace role occupies.
func (c *NatalChart) SeatOf(role canon.PalaceRole) canon.Branch {
	return c.RoleAt[role]
}
