// Package registry holds star-intrinsic metadata (StarDef): kind, element,
// placement family, display order, and the Hán-Việt anchor name. It is pure
// data — convention-specific facts like brightness live in package convention.
package registry

import "tuvi/internal/core/canon"

// StarFamily groups stars that are placed together by the an-sao engine.
type StarFamily uint8

const (
	FamilyNone StarFamily = iota
	FamilyTuViGroup
	FamilyThienPhuGroup
)

// StarDef is the intrinsic definition of a star (independent of any chart or
// convention). Brightness is NOT here — it is convention-scoped.
type StarDef struct {
	ID           canon.StarID
	Kind         canon.StarKind
	Element      canon.Element
	Family       StarFamily
	DefaultOrder uint16 // display order seed within a seat (chính tinh sort first)
	HanViet      string // anchor name; the lexicon localizes from this
}

// StarRegistry is an immutable lookup over a set of StarDefs.
type StarRegistry struct {
	byID      map[canon.StarID]StarDef
	byHanViet map[string]canon.StarID
}

// Star returns the definition for id.
func (r StarRegistry) Star(id canon.StarID) (StarDef, bool) {
	d, ok := r.byID[id]
	return d, ok
}

// ByHanViet returns the StarID for a Hán-Việt name (the cohoc/knowledge bridge).
func (r StarRegistry) ByHanViet(name string) (canon.StarID, bool) {
	id, ok := r.byHanViet[name]
	return id, ok
}

// Len is the number of stars in the registry.
func (r StarRegistry) Len() int { return len(r.byID) }

func newRegistry(defs []StarDef) StarRegistry {
	r := StarRegistry{
		byID:      make(map[canon.StarID]StarDef, len(defs)),
		byHanViet: make(map[string]canon.StarID, len(defs)),
	}
	for _, d := range defs {
		if _, dup := r.byID[d.ID]; dup {
			panic("registry: duplicate StarID")
		}
		r.byID[d.ID] = d
		if _, dup := r.byHanViet[d.HanViet]; dup {
			panic("registry: duplicate HanViet name")
		}
		r.byHanViet[d.HanViet] = d.ID
	}
	return r
}

// ClassicVN returns the registry seeded with the 14 chính tinh (M1c-2 extends it).
func ClassicVN() StarRegistry {
	return newRegistry(chinhTinh)
}

// chinhTinh — the 14 main stars, in placement-family order. Element/HanViet are
// transcribed from the prior internal/tool/chart/data.go catalog.
var chinhTinh = []StarDef{
	{canon.StarTuVi, canon.StarMajor, canon.ElementEarth, FamilyTuViGroup, 1, "Tử vi"},
	{canon.StarThienCo, canon.StarMajor, canon.ElementWood, FamilyTuViGroup, 2, "Thiên cơ"},
	{canon.StarThaiDuong, canon.StarMajor, canon.ElementFire, FamilyTuViGroup, 3, "Thái dương"},
	{canon.StarVuKhuc, canon.StarMajor, canon.ElementMetal, FamilyTuViGroup, 4, "Vũ khúc"},
	{canon.StarThienDong, canon.StarMajor, canon.ElementWater, FamilyTuViGroup, 5, "Thiên đồng"},
	{canon.StarLiemTrinh, canon.StarMajor, canon.ElementFire, FamilyTuViGroup, 6, "Liêm trinh"},
	{canon.StarThienPhu, canon.StarMajor, canon.ElementEarth, FamilyThienPhuGroup, 7, "Thiên phủ"},
	{canon.StarThaiAm, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 8, "Thái âm"},
	{canon.StarThamLang, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 9, "Tham lang"},
	{canon.StarCuMon, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 10, "Cự môn"},
	{canon.StarThienTuong, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 11, "Thiên tướng"},
	{canon.StarThienLuong, canon.StarMajor, canon.ElementWood, FamilyThienPhuGroup, 12, "Thiên lương"},
	{canon.StarThatSat, canon.StarMajor, canon.ElementMetal, FamilyThienPhuGroup, 13, "Thất sát"},
	{canon.StarPhaQuan, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 14, "Phá quân"},
}
