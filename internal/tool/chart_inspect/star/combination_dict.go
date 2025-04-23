package star

import (
	"tuvi/internal/tool/chart_inspect/element"
)

func matchElementAndDacDia(_, want []Star, opt any) bool {
	// Try infer `opt` to `element.Element`
	elm, ok := opt.(element.Element)
	if !ok {
		return false
	}

	for _, s := range want {
		if s.Element == elm && s.Status.IsDacDia() {
			return true
		}
	}
	return false
}

func hasAny(a, b []Star, opt any) bool {
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			if a[i].Name == b[j].Name {
				return true
			}
		}
	}

	return false
}

func notHasAny(got, notWant []Star, _ any) bool {
	for i := 0; i < len(got); i++ {
		for j := 0; j < len(notWant); j++ {
			if got[i].Name == notWant[j].Name {
				return false
			}
		}
	}

	return true
}

func contains(a, b []Star, opt any) bool {
	eqCount := 0

	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			if a[i].Name == b[j].Name {
				eqCount++
			}
		}
	}

	return eqCount == len(b)
}

var (
	Combinations = []StarCombination{
		{Name: "Song Lộc Triều Viên", Stars: []Star{LocTon, HoaLoc}, Methods: []CombineMethod{Trine}},
		{Name: "Tả Phù Hữu Bật", Stars: []Star{TaPhu, HuuBat}, Methods: []CombineMethod{Conjunction, Trine}},
		// TODO: Recheck Lộc Mã Giao Trì
		{Name: "Lộc Mã Giao Trì", Stars: []Star{LocTon, ThienMa}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{LocTon}},
		{Name: "Cô Thần Quả Tú", Stars: []Star{CoThan, QuaTu}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{CoThan, QuaTu}, EvaluateFn: hasAny},
		{Name: "Ân Quang Thiên Quý", Stars: []Star{AnQuang, ThienQuy}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{AnQuang, ThienQuy}, EvaluateFn: hasAny},
		{Name: "Tam Thai Bát Tọa", Stars: []Star{TamThai, BatToa}, Methods: []CombineMethod{Trine, Conjunction}, EvalStars: []Star{TamThai, BatToa}, EvaluateFn: hasAny},

		{Name: "VCD Sát Tinh Đắc Địa hợp hành với mệnh", Stars: []Star{DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, DiaKhong}, EvaluateFn: matchElementAndDacDia},
		{Name: "Thiên phủ song hao", Stars: []Star{ThienPhu, TieuHao}, Methods: []CombineMethod{Opposition, Trine, Conjunction}, EvalStars: []Star{ThienPhu}},
		{Name: "Thiên phủ song hao", Stars: []Star{ThienPhu, DaiHao}, Methods: []CombineMethod{Conjunction, Trine, Opposition}, EvalStars: []Star{ThienPhu}},
		{Name: "VCD Sát Tinh Đắc Địa hợp hành với mệnh", Stars: []Star{DiaKiep, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, DiaKiep}, EvaluateFn: matchElementAndDacDia},
		{Name: "VCD Sát Tinh Đắc Địa hợp hành với mệnh", Stars: []Star{KinhDuong, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, KinhDuong}, EvaluateFn: matchElementAndDacDia},
		{Name: "VCD Sát Tinh Đắc Địa hợp hành với mệnh", Stars: []Star{DaLa, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, DaLa}, EvaluateFn: matchElementAndDacDia},
		{Name: "VCD Sát Tinh Đắc Địa hợp hành với mệnh", Stars: []Star{LinhTinh, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, LinhTinh}, EvaluateFn: matchElementAndDacDia},
		{Name: "VCD Sát Tinh Đắc Địa hợp hành với mệnh", Stars: []Star{HoaTinh, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, HoaTinh}, EvaluateFn: matchElementAndDacDia},
		{Name: "VCD Đắc Nhị Không", Stars: []Star{Tuan, DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},
		{Name: "VCD Đắc Nhị Không", Stars: []Star{ThienKhong, DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},
		{Name: "VCD Đắc Nhị Không", Stars: []Star{ThienKhong, Tuan, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},

		{Name: "Song Hỉ Lâm Môn", Stars: []Star{HiThan, ThienHi}, Methods: []CombineMethod{Trine}},
		{Name: "Tang Môn Ngộ Hỏa", Stars: []Star{TangMon, HoaTinh}, Methods: []CombineMethod{Trine}, EvalStars: []Star{TangMon}},

		{Name: "Đào Hoa Ngộ Thiên Không", Stars: []Star{DaoHoa, ThienKhong}, Methods: []CombineMethod{Conjunction}},
		{Name: "Đào Hồng Hỉ", Stars: []Star{DaoHoa, HongLoan, ThienHi}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Kình Quyền Kỵ", Stars: []Star{KinhDuong, HoaQuyen, HoaKy}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Tam Hóa Liên Châu", Stars: []Star{HoaLoc, HoaQuyen, HoaKhoa}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Linh Xương Đà Vũ", Stars: []Star{LinhTinh, VanXuong, DaLa, VuKhuc}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Hỏa Linh Hình Việt", Stars: []Star{HoaTinh, LinhTinh, ThienHinh, ThienViet}, Methods: []CombineMethod{Conjunction, Trine}},

		{Name: "VCD Đắc Tam Không", Stars: []Star{Vcd, ThienKhong, DiaKhong, Tuan}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},
		{Name: "Tứ Đức", Stars: []Star{PhucDuc, ThienDuc, NguyetDuc}, Methods: []CombineMethod{Trine}},
		{Name: "Binh Hình Tướng Ấn", Stars: []Star{PhucBinh, ThienHinh, TuongQuan, QuocAn}, Methods: []CombineMethod{Conjunction, Trine}},

		{Name: "Phá Không Kiếp", Stars: []Star{PhaQuan, DiaKhong, DiaKhong}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{PhaQuan}},
		{Name: "Tham Linh Hỏa", Stars: []Star{ThamLang, HoaTinh, LinhTinh}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{ThamLang}},

		// Conjunction Only
		{Name: "Tham Đà", Stars: []Star{ThamLang, DaLa}, Methods: []CombineMethod{Conjunction}},
		{Name: "Khúc Xương Ngộ Kỵ", Stars: []Star{VanKhuc, HoaKy}, Methods: []CombineMethod{Conjunction}},
		{Name: "Khúc Xương Ngộ Kỵ", Stars: []Star{VanXuong, HoaKy}, Methods: []CombineMethod{Conjunction}},

		{Name: "Tử Vi Gặp Triệt", Stars: []Star{TuVi, Triet}, Methods: []CombineMethod{Conjunction}},

		{Name: "Tướng Triệt", Stars: []Star{TuongQuan, Triet}, Methods: []CombineMethod{Conjunction}},
		{Name: "Tướng Triệt", Stars: []Star{ThienTuong, Triet}, Methods: []CombineMethod{Conjunction}},

		{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, Tuan}, Methods: []CombineMethod{Conjunction}},
		{Name: "Mã Ngộ Lâm Quan", Stars: []Star{ThienMa, LamQuan}, Methods: []CombineMethod{Conjunction}},

		{Name: "Phủ Phùng Không Xứ", Stars: []Star{ThienPhu, Tuan}, Methods: []CombineMethod{Conjunction}},
		{Name: "Phủ Phùng Không Xứ", Stars: []Star{ThienPhu, DiaKhong}, Methods: []CombineMethod{Conjunction}},
		{Name: "Phủ Phùng Không Xứ", Stars: []Star{ThienPhu, ThienKhong}, Methods: []CombineMethod{Conjunction}},

		{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, DiaKhong}, Methods: []CombineMethod{Conjunction}},
		{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, Tuan}, Methods: []CombineMethod{Conjunction}},
		{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, ThienKhong}, Methods: []CombineMethod{Conjunction}},
		{Name: "Mã Ngộ Trường Sinh", Stars: []Star{ThienMa, TruongSinh}, Methods: []CombineMethod{Conjunction}},
		{Name: "Mã Khốc Khách", Stars: []Star{ThienMa, ThienKhoc, DieuKhach}, Methods: []CombineMethod{Conjunction}},

		{Name: "Tứ linh cái long hổ phượng", Stars: []Star{ThanhLong, HoaCai, LongTri, PhuongCac}, Methods: []CombineMethod{Conjunction, Trine}},

		{Name: "Thai Phục Vượng Tướng", Stars: []Star{Thai, PhucBinh, DeVuong, ThienTuong}, Methods: []CombineMethod{Opposition}},
		{Name: "Thai Phục Vượng Tướng", Stars: []Star{Thai, PhucBinh, DeVuong, TuongQuan}, Methods: []CombineMethod{Opposition}},
		{Name: "Hồng Không Cô Quả", Stars: []Star{HongLoan, ThienKhong, CoThan, QuaTu}, Methods: []CombineMethod{Opposition, Trine}},

		{Name: "Cơ Cự Đồng", Stars: []Star{ThienCo, CuMon, ThienDong}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
		{Name: "Cự Nhật", Stars: []Star{CuMon, ThaiDuong}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
		{Name: "Sát Phá Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang}, Methods: []CombineMethod{Trine}, EvalStars: []Star{VuKhuc, LiemTrinh, TuVi}, EvaluateFn: notHasAny, CombinationType: MainCombination},
		{Name: "Đào Hồng Sát Phá Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang, DaoHoa}, Methods: []CombineMethod{Trine}, EvalStars: []Star{VuKhuc, LiemTrinh, TuVi}, EvaluateFn: notHasAny, CombinationType: MainCombination},
		{Name: "Sát Phá Liêm Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang, LiemTrinh}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
		{Name: "Đào Hồng Sát Phá Liêm Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang, LiemTrinh, DaoHoa}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
		{Name: "Phủ Tướng Triều Viên", Stars: []Star{ThienTuong, ThienPhu}, Methods: []CombineMethod{Trine}, EvalStars: []Star{TuVi, VuKhuc, LiemTrinh}, EvaluateFn: notHasAny, CombinationType: MainCombination},
		{Name: "Âm Dương Lương", Stars: []Star{ThaiDuong, ThaiAm, ThienLuong}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
		{Name: "Tử Phủ Vũ Tướng", Stars: []Star{TuVi, ThienPhu, VuKhuc, ThienTuong}, Methods: []CombineMethod{Trine, Conjunction}, CombinationType: MainCombination},
		{Name: "Cơ Nguyệt Đồng Lương", Stars: []Star{ThienCo, ThaiAm, ThienDong, ThienLuong}, Methods: []CombineMethod{Trine, Conjunction}, CombinationType: MainCombination},

		{Name: "Lộc Tồn", Stars: []Star{LocTon}, Methods: []CombineMethod{Trine}, CombinationType: LocTonCircle},
		{Name: "Thái Tuế", Stars: []Star{ThaiTue, BachHo, QuanPhu_}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},
		{Name: "Âm Long Trực", Stars: []Star{ThieuAm, LongDuc, TrucPhu}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},
		{Name: "Đào Không Sát", Stars: []Star{DaoHoa, ThienKhong, KiepSat}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},
		{Name: "Tang Tuế Điếu", Stars: []Star{TangMon, ThaiTue, DieuKhach}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},

		{Name: "Sinh Vượng Mộ", Stars: []Star{TruongSinh, DeVuong, Mo}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
		{Name: "Mộc Suy Tuyệt", Stars: []Star{MocDuc, Suy, Tuyet}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
		{Name: "Thai Đới Bệnh", Stars: []Star{Thai, QuanDoi, Benh}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
		{Name: "Lâm Dưỡng Tử", Stars: []Star{LamQuan, Duong, Tu}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
	}
)
