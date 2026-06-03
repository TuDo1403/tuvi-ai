package ansao

import (
	"crypto/sha256"
	"fmt"

	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

const engineVersion = "m1d4-tuan-triet"

// SubjectFromSolar builds a Subject from a Gregorian birth (converting to VN lunar).
// minute is accepted for a future giờ-Tý edge (23:30 vs 00:30) but is not yet used —
// HourBranch resolution is currently hour-granular only.
func SubjectFromSolar(day, month, year, hour, minute int, male bool) chart.Subject {
	ld := calendar.SolarToLunar(day, month, year)
	st, br := calendar.YearStemBranch(ld.Year)
	return chart.Subject{
		Year:     ld.Year,
		LunarDay: uint8(ld.Day), LunarMonth: uint8(ld.Month), LeapMonth: ld.Leap,
		YearStem: st, YearBranch: br, HourBranch: calendar.HourBranch(hour), Male: male,
	}
}

// SubjectFromLunar builds a Subject from a lunar birth directly.
func SubjectFromLunar(lunarDay, lunarMonth, lunarYear int, leap bool, hour int, male bool) chart.Subject {
	st, br := calendar.YearStemBranch(lunarYear)
	return chart.Subject{
		Year:     lunarYear,
		LunarDay: uint8(lunarDay), LunarMonth: uint8(lunarMonth), LeapMonth: leap,
		YearStem: st, YearBranch: br, HourBranch: calendar.HourBranch(hour), Male: male,
	}
}

// Build runs the current natal pipeline: frame, chính tinh, natal phụ tinh, natal Tứ Hóa,
// vòng Tràng Sinh, and Tuần/Triệt markers.
//
// It currently always returns a nil error; the error return is reserved for future
// input validation (e.g. out-of-range LunarMonth), so callers should still check it.
func Build(s chart.Subject, conv convention.Convention) (*chart.NatalChart, error) {
	nc := &chart.NatalChart{Subject: s, Convention: conv.ID}
	nc.Meta.Polarity = PolarityOf(s.YearStem)
	nc.Meta.Forward = Forward(nc.Meta.Polarity, s.Male)

	menh := MenhBranch(int(s.LunarMonth), s.HourBranch)
	than := ThanBranch(int(s.LunarMonth), s.HourBranch)
	nc.BodyAt = than

	for i := 0; i < canon.BranchCount; i++ {
		b := canon.Branch(i)
		st := PalaceStem(s.YearStem, b)
		nc.Seats[b] = chart.Seat{
			Branch:     b,
			Stem:       st,
			Element:    chart.NapAmElement(st, b),
			IsBodySeat: b == than,
		}
	}
	for k := 0; k < canon.RoleCount; k++ {
		b := menh.Add(k)
		role := roleOrder[k]
		nc.Seats[b].Role = role
		nc.RoleAt[role] = b
	}

	nc.Meta.Bureau = chart.BureauFromElement(chart.NapAmElement(nc.Seats[menh].Stem, menh))
	cuc := chart.BureauNumber(nc.Meta.Bureau)
	trangSinh := PlaceTrangSinh(nc.Meta.Bureau, nc.Meta.Forward)
	for i := 0; i < canon.BranchCount; i++ {
		b := canon.Branch(i)
		var steps int
		if nc.Meta.Forward {
			steps = (int(b) - int(menh) + canon.BranchCount) % canon.BranchCount
		} else {
			steps = (int(menh) - int(b) + canon.BranchCount) % canon.BranchCount
		}
		nc.Seats[b].MajorStartAge = uint8(cuc + 10*steps)
		nc.Seats[b].LifeStage = trangSinh[b]
	}

	// chính tinh — reuses cuc (BureauNumber already computed above for đại-hạn)
	tuvi := TuViPosition(cuc, int(s.LunarDay))
	placements := PlaceChinhTinh(tuvi)
	placements = append(placements, PlaceLocTonRing(s.YearStem, nc.Meta.Forward)...)
	placements = append(placements, PlaceThaiTueRing(s.YearBranch)...)
	placements = append(placements, PlaceBoundaryRoleStars(nc.RoleAt)...)
	placements = append(placements, PlaceHourStars(s.HourBranch)...)
	placements = append(placements, PlaceMonthStars(int(s.LunarMonth))...)
	placements = append(placements, PlaceStemStars(s.YearStem)...)
	placements = append(placements, PlaceYearBranchStars(s.YearBranch)...)
	placements = append(placements, PlaceDayStars(int(s.LunarDay), int(s.LunarMonth), s.HourBranch)...)
	placements = append(placements, PlaceDauQuan(s.YearBranch, int(s.LunarMonth), s.HourBranch))
	placements = append(placements, PlaceSecondaryAnchorStars(s.YearBranch, s.HourBranch)...)
	placements = append(placements, PlaceMenhThanYearStars(menh, than, s.YearBranch)...)
	placements = append(placements, PlaceFireBellStars(s.YearBranch, nc.Meta.Forward, s.HourBranch)...)
	nc.Placements, nc.BySeat = chart.IndexBySeat(placements)

	// Natal Tứ Hóa: the birth-year stem promotes four stars to Hóa Lộc/Quyền/Khoa/Kỵ.
	// Stored as chart-level transform facts (not on Placement) — see chart.StarTransform.
	nc.Transforms = NatalTuHoa(s.YearStem)

	// Tuần/Triệt void markers — a boundary effect over two adjacent seats.
	nc.Markers = PlaceMarkers(s.YearStem, s.YearBranch)

	// Deterministic fingerprint of (engine version, subject, convention). Uses %+v on
	// Subject — stable within a release and intentionally breaks on any Subject struct
	// change, so stale cached charts are detected.
	nc.BuildHash = sha256.Sum256([]byte(fmt.Sprintf("%s|%+v|%s", engineVersion, s, conv.ID)))
	return nc, nil
}
