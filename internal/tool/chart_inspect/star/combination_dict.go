package star

var (
	Combinations = []StarCombination{
		{Name: "Song Lộc Triều Viên", Stars: []Star{LocTon, HoaLoc}, Methods: []CombineMethod{Opposition}},
		{Name: "Tả Phù Hữu Bật", Stars: []Star{TaPhu, HuuBat}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Lộc Mã Giao Trì", Stars: []Star{LocTon, ThienMa}, Methods: []CombineMethod{Opposition, Conjunction}, RequiredStars: []Star{LocTon}},
		{Name: "Cô Thần Quả Tú", Stars: []Star{CoThan, QuaTu}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{CoThan, QuaTu}, RequiredOperator: Or},
		{Name: "Ân Quang Thiên Quý", Stars: []Star{AnQuang, ThienQuy}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{AnQuang, ThienQuy}, RequiredOperator: Or},
		{Name: "Tam Thai Bát Tọa", Stars: []Star{TamThai, BatToa}, Methods: []CombineMethod{Trine, Conjunction}, RequiredStars: []Star{TamThai, BatToa}, RequiredOperator: Or},

		{Name: "Đắc Nhị Không", Stars: []Star{Tuan, DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{Vcd}},
		{Name: "Đắc Nhị Không", Stars: []Star{ThienKhong, DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{Vcd}},
		{Name: "Đắc Nhị Không", Stars: []Star{ThienKhong, Tuan, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{Vcd}},

		{Name: "Song Hỉ Lâm Môn", Stars: []Star{HiThan, ThienHi}, Methods: []CombineMethod{Trine}},

		{Name: "Đào Hồng Hỉ", Stars: []Star{DaoHoa, HongLoan, ThienHi}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Kình Quyền Kỵ", Stars: []Star{KinhDuong, HoaQuyen, HoaKy}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Tam Hóa Liên Châu", Stars: []Star{HoaLoc, HoaQuyen, HoaKhoa}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Linh Xương Đà Vũ", Stars: []Star{LinhTinh, VanXuong, DaLa, VuKhuc}, Methods: []CombineMethod{Conjunction, Trine}},
		{Name: "Hỏa Linh Hình Việt", Stars: []Star{HoaTinh, LinhTinh, ThienHinh, ThienViet}, Methods: []CombineMethod{Conjunction, Trine}},

		{Name: "Vô Chính Diệu Đắc Tam Không", Stars: []Star{Vcd, ThienKhong, DiaKhong, Tuan}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{Vcd}},
		{Name: "Tứ Đức", Stars: []Star{PhucDuc, ThienDuc, NguyetDuc}, Methods: []CombineMethod{Trine}},
		{Name: "Binh Hình Tướng Ấn", Stars: []Star{PhucBinh, ThienHinh, TuongQuan, QuocAn}, Methods: []CombineMethod{Conjunction, Trine}},

		{Name: "Phá Không Kiếp", Stars: []Star{PhaQuan, DiaKhong, DiaKhong}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{PhaQuan}},
		{Name: "Tham Linh Hỏa", Stars: []Star{ThamLang, HoaTinh, LinhTinh}, Methods: []CombineMethod{Conjunction, Trine}, RequiredStars: []Star{ThamLang}},

		// Conjunction Only
		{Name: "Tham Đà", Stars: []Star{ThamLang, DaLa}, Methods: []CombineMethod{Conjunction}},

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
		{Name: "Sát Phá Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
		{Name: "Sát Phá Liêm Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang, LiemTrinh}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
		{Name: "Phủ Tướng Triều Viên", Stars: []Star{ThienTuong, ThienPhu}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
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
