package chart

// Common star definitions consolidated from the original star_dict.go
// This file contains the most frequently used star definitions

func ptr[T any](a T) *T {
	return &a
}

// 14 Main stars (Thap Tu Chinh Tinh)
var (
	TuVi       = Star{Name: "Tử vi", Element: Earth, Type: nil, Highlight: nil, Status: nil}
	ThienPhu   = Star{Name: "Thiên phủ", Element: Earth, Type: nil, Highlight: nil, Status: nil}
	ThaiDuong  = Star{Name: "Thái dương", Element: Fire, Type: nil, Highlight: nil, Status: nil}
	ThaiAm     = Star{Name: "Thái âm", Element: Water, Type: nil, Highlight: nil, Status: nil}
	ThienCo    = Star{Name: "Thiên cơ", Element: Wood, Type: nil, Highlight: nil, Status: nil}
	ThienDong  = Star{Name: "Thiên đồng", Element: Water, Type: nil, Highlight: nil, Status: nil}
	ThienLuong = Star{Name: "Thiên lương", Element: Wood, Type: nil, Highlight: nil, Status: nil}
	ThatSat    = Star{Name: "Thất sát", Element: Metal, Type: nil, Highlight: nil, Status: nil}
	PhaQuan    = Star{Name: "Phá quân", Element: Water, Type: nil, Highlight: nil, Status: nil}
	ThamLang   = Star{Name: "Tham lang", Element: Water, Type: nil, Highlight: nil, Status: nil}
	CuMon      = Star{Name: "Cự môn", Element: Water, Type: nil, Highlight: nil, Status: nil}
	LiemTrinh  = Star{Name: "Liêm trinh", Element: Fire, Type: nil, Highlight: nil, Status: nil}
	ThienTuong = Star{Name: "Thiên tướng", Element: Water, Type: nil, Highlight: nil, Status: nil}
	VuKhuc     = Star{Name: "Vũ khúc", Element: Metal, Type: nil, Highlight: nil, Status: nil}
)

// Four transformation stars (Tu Hoa)
var (
	HoaLoc   = Star{Name: "Hóa lộc", Element: Wood, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	HoaQuyen = Star{Name: "Hóa quyền", Element: Wood, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	HoaKhoa  = Star{Name: "Hóa khoa", Element: Wood, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	HoaKy    = Star{Name: "Hóa kỵ", Element: Water, Type: ptr(FixedStar), Highlight: nil, Status: nil}
)

// Six harmful stars (Luc Sat)
var (
	KinhDuong = Star{Name: "Kình dương", Element: Metal, Type: nil, Highlight: nil, Status: nil}
	DaLa      = Star{Name: "Đà la", Element: Metal, Type: nil, Highlight: nil, Status: nil}
	DiaKhong  = Star{Name: "Địa không", Element: Fire, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	DiaKiep   = Star{Name: "Địa kiếp", Element: Fire, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	HoaTinh   = Star{Name: "Hỏa tinh", Element: Fire, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	LinhTinh  = Star{Name: "Linh tinh", Element: Fire, Type: ptr(FixedStar), Highlight: nil, Status: nil}
)

// Support stars (commonly referenced)
var (
	VanXuong   = Star{Name: "Văn xương", Element: Metal, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	VanKhuc    = Star{Name: "Văn khúc", Element: Water, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	ThienKhoi  = Star{Name: "Thiên khôi", Element: Fire, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	ThienViet  = Star{Name: "Thiên việt", Element: Fire, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	TaPhu      = Star{Name: "Tả phù", Element: Earth, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	HuuBat     = Star{Name: "Hữu bật", Element: Water, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	LocTon     = Star{Name: "Lộc tồn", Element: Earth, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	ThienMa    = Star{Name: "Thiên mã", Element: Fire, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	ThienKhong = Star{Name: "Thiên không", Element: Fire, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	CoThan     = Star{Name: "Cô thần", Element: Earth, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	QuaTu      = Star{Name: "Quả tú", Element: Earth, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	AnQuang    = Star{Name: "Ân quang", Element: Wood, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	ThienQuy   = Star{Name: "Thiên quý", Element: Earth, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	TamThai    = Star{Name: "Tam thai", Element: Water, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	BatToa     = Star{Name: "Bát tọa", Element: Wood, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	TieuHao    = Star{Name: "Tiểu hao", Element: Fire, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	DaiHao     = Star{Name: "Đại hao", Element: Fire, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
)

// Life cycle stars
var (
	TruongSinh = Star{Name: "Trường sinh", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	MocDuc     = Star{Name: "Mộc dục", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	QuanDoi    = Star{Name: "Quan đới", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	LamQuan    = Star{Name: "Lâm quan", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	DeVuong    = Star{Name: "Đế vượng", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Suy        = Star{Name: "Suy", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Benh       = Star{Name: "Bệnh", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Tu         = Star{Name: "Tử", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Mo         = Star{Name: "Mộ", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Tuyet      = Star{Name: "Tuyệt", Element: Water, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Thai       = Star{Name: "Thai", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Duong      = Star{Name: "Dưỡng", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
)

// Special markers
var (
	Tuan  = Star{Name: "Tuần", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Triet = Star{Name: "Triệt", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
	Vcd   = Star{Name: "Vô chính diệu", Element: Unknown, Type: ptr(FixedStar), Highlight: nil, Status: nil}
)

// Additional stars for combinations
var (
	// Administrative and court stars
	TuongQuan = Star{Name: "Tướng quân", Element: Wood, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	PhucBinh  = Star{Name: "Phục binh", Element: Water, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	ThienHinh = Star{Name: "Thiên hình", Element: Wood, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	QuocAn    = Star{Name: "Quốc ấn", Element: Metal, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}

	// Emotional and relationship stars
	DaoHoa   = Star{Name: "Đào hoa", Element: Wood, Type: nil, Highlight: ptr(0), Status: nil}
	HongLoan = Star{Name: "Hồng loan", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}
	ThienHi  = Star{Name: "Thiên hỉ", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}

	// Mourning and emotional distress stars
	TangMon   = Star{Name: "Tang môn", Element: Wood, Type: nil, Highlight: ptr(0), Status: nil}
	ThienKhoc = Star{Name: "Thiên khốc", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}
	DieuKhach = Star{Name: "Điếu khách", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}
	TuePha    = Star{Name: "Tuế phá", Element: Fire, Type: nil, Highlight: ptr(0), Status: nil}
	ThienRieu = Star{Name: "Thiên riêu", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}
	ThienY    = Star{Name: "Thiên y", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}
	ThienHu   = Star{Name: "Thiên hư", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}
	PhongCao  = Star{Name: "Phong cáo", Element: Earth, Type: nil, Highlight: ptr(0), Status: nil}
	ThaiPhu   = Star{Name: "Thai phụ", Element: Metal, Type: nil, Highlight: ptr(0), Status: nil}

	// Four spiritual animals (Tứ linh)
	ThanhLong = Star{Name: "Thanh long", Element: Wood, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	HoaCai    = Star{Name: "Hoa cái", Element: Water, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	LongTri   = Star{Name: "Long trì", Element: Water, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}
	PhuongCac = Star{Name: "Phượng các", Element: Fire, Type: ptr(FixedStar), Highlight: ptr(0), Status: nil}

	// Yearly cycle stars (Thai Tue system)
	ThaiTue  = Star{Name: "Thái tuế", Element: Earth, Type: nil, Highlight: ptr(0), Status: nil}
	BachHo   = Star{Name: "Bạch hổ", Element: Metal, Type: nil, Highlight: ptr(0), Status: nil}
	QuanPhu_ = Star{Name: "Quan phù", Element: Earth, Type: nil, Highlight: ptr(0), Status: nil}
	ThieuAm  = Star{Name: "Thiếu âm", Element: Metal, Type: nil, Highlight: ptr(0), Status: nil}
	LongDuc  = Star{Name: "Long đức", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}
	TrucPhu  = Star{Name: "Trực phù", Element: Fire, Type: nil, Highlight: ptr(0), Status: nil}
	KiepSat  = Star{Name: "Kiếp sát", Element: Metal, Type: nil, Highlight: ptr(0), Status: nil}

	PhucDuc   = Star{Name: "Phúc đức", Element: Wood, Type: nil, Highlight: ptr(0), Status: nil}
	ThienDuc  = Star{Name: "Thiên đức", Element: Wood, Type: nil, Highlight: ptr(0), Status: nil}
	NguyetDuc = Star{Name: "Nguyệt đức", Element: Water, Type: nil, Highlight: ptr(0), Status: nil}

	ThienQuan = Star{Name: "Thiên quan", Element: Fire, Type: nil, Highlight: ptr(0), Status: nil}
	ThienPhuc = Star{Name: "Thiên phúc", Element: Earth, Type: nil, Highlight: ptr(0), Status: nil}
)

// GetStarByName returns a star by its name (helper function)
func GetStarByName(name string) (*Star, bool) {
	stars := map[string]*Star{
		"Tử vi":         &TuVi,
		"Thiên phủ":     &ThienPhu,
		"Thái dương":    &ThaiDuong,
		"Thái âm":       &ThaiAm,
		"Thiên cơ":      &ThienCo,
		"Thiên đồng":    &ThienDong,
		"Thiên lương":   &ThienLuong,
		"Thất sát":      &ThatSat,
		"Phá quân":      &PhaQuan,
		"Tham lang":     &ThamLang,
		"Cự môn":        &CuMon,
		"Liêm trinh":    &LiemTrinh,
		"Thiên tướng":   &ThienTuong,
		"Vũ khúc":       &VuKhuc,
		"Hóa lộc":       &HoaLoc,
		"Hóa quyền":     &HoaQuyen,
		"Hóa khoa":      &HoaKhoa,
		"Hóa kỵ":        &HoaKy,
		"Kình dương":    &KinhDuong,
		"Đà la":         &DaLa,
		"Địa không":     &DiaKhong,
		"Địa kiếp":      &DiaKiep,
		"Hỏa tinh":      &HoaTinh,
		"Linh tinh":     &LinhTinh,
		"Văn xương":     &VanXuong,
		"Văn khúc":      &VanKhuc,
		"Thiên khôi":    &ThienKhoi,
		"Thiên việt":    &ThienViet,
		"Tả phù":        &TaPhu,
		"Hữu bật":       &HuuBat,
		"Lộc tồn":       &LocTon,
		"Thiên mã":      &ThienMa,
		"Thiên không":   &ThienKhong,
		"Cô thần":       &CoThan,
		"Quả tú":        &QuaTu,
		"Ân quang":      &AnQuang,
		"Thiên quý":     &ThienQuy,
		"Tam thai":      &TamThai,
		"Bát tọa":       &BatToa,
		"Tiểu hao":      &TieuHao,
		"Đại hao":       &DaiHao,
		"Trường sinh":   &TruongSinh,
		"Mộc dục":       &MocDuc,
		"Quan đới":      &QuanDoi,
		"Lâm quan":      &LamQuan,
		"Đế vượng":      &DeVuong,
		"Suy":           &Suy,
		"Bệnh":          &Benh,
		"Tử":            &Tu,
		"Mộ":            &Mo,
		"Tuyệt":         &Tuyet,
		"Thai":          &Thai,
		"Dưỡng":         &Duong,
		"Tuần":          &Tuan,
		"Triệt":         &Triet,
		"Vô chính diệu": &Vcd,
		// Additional stars
		"Tướng quân": &TuongQuan,
		"Phúc binh":  &PhucBinh,
		"Đào hoa":    &DaoHoa,
		"Hồng loan":  &HongLoan,
		"Thiên hỉ":   &ThienHi,
		"Tang môn":   &TangMon,
		"Thiên khốc": &ThienKhoc,
		"Điếu khách": &DieuKhach,
		"Thanh long": &ThanhLong,
		"Hoa cái":    &HoaCai,
		"Long trì":   &LongTri,
		"Phượng các": &PhuongCac,
		"Thái tuế":   &ThaiTue,
		"Bạch hổ":    &BachHo,
		"Quan phù":   &QuanPhu_,
		"Thiếu âm":   &ThieuAm,
		"Long đức":   &LongDuc,
		"Trực phù":   &TrucPhu,
		"Kiếp sát":   &KiepSat,
		"Phúc đức":   &PhucDuc,
		"Thiên đức":  &ThienDuc,
		"Nguyệt đức": &NguyetDuc,
		"Thiên hình": &ThienHinh,
		"Quốc ấn":    &QuocAn,
		"Tuế phá":    &TuePha,
		"Thiên riêu": &ThienRieu,
		"Thiên y":    &ThienY,
		"Phong cáo":  &PhongCao,
		"Thai phụ":   &ThaiPhu,
	}

	star, exists := stars[name]
	return star, exists
}
