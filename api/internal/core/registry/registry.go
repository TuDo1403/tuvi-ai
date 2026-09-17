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

// All returns every StarDef in the registry in arbitrary order.
// Use this when you need to iterate the full catalog (e.g. for completeness tests).
func (r StarRegistry) All() []StarDef {
	out := make([]StarDef, 0, len(r.byID))
	for _, d := range r.byID {
		out = append(out, d)
	}
	return out
}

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

// ClassicVN returns the registry seeded with the 14 chính tinh, 55 phụ tinh,
// and 24 gap stars (vòng Bác Sĩ + boundary stars).
func ClassicVN() StarRegistry {
	defs := make([]StarDef, 0, len(chinhTinh)+len(phuTinh)+len(phuTinh2))
	defs = append(defs, chinhTinh...)
	defs = append(defs, phuTinh...)
	defs = append(defs, phuTinh2...)
	return newRegistry(defs)
}

// phuTinh — the 55 phụ/cát/sát/tạp tinh, transcribed from
// internal/tool/chart/data.go. DefaultOrder starts at 100 so phụ tinh always
// sort after chính tinh within a seat. Kind is coarse per the M1c-2 plan;
// fine curation is deferred.
var phuTinh = []StarDef{
	// Lục sát (six harmful stars) — all Malefic
	{canon.StarKinhDuong, canon.StarMalefic, canon.ElementMetal, FamilyNone, 100, "Kình dương"},
	{canon.StarDaLa, canon.StarMalefic, canon.ElementMetal, FamilyNone, 101, "Đà la"},
	{canon.StarDiaKhong, canon.StarMalefic, canon.ElementFire, FamilyNone, 102, "Địa không"},
	{canon.StarDiaKiep, canon.StarMalefic, canon.ElementFire, FamilyNone, 103, "Địa kiếp"},
	{canon.StarHoaTinh, canon.StarMalefic, canon.ElementFire, FamilyNone, 104, "Hỏa tinh"},
	{canon.StarLinhTinh, canon.StarMalefic, canon.ElementFire, FamilyNone, 105, "Linh tinh"},

	// Phụ/cát tinh (support stars)
	{canon.StarVanXuong, canon.StarBenefic, canon.ElementMetal, FamilyNone, 106, "Văn xương"},
	{canon.StarVanKhuc, canon.StarBenefic, canon.ElementWater, FamilyNone, 107, "Văn khúc"},
	{canon.StarThienKhoi, canon.StarBenefic, canon.ElementFire, FamilyNone, 108, "Thiên khôi"},
	{canon.StarThienViet, canon.StarBenefic, canon.ElementFire, FamilyNone, 109, "Thiên việt"},
	{canon.StarTaPhu, canon.StarBenefic, canon.ElementEarth, FamilyNone, 110, "Tả phù"},
	{canon.StarHuuBat, canon.StarBenefic, canon.ElementWater, FamilyNone, 111, "Hữu bật"},
	{canon.StarLocTon, canon.StarBenefic, canon.ElementEarth, FamilyNone, 112, "Lộc tồn"},
	{canon.StarThienMa, canon.StarAssist, canon.ElementFire, FamilyNone, 113, "Thiên mã"},
	{canon.StarThienKhong, canon.StarMalefic, canon.ElementFire, FamilyNone, 114, "Thiên không"},
	{canon.StarCoThan, canon.StarMalefic, canon.ElementEarth, FamilyNone, 115, "Cô thần"},
	{canon.StarQuaTu, canon.StarMalefic, canon.ElementEarth, FamilyNone, 116, "Quả tú"},
	{canon.StarAnQuang, canon.StarBenefic, canon.ElementWood, FamilyNone, 117, "Ân quang"},
	{canon.StarThienQuy, canon.StarBenefic, canon.ElementEarth, FamilyNone, 118, "Thiên quý"},
	{canon.StarTamThai, canon.StarBenefic, canon.ElementWater, FamilyNone, 119, "Tam thai"},
	{canon.StarBatToa, canon.StarBenefic, canon.ElementWood, FamilyNone, 120, "Bát tọa"},
	{canon.StarTieuHao, canon.StarMalefic, canon.ElementFire, FamilyNone, 121, "Tiểu hao"},
	{canon.StarDaiHao, canon.StarMalefic, canon.ElementFire, FamilyNone, 122, "Đại hao"},

	// Tạp/niên tinh (additional and yearly-cycle stars)
	{canon.StarTuongQuan, canon.StarAssist, canon.ElementWood, FamilyNone, 123, "Tướng quân"},
	{canon.StarPhucBinh, canon.StarAssist, canon.ElementWater, FamilyNone, 124, "Phục binh"},
	{canon.StarThienHinh, canon.StarMalefic, canon.ElementWood, FamilyNone, 125, "Thiên hình"},
	{canon.StarQuocAn, canon.StarBenefic, canon.ElementMetal, FamilyNone, 126, "Quốc ấn"},
	{canon.StarDaoHoa, canon.StarAssist, canon.ElementWood, FamilyNone, 127, "Đào hoa"},
	{canon.StarHongLoan, canon.StarBenefic, canon.ElementWater, FamilyNone, 128, "Hồng loan"},
	{canon.StarThienHi, canon.StarBenefic, canon.ElementWater, FamilyNone, 129, "Thiên hỉ"},
	{canon.StarTangMon, canon.StarMalefic, canon.ElementWood, FamilyNone, 130, "Tang môn"},
	{canon.StarThienKhoc, canon.StarMalefic, canon.ElementWater, FamilyNone, 131, "Thiên khốc"},
	{canon.StarDieuKhach, canon.StarMalefic, canon.ElementWater, FamilyNone, 132, "Điếu khách"},
	{canon.StarTuePha, canon.StarMalefic, canon.ElementFire, FamilyNone, 133, "Tuế phá"},
	{canon.StarThienRieu, canon.StarMalefic, canon.ElementWater, FamilyNone, 134, "Thiên riêu"},
	{canon.StarThienY, canon.StarAssist, canon.ElementWater, FamilyNone, 135, "Thiên y"},
	{canon.StarThienHu, canon.StarMalefic, canon.ElementWater, FamilyNone, 136, "Thiên hư"},
	{canon.StarPhongCao, canon.StarAssist, canon.ElementEarth, FamilyNone, 137, "Phong cáo"},
	{canon.StarThaiPhu, canon.StarAssist, canon.ElementMetal, FamilyNone, 138, "Thai phụ"},
	{canon.StarThanhLong, canon.StarBenefic, canon.ElementWood, FamilyNone, 139, "Thanh long"},
	{canon.StarHoaCai, canon.StarAssist, canon.ElementWater, FamilyNone, 140, "Hoa cái"},
	{canon.StarLongTri, canon.StarBenefic, canon.ElementWater, FamilyNone, 141, "Long trì"},
	{canon.StarPhuongCac, canon.StarBenefic, canon.ElementFire, FamilyNone, 142, "Phượng các"},
	{canon.StarThaiTue, canon.StarAssist, canon.ElementEarth, FamilyNone, 143, "Thái tuế"},
	{canon.StarBachHo, canon.StarMalefic, canon.ElementMetal, FamilyNone, 144, "Bạch hổ"},
	{canon.StarQuanPhu, canon.StarAssist, canon.ElementEarth, FamilyNone, 145, "Quan phù"},
	{canon.StarThieuAm, canon.StarAssist, canon.ElementMetal, FamilyNone, 146, "Thiếu âm"},
	{canon.StarLongDuc, canon.StarBenefic, canon.ElementWater, FamilyNone, 147, "Long đức"},
	{canon.StarTrucPhu, canon.StarAssist, canon.ElementFire, FamilyNone, 148, "Trực phù"},
	{canon.StarKiepSat, canon.StarMalefic, canon.ElementMetal, FamilyNone, 149, "Kiếp sát"},
	{canon.StarPhucDuc, canon.StarBenefic, canon.ElementWood, FamilyNone, 150, "Phúc đức"},
	{canon.StarThienDuc, canon.StarBenefic, canon.ElementWood, FamilyNone, 151, "Thiên đức"},
	{canon.StarNguyetDuc, canon.StarBenefic, canon.ElementWater, FamilyNone, 152, "Nguyệt đức"},
	{canon.StarThienQuan, canon.StarBenefic, canon.ElementFire, FamilyNone, 153, "Thiên quan"},
	{canon.StarThienPhuc, canon.StarBenefic, canon.ElementEarth, FamilyNone, 154, "Thiên phúc"},
}

// phuTinh2 — 24 gap stars: vòng Bác Sĩ members not yet in phuTinh, plus
// boundary/solitary stars. Element is ElementUnknown (nạp-âm not yet sourced —
// honest, refinable; does not affect placement). DefaultOrder starts at 200.
// Clear malefics receive StarMalefic; the rest default to StarAssist.
var phuTinh2 = []StarDef{
	// vòng Bác Sĩ — 7 members missing from phuTinh
	{canon.StarBacSi, canon.StarAssist, canon.ElementUnknown, FamilyNone, 200, "Bác sĩ"},
	{canon.StarLucSi, canon.StarAssist, canon.ElementUnknown, FamilyNone, 201, "Lực sĩ"},
	{canon.StarTauThu, canon.StarAssist, canon.ElementUnknown, FamilyNone, 202, "Tấu thư"},
	{canon.StarPhiLiem, canon.StarAssist, canon.ElementUnknown, FamilyNone, 203, "Phi liêm"},
	{canon.StarHiThan, canon.StarAssist, canon.ElementUnknown, FamilyNone, 204, "Hỉ thần"},
	{canon.StarBenhPhu, canon.StarMalefic, canon.ElementUnknown, FamilyNone, 205, "Bệnh phù"},
	{canon.StarQuanPhuOffice, canon.StarMalefic, canon.ElementUnknown, FamilyNone, 206, "Quan phủ"},

	// boundary / solitary stars
	{canon.StarThienSu, canon.StarMalefic, canon.ElementUnknown, FamilyNone, 207, "Thiên sứ"},
	{canon.StarThienThuong, canon.StarMalefic, canon.ElementUnknown, FamilyNone, 208, "Thiên thương"},
	{canon.StarThienTho, canon.StarAssist, canon.ElementUnknown, FamilyNone, 209, "Thiên thọ"},
	{canon.StarThienTru, canon.StarAssist, canon.ElementUnknown, FamilyNone, 210, "Thiên trù"},
	{canon.StarThienTai, canon.StarAssist, canon.ElementUnknown, FamilyNone, 211, "Thiên tài"},
	{canon.StarThienLa, canon.StarMalefic, canon.ElementUnknown, FamilyNone, 212, "Thiên la"},
	{canon.StarDiaVong, canon.StarMalefic, canon.ElementUnknown, FamilyNone, 213, "Địa võng"},
	{canon.StarThienGiai, canon.StarAssist, canon.ElementUnknown, FamilyNone, 214, "Thiên giải"},
	{canon.StarDiaGiai, canon.StarAssist, canon.ElementUnknown, FamilyNone, 215, "Địa giải"},
	{canon.StarGiaiThan, canon.StarAssist, canon.ElementUnknown, FamilyNone, 216, "Giải thần"},
	{canon.StarLuuHa, canon.StarAssist, canon.ElementUnknown, FamilyNone, 217, "Lưu hà"},
	{canon.StarPhaToai, canon.StarMalefic, canon.ElementUnknown, FamilyNone, 218, "Phá toái"},
	{canon.StarDauQuan, canon.StarAssist, canon.ElementUnknown, FamilyNone, 219, "Đẩu quân"},
	{canon.StarTuPhu, canon.StarAssist, canon.ElementUnknown, FamilyNone, 220, "Tử phù"},
	{canon.StarThieuDuong, canon.StarAssist, canon.ElementUnknown, FamilyNone, 221, "Thiếu dương"},
	{canon.StarDuongPhu, canon.StarAssist, canon.ElementUnknown, FamilyNone, 222, "Đường phù"},
	{canon.StarVanTinh, canon.StarAssist, canon.ElementUnknown, FamilyNone, 223, "Văn tinh"},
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
