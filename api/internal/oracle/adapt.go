package oracle

import (
	"fmt"
	"strings"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/registry"
)

// OraclePlacement is one star cohoc placed on a seat.
type OraclePlacement struct {
	Star       canon.StarID
	Brightness canon.Brightness
	Layer      canon.SourceLayer // Natal, or Annual for "L."-prefixed flowing stars
	RawName    string            // original cohoc name (for unknown-star reporting)
	Known      bool              // resolved to a StarID in our registry
}

// OracleSeat is the comparable form of one palace.
type OracleSeat struct {
	Branch          canon.Branch
	Role            canon.PalaceRole
	LifeStage       canon.LifeStage
	MajorStartAge   uint8
	MajorCycleLabel string
	MinorCycleLabel string
	MonthlyPeriod   uint8
	Tuan, Triet     bool
	LuuTuan         bool
	LuuTriet        bool
	Placements      []OraclePlacement
}

// OracleChart is cohoc's chart in our canonical vocabulary (palace stems are NOT
// extracted — cohoc's CanCung uses an opaque encoding; we derive stems ourselves).
type OracleChart struct {
	Polarity   canon.Polarity
	Male       bool
	Bureau     chart.Bureau
	YearStem   canon.Stem
	YearBranch canon.Branch
	MenhBranch canon.Branch
	Age        int
	Roles      map[canon.PalaceRole]canon.Branch
	Seats      [12]OracleSeat // indexed by canon.Branch
}

// SeatAt returns the seat at a branch.
func (o *OracleChart) SeatAt(b canon.Branch) OracleSeat { return o.Seats[b] }

func (o *OracleChart) ActiveMajorPalace() (canon.Branch, bool) {
	for _, seat := range o.Seats {
		if strings.TrimSpace(seat.MajorCycleLabel) == "ĐV. Mệnh" {
			return seat.Branch, true
		}
	}
	return 0, false
}

func (o *OracleChart) ActiveMinorPalace() (canon.Branch, bool) {
	for _, seat := range o.Seats {
		if strings.TrimSpace(seat.MinorCycleLabel) == "TV. Mệnh" {
			return seat.Branch, true
		}
	}
	return 0, false
}

func (o *OracleChart) ActiveMonthlyPalace(month int) (canon.Branch, bool) {
	for _, seat := range o.Seats {
		if int(seat.MonthlyPeriod) == month {
			return seat.Branch, true
		}
	}
	return 0, false
}

var reg = registry.ClassicVN()

func chiCungToBranch(chiCung int) canon.Branch { return canon.Branch((chiCung + 8) % 12) }

func adaptStars(raws []RawStar, dst *[]OraclePlacement) {
	for _, rs := range raws {
		layer := canon.LayerNatal
		name := rs.Name
		if strings.HasPrefix(name, "L.") {
			layer = canon.LayerAnnual
			name = strings.TrimPrefix(name, "L.")
		}
		id, known := reg.ByHanViet(name)
		*dst = append(*dst, OraclePlacement{
			Star:       id,
			Brightness: brightnessByStatus[rs.Status],
			Layer:      layer,
			RawName:    rs.Name,
			Known:      known,
		})
	}
}

// Adapt converts a cohoc RawChart into the canonical comparable form.
func Adapt(rc RawChart) (OracleChart, error) {
	oc := OracleChart{Roles: make(map[canon.PalaceRole]canon.Branch, 12)}

	pol, male, ok := polarityGender(rc.Info.AmDuong)
	if !ok {
		return oc, fmt.Errorf("bad AmDuong %q", rc.Info.AmDuong)
	}
	oc.Polarity, oc.Male = pol, male
	oc.Age = rc.Info.Tuoi

	bu, ok := bureauByCuc2[rc.Info.Cuc2]
	if !ok {
		return oc, fmt.Errorf("bad Cuc2 %d", rc.Info.Cuc2)
	}
	oc.Bureau = bu

	parts := strings.Fields(rc.Info.Nam)
	if len(parts) != 2 {
		return oc, fmt.Errorf("bad year can-chi %q", rc.Info.Nam)
	}
	st, ok1 := stemByName[parts[0]]
	br, ok2 := branchByName[parts[1]]
	if !ok1 || !ok2 {
		return oc, fmt.Errorf("unknown year can-chi %q", rc.Info.Nam)
	}
	oc.YearStem, oc.YearBranch = st, br
	oc.MenhBranch = chiCungToBranch(rc.Info.VTMenh)

	if len(rc.Palaces) != 12 {
		return oc, fmt.Errorf("want 12 palaces, got %d", len(rc.Palaces))
	}
	for _, p := range rc.Palaces {
		b := chiCungToBranch(p.ChiCung)
		role, ok := roleByName[p.Name]
		if !ok {
			return oc, fmt.Errorf("unknown palace %q", p.Name)
		}
		ls, ok := lifeStageByName[p.TrangSinh]
		if !ok {
			return oc, fmt.Errorf("unknown life stage %q", p.TrangSinh)
		}
		seat := OracleSeat{
			Branch: b, Role: role, LifeStage: ls,
			MajorStartAge:   uint8(p.SoCuc),
			MajorCycleLabel: p.LuuDaiHanTen,
			MinorCycleLabel: p.LuuTieuHanTen,
			MonthlyPeriod:   uint8(p.ThangHan),
			Tuan:            p.Tuan == 1, Triet: p.Triet == 1,
			LuuTuan: p.LuuTuan == 1, LuuTriet: p.LuuTriet == 1,
		}
		adaptStars(p.ChinhTinh, &seat.Placements)
		adaptStars(p.Saotot, &seat.Placements)
		adaptStars(p.Saoxau, &seat.Placements)
		oc.Seats[b] = seat
		oc.Roles[role] = b
	}
	return oc, nil
}
