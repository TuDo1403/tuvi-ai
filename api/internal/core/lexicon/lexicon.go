// Package lexicon owns all canon→Vietnamese display text in one place,
// locale-ready. Today only the "vi" locale exists; the Lexicon type is
// table-free because every Vietnamese label is a compile-time constant.
//
// Design notes:
//   - All string values are byte-for-byte identical to board.go's *Name helpers
//     so that the later board migration produces no output diff.
//   - Methods return "" for out-of-range or sentinel inputs, matching board's
//     pick() behavior.
//   - The Star helper delegates to the registry (no embedded map here) so
//     lexicon never diverges from the canonical HanViet anchor names.
package lexicon

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/registry"
)

// Lexicon maps canonical identities to localized display text. The zero value
// is valid and defaults to Vietnamese. Only "vi" exists today.
type Lexicon struct {
	Locale string // "vi" (default)
}

// Vietnamese is the canonical Vietnamese locale instance.
var Vietnamese = Lexicon{Locale: "vi"}

// pick returns names[i], or "" if i is out of range. This is the same
// guard used in board.go to make every out-of-range call safe to call.
func pick(i int, names []string) string {
	if i < 0 || i >= len(names) {
		return ""
	}
	return names[i]
}

// Branch returns the Vietnamese name of an Earthly Branch.
func (Lexicon) Branch(b canon.Branch) string {
	return pick(int(b), []string{
		"Tý", "Sửu", "Dần", "Mão", "Thìn", "Tỵ",
		"Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi",
	})
}

// Stem returns the Vietnamese name of a Heavenly Stem.
func (Lexicon) Stem(s canon.Stem) string {
	return pick(int(s), []string{
		"Giáp", "Ất", "Bính", "Đinh", "Mậu",
		"Kỷ", "Canh", "Tân", "Nhâm", "Quý",
	})
}

// Role returns the Vietnamese name of a palace role (cung).
func (Lexicon) Role(r canon.PalaceRole) string {
	return pick(int(r), []string{
		"Mệnh", "Huynh Đệ", "Phu Thê", "Tử Tức",
		"Tài Bạch", "Tật Ách", "Thiên Di", "Nô Bộc",
		"Quan Lộc", "Điền Trạch", "Phúc Đức", "Phụ Mẫu",
	})
}

// Element returns the Vietnamese name of a Five-Element value.
// ElementUnknown (index 0) returns "" to match board.go's behavior.
func (Lexicon) Element(e canon.Element) string {
	// index 0 = ElementUnknown → ""
	return pick(int(e), []string{"", "Kim", "Mộc", "Thủy", "Hỏa", "Thổ"})
}

// LifeStage returns the Vietnamese name of a vòng Trường Sinh stage.
func (Lexicon) LifeStage(s canon.LifeStage) string {
	return pick(int(s), []string{
		"Trường Sinh", "Mộc Dục", "Quan Đới", "Lâm Quan",
		"Đế Vượng", "Suy", "Bệnh", "Tử",
		"Mộ", "Tuyệt", "Thai", "Dưỡng",
	})
}

// Bureau returns the Vietnamese name of a Cục (element class).
// BureauUnknown returns "".
func (Lexicon) Bureau(b chart.Bureau) string {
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

// Brightness returns the single-character brightness token used by the board.
// BrightnessNone and BrightnessInvalid both return "".
func (Lexicon) Brightness(b canon.Brightness) string {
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

// Polarity returns "Âm" for Yin and "Dương" for Yang.
func (Lexicon) Polarity(p canon.Polarity) string {
	if p == canon.Yin {
		return "Âm"
	}
	return "Dương"
}

// Direction returns "Thuận" for forward (thuận) and "Nghịch" for reverse.
func (Lexicon) Direction(forward bool) string {
	if forward {
		return "Thuận"
	}
	return "Nghịch"
}

// Gender returns "Nam" for male and "Nữ" for female.
func (Lexicon) Gender(male bool) string {
	if male {
		return "Nam"
	}
	return "Nữ"
}

// Marker returns the Vietnamese name of a boundary marker kind.
func (Lexicon) Marker(k canon.MarkerKind) string {
	if k == canon.MarkerTriet {
		return "Triệt"
	}
	return "Tuần"
}

// SourcePrefix returns the abbreviated layer prefix shown before a star name
// on the board. LayerNatal returns "" (no prefix for natal stars).
func (Lexicon) SourcePrefix(l canon.SourceLayer) string {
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
	case canon.LayerMinorCycle:
		return "TH"
	default:
		return ""
	}
}

// Class returns the English FE class token for a star kind.
// This is intentionally English — the board's frontend uses these as CSS
// class tokens, not human-readable labels.
func (Lexicon) Class(k canon.StarKind) string {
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

// Transform returns the Vietnamese name of a Tứ Hóa transformation.
func (Lexicon) Transform(t canon.Transform) string {
	switch t {
	case canon.TransformLoc:
		return "Hóa Lộc"
	case canon.TransformQuyen:
		return "Hóa Quyền"
	case canon.TransformKhoa:
		return "Hóa Khoa"
	case canon.TransformKy:
		return "Hóa Kỵ"
	default:
		return ""
	}
}

// Modifier returns the Vietnamese label for a strength modifier kind.
// ModifierNone and unrecognised values return "".
func (Lexicon) Modifier(k canon.ModifierKind) string {
	switch k {
	case canon.ModifierTuan:
		return "Tuần"
	case canon.ModifierTriet:
		return "Triệt"
	case canon.ModifierHoaKy:
		return "Hóa Kỵ"
	default:
		return ""
	}
}

// Star returns the HanViet anchor name for the star with the given ID from reg.
// Returns "" if the star is not found in the registry.
func (Lexicon) Star(reg registry.StarRegistry, id canon.StarID) string {
	d, ok := reg.Star(id)
	if !ok {
		return ""
	}
	return d.HanViet
}
