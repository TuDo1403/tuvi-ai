package ansao

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

// tuHoaRow is the four stars a birth-year stem promotes, in Lộc/Quyền/Khoa/Kỵ order.
type tuHoaRow struct {
	loc, quyen, khoa, ky canon.StarID
}

// tuHoaByStem is cohoc's natal Tứ Hóa table, indexed by birth-year stem (Giáp..Quý).
// It was reverse-engineered from the committed oracle fixtures and is locked by
// TestNatalTuHoaDifferential. The historically-disputed rows resolve to cohoc's
// convention: Mậu Khoa = Hữu Bật, Canh Khoa = Thái Âm, Nhâm Khoa = Tả Phụ.
var tuHoaByStem = [canon.StemCount]tuHoaRow{
	{canon.StarLiemTrinh, canon.StarPhaQuan, canon.StarVuKhuc, canon.StarThaiDuong},   // Giáp
	{canon.StarThienCo, canon.StarThienLuong, canon.StarTuVi, canon.StarThaiAm},       // Ất
	{canon.StarThienDong, canon.StarThienCo, canon.StarVanXuong, canon.StarLiemTrinh}, // Bính
	{canon.StarThaiAm, canon.StarThienDong, canon.StarThienCo, canon.StarCuMon},       // Đinh
	{canon.StarThamLang, canon.StarThaiAm, canon.StarHuuBat, canon.StarThienCo},       // Mậu
	{canon.StarVuKhuc, canon.StarThamLang, canon.StarThienLuong, canon.StarVanKhuc},   // Kỷ
	{canon.StarThaiDuong, canon.StarVuKhuc, canon.StarThaiAm, canon.StarThienDong},    // Canh
	{canon.StarCuMon, canon.StarThaiDuong, canon.StarVanKhuc, canon.StarVanXuong},     // Tân
	{canon.StarThienLuong, canon.StarTuVi, canon.StarTaPhu, canon.StarVuKhuc},         // Nhâm
	{canon.StarPhaQuan, canon.StarCuMon, canon.StarThaiAm, canon.StarThamLang},        // Quý
}

// NatalTuHoa returns the four natal Tứ Hóa assignments for a birth-year stem:
// which star carries Hóa Lộc, Quyền, Khoa, and Kỵ, each as a LayerNatal
// TransformBits. The slice is always in Lộc, Quyền, Khoa, Kỵ order.
func NatalTuHoa(yearStem canon.Stem) []chart.StarTransform {
	return tuHoaWithLayer(yearStem, canon.LayerNatal)
}

func tuHoaWithLayer(yearStem canon.Stem, layer canon.SourceLayer) []chart.StarTransform {
	r := tuHoaByStem[yearStem]
	bit := func(t canon.Transform) canon.TransformBits {
		return canon.TransformBits(0).Set(layer, t)
	}
	return []chart.StarTransform{
		{Star: r.loc, Bits: bit(canon.TransformLoc)},
		{Star: r.quyen, Bits: bit(canon.TransformQuyen)},
		{Star: r.khoa, Bits: bit(canon.TransformKhoa)},
		{Star: r.ky, Bits: bit(canon.TransformKy)},
	}
}
