// Package board turns immutable charts into denormalized DTOs for UI and tools.
package board

import (
	"encoding/hex"
	"fmt"
	"sort"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/project"
	"tuvi/internal/core/registry"
	"tuvi/internal/core/resolve"
)

// DTO is the semantic board payload consumed by HTTP, MCP, and the frontend.
type DTO struct {
	Center CenterDTO                  `json:"center"`
	Cells  [canon.BranchCount]CellDTO `json:"cells"`
	PhiHoa []PhiHoaDTO                `json:"phi_hoa"`
}

// CenterDTO contains chart-wide metadata shown in the square board center.
type CenterDTO struct {
	BuildHash  string `json:"build_hash"`
	Convention string `json:"convention"`
	Bureau     string `json:"bureau"`
	Polarity   string `json:"polarity"`
	Direction  string `json:"direction"`
	Gender     string `json:"gender"`
	LunarDay   uint8  `json:"lunar_day"`
	LunarMonth uint8  `json:"lunar_month"`
	LeapMonth  bool   `json:"leap_month"`
	YearStem   string `json:"year_stem"`
	YearBranch string `json:"year_branch"`
	HourBranch string `json:"hour_branch"`
}

// GridCoord is the authentic 4x4 square board position. The center 2x2 is
// reserved for CenterDTO; only the 12 perimeter cells are used here.
type GridCoord struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// CellDTO is one palace cell on the square board.
type CellDTO struct {
	Branch     string      `json:"branch"`
	BranchID   uint8       `json:"branch_id"`
	Stem       string      `json:"stem"`
	Role       string      `json:"role"`
	RoleID     uint8       `json:"role_id"`
	Element    string      `json:"element"`
	MajorAge   uint8       `json:"major_age"`
	LifeStage  string      `json:"life_stage"`
	IsBodySeat bool        `json:"is_body_seat"`
	Grid       GridCoord   `json:"grid"`
	Stars      []StarDTO   `json:"stars"`
	Markers    []MarkerDTO `json:"markers"`
	Cycles     []CycleDTO  `json:"cycles"`
}

// StarDTO is a resolved presentation row for one placement.
type StarDTO struct {
	ID         string   `json:"id"`
	StarID     uint16   `json:"star_id"`
	Name       string   `json:"name"`
	Prefix     string   `json:"prefix"`
	Element    string   `json:"element"`
	Brightness string   `json:"brightness"`
	Class      string   `json:"class"`
	Order      uint16   `json:"order"`
	Rule       string   `json:"rule"`
	Transforms []string `json:"transforms"`
	Modifiers  []string `json:"modifiers"`
}

// MarkerDTO is one Tuần/Triệt void-marker affecting a cell. A marker spans two
// adjacent seats; the engine emits one entry per affected seat. LayerID/Prefix
// identify the span's source layer (natal vs lưu) so a client can pair the two
// seats sharing a (Kind, LayerID) into a single span and prefix flowing markers.
type MarkerDTO struct {
	Kind    string `json:"kind"`
	Prefix  string `json:"prefix"`
	LayerID uint8  `json:"layer_id"`
	Rule    string `json:"rule"`
}

// CycleDTO marks an active temporal cycle in a palace.
type CycleDTO struct {
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	LayerID  uint8  `json:"layer_id"`
	Prefix   string `json:"prefix"`
	Palace   string `json:"palace"`
	PalaceID uint8  `json:"palace_id"`
	Stem     string `json:"stem"`
	Branch   string `json:"branch"`
	BranchID uint8  `json:"branch_id"`
}

// PhiHoaDTO is one palace-stem Tứ Hóa flight: a source palace emits a
// transformation to the palace containing that transform's host star.
type PhiHoaDTO struct {
	FromBranchID uint8  `json:"from_branch_id"`
	FromBranch   string `json:"from_branch"`
	FromRoleID   uint8  `json:"from_role_id"`
	FromRole     string `json:"from_role"`
	FromStem     string `json:"from_stem"`
	ToBranchID   uint8  `json:"to_branch_id"`
	ToBranch     string `json:"to_branch"`
	ToRoleID     uint8  `json:"to_role_id"`
	ToRole       string `json:"to_role"`
	StarID       uint16 `json:"star_id"`
	Star         string `json:"star"`
	TransformID  uint8  `json:"transform_id"`
	Transform    string `json:"transform"`
	Label        string `json:"label"`
}

// Build creates a semantic board DTO from an immutable natal chart.
func Build(nc *chart.NatalChart, conv convention.Convention) (DTO, error) {
	if nc == nil {
		return DTO{}, fmt.Errorf("board: nil chart")
	}

	// Resolve all placements at once so each cell gets brightness, transforms,
	// and strength modifiers without re-running the brightness/transform logic.
	resolved, err := resolve.ResolveChart(nc, conv)
	if err != nil {
		return DTO{}, err
	}

	return buildDTO(nc, conv, resolved, nc.Markers, nil), nil
}

// BuildView creates a projected board DTO for a concrete time coordinate.
func BuildView(nc *chart.NatalChart, t project.TimeCoord, conv convention.Convention) (DTO, error) {
	view, err := project.Project(nc, t, conv)
	if err != nil {
		return DTO{}, err
	}
	return BuildChartView(view, conv)
}

// BuildChartView creates a board DTO from a precomputed projected chart view.
func BuildChartView(view project.ChartView, conv convention.Convention) (DTO, error) {
	if view.Natal == nil {
		return DTO{}, fmt.Errorf("board: nil projected chart")
	}
	return buildDTO(view.Natal, conv, view.Effective, view.Markers, cycleDTOs(view)), nil
}

func buildDTO(
	nc *chart.NatalChart,
	conv convention.Convention,
	resolved []resolve.ResolvedPlacement,
	markers []chart.MarkerSpan,
	cycles []CycleDTO,
) DTO {
	// Bucket resolved placements by branch so buildCell can look up its stars
	// in O(placements) total rather than O(placements * branches).
	byBranch := make(map[canon.Branch][]resolve.ResolvedPlacement, canon.BranchCount)
	for _, rp := range resolved {
		byBranch[rp.At] = append(byBranch[rp.At], rp)
	}

	dto := DTO{Center: Center(nc), PhiHoa: phiHoaDTOs(nc, conv)}
	for i := 0; i < canon.BranchCount; i++ {
		b := canon.Branch(i)
		cell := buildCell(nc, conv, b, byBranch[b], markers, cyclesForBranch(cycles, b))
		dto.Cells[b] = cell
	}
	return dto
}

// Center builds only the center metadata block.
func Center(nc *chart.NatalChart) CenterDTO {
	lex := lexicon.Vietnamese
	return CenterDTO{
		BuildHash:  hex.EncodeToString(nc.BuildHash[:]),
		Convention: string(nc.Convention),
		Bureau:     lex.Bureau(nc.Meta.Bureau),
		Polarity:   lex.Polarity(nc.Meta.Polarity),
		Direction:  lex.Direction(nc.Meta.Forward),
		Gender:     lex.Gender(nc.Subject.Male),
		LunarDay:   nc.Subject.LunarDay,
		LunarMonth: nc.Subject.LunarMonth,
		LeapMonth:  nc.Subject.LeapMonth,
		YearStem:   lex.Stem(nc.Subject.YearStem),
		YearBranch: lex.Branch(nc.Subject.YearBranch),
		HourBranch: lex.Branch(nc.Subject.HourBranch),
	}
}

func buildCell(
	nc *chart.NatalChart,
	conv convention.Convention,
	b canon.Branch,
	bucket []resolve.ResolvedPlacement,
	markers []chart.MarkerSpan,
	cycles []CycleDTO,
) CellDTO {
	lex := lexicon.Vietnamese
	seat := nc.Seats[b]

	stars := make([]StarDTO, 0, len(bucket))
	for _, rp := range bucket {
		stars = append(stars, starDTO(rp, conv.Registry, lex))
	}
	sort.SliceStable(stars, func(i, j int) bool {
		if stars[i].Order == stars[j].Order {
			return stars[i].StarID < stars[j].StarID
		}
		return stars[i].Order < stars[j].Order
	})

	return CellDTO{
		Branch:     lex.Branch(b),
		BranchID:   uint8(b),
		Stem:       lex.Stem(seat.Stem),
		Role:       lex.Role(seat.Role),
		RoleID:     uint8(seat.Role),
		Element:    lex.Element(seat.Element),
		MajorAge:   seat.MajorStartAge,
		LifeStage:  lex.LifeStage(seat.LifeStage),
		IsBodySeat: seat.IsBodySeat,
		Grid:       GridForBranch(b),
		Stars:      stars,
		Markers:    markersForBranch(markers, b, lex),
		Cycles:     cycles,
	}
}

func starDTO(rp resolve.ResolvedPlacement, reg registry.StarRegistry, lex lexicon.Lexicon) StarDTO {
	// Collect Tứ Hóa labels in stable layer order. Natal labels keep the legacy
	// unprefixed shape; projected labels include their temporal source.
	transforms := []string{}
	for _, layer := range []canon.SourceLayer{
		canon.LayerNatal,
		canon.LayerMajorCycle,
		canon.LayerAnnual,
		canon.LayerMonthly,
		canon.LayerDaily,
		canon.LayerHourly,
	} {
		for _, t := range []canon.Transform{canon.TransformLoc, canon.TransformQuyen, canon.TransformKhoa, canon.TransformKy} {
			if !rp.Transforms.Has(layer, t) {
				continue
			}
			label := lex.Transform(t)
			if layer != canon.LayerNatal {
				label = lex.SourcePrefix(layer) + " " + label
			}
			transforms = append(transforms, label)
		}
	}

	// Collect interpretation-layer modifier labels in encounter order. Projected
	// marker modifiers must retain their layer so tools don't confuse L. Triệt
	// with natal Triệt.
	modifiers := []string{}
	for _, m := range rp.Strength.Modifiers {
		if label := modifierLabel(m, lex); label != "" {
			modifiers = append(modifiers, label)
		}
	}

	def, _ := reg.Star(rp.ID)

	return StarDTO{
		ID:         fmt.Sprintf("star:%d", rp.ID),
		StarID:     uint16(rp.ID),
		Name:       lex.Star(reg, rp.ID),
		Prefix:     lex.SourcePrefix(rp.Source.Layer),
		Element:    lex.Element(def.Element),
		Brightness: lex.Brightness(rp.Brightness),
		Class:      lex.Class(rp.Class),
		Order:      rp.Order,
		Rule:       string(rp.Rule),
		Transforms: transforms,
		Modifiers:  modifiers,
	}
}

func modifierLabel(m resolve.StrengthModifier, lex lexicon.Lexicon) string {
	label := lex.Modifier(m.Kind)
	if label == "" {
		return ""
	}
	if prefix := lex.SourcePrefix(m.Source.Layer); prefix != "" {
		return prefix + " " + label
	}
	return label
}

func markersForBranch(spans []chart.MarkerSpan, b canon.Branch, lex lexicon.Lexicon) []MarkerDTO {
	out := []MarkerDTO{}
	for _, m := range spans {
		if !m.Affects(b) {
			continue
		}
		out = append(out, MarkerDTO{
			Kind:    lex.Marker(m.Kind),
			Prefix:  lex.SourcePrefix(m.Source.Layer),
			LayerID: uint8(m.Source.Layer),
			Rule:    string(m.Rule),
		})
	}
	return out
}

func cycleDTOs(view project.ChartView) []CycleDTO {
	lex := lexicon.Vietnamese
	cycles := []CycleDTO{
		cycleDTO("major", "Đại vận", view.Cycles.Major, lex),
		cycleDTO("annual", "Lưu niên", view.Cycles.Annual, lex),
		cycleDTO("minor", "Tiểu hạn", view.Cycles.Minor, lex),
	}
	if view.Time.Month != 0 {
		cycles = append(cycles, cycleDTO("monthly", "Nguyệt hạn", view.Cycles.Monthly, lex))
	}
	if view.Time.Day != 0 {
		cycles = append(cycles, cycleDTO("daily", "Nhật hạn", view.Cycles.Daily, lex))
	}
	return cycles
}

func cycleDTO(kind, label string, c project.CycleOverlay, lex lexicon.Lexicon) CycleDTO {
	return CycleDTO{
		Kind:     kind,
		Label:    label,
		LayerID:  uint8(c.Layer),
		Prefix:   lex.SourcePrefix(c.Layer),
		Palace:   lex.Branch(c.Palace),
		PalaceID: uint8(c.Palace),
		Stem:     lex.Stem(c.Stem),
		Branch:   lex.Branch(c.Branch),
		BranchID: uint8(c.Branch),
	}
}

func phiHoaDTOs(nc *chart.NatalChart, conv convention.Convention) []PhiHoaDTO {
	if nc == nil {
		return []PhiHoaDTO{}
	}

	lex := lexicon.Vietnamese
	starBranch := make(map[canon.StarID]canon.Branch, len(nc.Placements))
	for _, placement := range nc.Placements {
		if placement.Source.Layer != canon.LayerNatal {
			continue
		}
		if _, ok := starBranch[placement.ID]; ok {
			continue
		}
		starBranch[placement.ID] = placement.At
	}

	out := make([]PhiHoaDTO, 0, canon.BranchCount*canon.TransformCount)
	for i := 0; i < canon.BranchCount; i++ {
		from := canon.Branch(i)
		fromSeat := nc.Seats[from]
		for _, assignment := range ansao.NatalTuHoa(fromSeat.Stem) {
			transform, ok := transformFromBits(assignment.Bits)
			if !ok {
				continue
			}
			to, ok := starBranch[assignment.Star]
			if !ok {
				continue
			}
			toSeat := nc.Seats[to]
			transformLabel := lex.Transform(transform)
			starLabel := lex.Star(conv.Registry, assignment.Star)
			out = append(out, PhiHoaDTO{
				FromBranchID: uint8(from),
				FromBranch:   lex.Branch(from),
				FromRoleID:   uint8(fromSeat.Role),
				FromRole:     lex.Role(fromSeat.Role),
				FromStem:     lex.Stem(fromSeat.Stem),
				ToBranchID:   uint8(to),
				ToBranch:     lex.Branch(to),
				ToRoleID:     uint8(toSeat.Role),
				ToRole:       lex.Role(toSeat.Role),
				StarID:       uint16(assignment.Star),
				Star:         starLabel,
				TransformID:  uint8(transform),
				Transform:    transformLabel,
				Label:        fmt.Sprintf("%s %s → %s", transformLabel, starLabel, lex.Role(toSeat.Role)),
			})
		}
	}

	return out
}

func transformFromBits(bits canon.TransformBits) (canon.Transform, bool) {
	for transform := canon.TransformLoc; transform < canon.TransformCount; transform++ {
		if bits.Has(canon.LayerNatal, transform) {
			return transform, true
		}
	}
	return 0, false
}

func cyclesForBranch(cycles []CycleDTO, b canon.Branch) []CycleDTO {
	out := []CycleDTO{}
	for _, c := range cycles {
		if canon.Branch(c.PalaceID) == b {
			out = append(out, c)
		}
	}
	return out
}

// PalaceByRole returns the board cell for a requested palace role.
func PalaceByRole(dto DTO, role canon.PalaceRole) (CellDTO, bool) {
	for _, cell := range dto.Cells {
		if cell.RoleID == uint8(role) {
			return cell, true
		}
	}
	return CellDTO{}, false
}

// GridForBranch returns the standard square lá số perimeter layout.
func GridForBranch(b canon.Branch) GridCoord {
	return [canon.BranchCount]GridCoord{
		canon.BranchTy:   {Row: 3, Col: 2},
		canon.BranchSuu:  {Row: 3, Col: 1},
		canon.BranchDan:  {Row: 3, Col: 0},
		canon.BranchMao:  {Row: 2, Col: 0},
		canon.BranchThin: {Row: 1, Col: 0},
		canon.BranchTi:   {Row: 0, Col: 0},
		canon.BranchNgo:  {Row: 0, Col: 1},
		canon.BranchMui:  {Row: 0, Col: 2},
		canon.BranchThan: {Row: 0, Col: 3},
		canon.BranchDau:  {Row: 1, Col: 3},
		canon.BranchTuat: {Row: 2, Col: 3},
		canon.BranchHoi:  {Row: 3, Col: 3},
	}[b]
}
