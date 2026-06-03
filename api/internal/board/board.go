// Package board turns immutable charts into denormalized DTOs for UI and tools.
package board

import (
	"encoding/hex"
	"fmt"
	"sort"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/registry"
)

// DTO is the semantic board payload consumed by HTTP, MCP, and the frontend.
type DTO struct {
	Center CenterDTO                  `json:"center"`
	Cells  [canon.BranchCount]CellDTO `json:"cells"`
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
}

// StarDTO is a resolved presentation row for one placement.
type StarDTO struct {
	ID         string `json:"id"`
	StarID     uint16 `json:"star_id"`
	Name       string `json:"name"`
	Prefix     string `json:"prefix"`
	Brightness string `json:"brightness"`
	Class      string `json:"class"`
	Order      uint16 `json:"order"`
	Rule       string `json:"rule"`
}

// MarkerDTO is a Tuần/Triệt span rendered inside each affected cell.
type MarkerDTO struct {
	Kind string `json:"kind"`
	Rule string `json:"rule"`
}

// Build creates a semantic board DTO from an immutable natal chart.
func Build(nc *chart.NatalChart, conv convention.Convention) (DTO, error) {
	if nc == nil {
		return DTO{}, fmt.Errorf("board: nil chart")
	}

	dto := DTO{Center: Center(nc)}
	for i := 0; i < canon.BranchCount; i++ {
		b := canon.Branch(i)
		cell, err := buildCell(nc, conv, b)
		if err != nil {
			return DTO{}, err
		}
		dto.Cells[b] = cell
	}
	return dto, nil
}

// Center builds only the center metadata block.
func Center(nc *chart.NatalChart) CenterDTO {
	return CenterDTO{
		BuildHash:  hex.EncodeToString(nc.BuildHash[:]),
		Convention: string(nc.Convention),
		Bureau:     BureauName(nc.Meta.Bureau),
		Polarity:   PolarityName(nc.Meta.Polarity),
		Direction:  DirectionName(nc.Meta.Forward),
		Gender:     GenderName(nc.Subject.Male),
		LunarDay:   nc.Subject.LunarDay,
		LunarMonth: nc.Subject.LunarMonth,
		LeapMonth:  nc.Subject.LeapMonth,
		YearStem:   StemName(nc.Subject.YearStem),
		YearBranch: BranchName(nc.Subject.YearBranch),
		HourBranch: BranchName(nc.Subject.HourBranch),
	}
}

func buildCell(nc *chart.NatalChart, conv convention.Convention, b canon.Branch) (CellDTO, error) {
	seat := nc.Seats[b]
	stars := make([]StarDTO, 0, len(nc.NatalAt(b)))
	for _, p := range nc.NatalAt(b) {
		def, ok := conv.Registry.Star(p.ID)
		if !ok {
			return CellDTO{}, fmt.Errorf("board: star %d not in convention registry", p.ID)
		}
		stars = append(stars, starDTO(p, def, conv))
	}
	sort.SliceStable(stars, func(i, j int) bool {
		if stars[i].Order == stars[j].Order {
			return stars[i].StarID < stars[j].StarID
		}
		return stars[i].Order < stars[j].Order
	})

	return CellDTO{
		Branch:     BranchName(b),
		BranchID:   uint8(b),
		Stem:       StemName(seat.Stem),
		Role:       RoleName(seat.Role),
		RoleID:     uint8(seat.Role),
		Element:    ElementName(seat.Element),
		MajorAge:   seat.MajorStartAge,
		LifeStage:  LifeStageName(seat.LifeStage),
		IsBodySeat: seat.IsBodySeat,
		Grid:       GridForBranch(b),
		Stars:      stars,
		Markers:    markersForBranch(nc, b),
	}, nil
}

func starDTO(p chart.Placement, def registry.StarDef, conv convention.Convention) StarDTO {
	brightness := conv.Brightness(p.ID, p.At).Value
	return StarDTO{
		ID:         fmt.Sprintf("star:%d", p.ID),
		StarID:     uint16(p.ID),
		Name:       def.HanViet,
		Prefix:     SourcePrefix(p.Source.Layer),
		Brightness: BrightnessName(brightness),
		Class:      StarKindName(def.Kind),
		Order:      def.DefaultOrder,
		Rule:       string(p.Rule),
	}
}

func markersForBranch(nc *chart.NatalChart, b canon.Branch) []MarkerDTO {
	markers := []MarkerDTO{}
	for _, m := range nc.Markers {
		if !m.Affects(b) {
			continue
		}
		markers = append(markers, MarkerDTO{Kind: MarkerKindName(m.Kind), Rule: string(m.Rule)})
	}
	return markers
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

func BranchName(b canon.Branch) string {
	return pick(int(b), []string{"Tý", "Sửu", "Dần", "Mão", "Thìn", "Tỵ", "Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi"})
}

func StemName(s canon.Stem) string {
	return pick(int(s), []string{"Giáp", "Ất", "Bính", "Đinh", "Mậu", "Kỷ", "Canh", "Tân", "Nhâm", "Quý"})
}

func RoleName(r canon.PalaceRole) string {
	return pick(int(r), []string{"Mệnh", "Huynh Đệ", "Phu Thê", "Tử Tức", "Tài Bạch", "Tật Ách", "Thiên Di", "Nô Bộc", "Quan Lộc", "Điền Trạch", "Phúc Đức", "Phụ Mẫu"})
}

func ElementName(e canon.Element) string {
	return pick(int(e), []string{"", "Kim", "Mộc", "Thủy", "Hỏa", "Thổ"})
}

func LifeStageName(s canon.LifeStage) string {
	return pick(int(s), []string{"Trường Sinh", "Mộc Dục", "Quan Đới", "Lâm Quan", "Đế Vượng", "Suy", "Bệnh", "Tử", "Mộ", "Tuyệt", "Thai", "Dưỡng"})
}

func BureauName(b chart.Bureau) string {
	switch b {
	case chart.BureauWater2:
		return "Thủy nhị cục"
	case chart.BureauWood3:
		return "Mộc tam cục"
	case chart.BureauMetal4:
		return "Kim tứ cục"
	case chart.BureauEarth5:
		return "Thổ ngũ cục"
	case chart.BureauFire6:
		return "Hỏa lục cục"
	default:
		return ""
	}
}

func PolarityName(p canon.Polarity) string {
	if p == canon.Yin {
		return "Âm"
	}
	return "Dương"
}

func DirectionName(forward bool) string {
	if forward {
		return "Thuận"
	}
	return "Nghịch"
}

func GenderName(male bool) string {
	if male {
		return "Nam"
	}
	return "Nữ"
}

func BrightnessName(b canon.Brightness) string {
	switch b {
	case canon.BrightnessMieu:
		return "M"
	case canon.BrightnessVuong:
		return "V"
	case canon.BrightnessDac:
		return "Đ"
	case canon.BrightnessBinh:
		return "B"
	case canon.BrightnessHam:
		return "H"
	default:
		return ""
	}
}

func StarKindName(k canon.StarKind) string {
	switch k {
	case canon.StarMajor:
		return "major"
	case canon.StarAssist:
		return "assist"
	case canon.StarBenefic:
		return "benefic"
	case canon.StarMalefic:
		return "malefic"
	case canon.StarMisc:
		return "misc"
	default:
		return "unknown"
	}
}

func SourcePrefix(l canon.SourceLayer) string {
	switch l {
	case canon.LayerMajorCycle:
		return "Đ."
	case canon.LayerAnnual:
		return "L."
	case canon.LayerMonthly:
		return "M."
	case canon.LayerDaily:
		return "D."
	case canon.LayerHourly:
		return "H."
	default:
		return ""
	}
}

func MarkerKindName(k canon.MarkerKind) string {
	if k == canon.MarkerTriet {
		return "Triệt"
	}
	return "Tuần"
}

func pick(i int, names []string) string {
	if i < 0 || i >= len(names) {
		return ""
	}
	return names[i]
}
