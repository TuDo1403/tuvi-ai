package star

import "tuvi/internal/tool/chart_inspect/element"

func ptr[T any](a T) *T {
	return &a
}

var (
	Vcd         = Star{Name: "Vô chính diệu", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	LocTon      = Star{Name: "Lộc tồn", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	BacSi       = Star{Name: "Bác sĩ", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(StarStatus("")))}
	AnQuang     = Star{Name: "Ân quang", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	LongTri     = Star{Name: "Long trì", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	DiaGiai     = Star{Name: "Địa giải", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	QuanPhu_    = Star{Name: "Quan phù", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	LuuHa       = Star{Name: "Lưu hà", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	Tuyet       = Star{Name: "Tuyệt", Element: element.WATER, Type: nil, Highlight: nil, Status: nil}
	Tuan        = Star{Name: "Tuần", Element: element.WATER, Type: nil, Highlight: nil, Status: nil}
	LucSi       = Star{Name: "Lực sĩ", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HuuBat      = Star{Name: "Hữu bật", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	NguyetDuc   = Star{Name: "Nguyệt đức", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	DaoHoa      = Star{Name: "Đào hoa", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	ThienGiai   = Star{Name: "Thiên giải", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	TuPhu       = Star{Name: "Tử phù", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	KinhDuong   = Star{Name: "Kình dương", Element: element.METAL, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("H"))}
	ThienPhu    = Star{Name: "Thiên phủ", Element: element.EARTH, Type: nil, Highlight: nil, Status: ptr(StarStatus("B"))}
	Thai        = Star{Name: "Thai", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	ThanhLong   = Star{Name: "Thanh long", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	PhongCao    = Star{Name: "Phong cáo", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HoaKhoa     = Star{Name: "Hóa khoa", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	TuePha      = Star{Name: "Tuế phá", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HoaTinh     = Star{Name: "Hỏa tinh", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("H"))}
	ThienHu     = Star{Name: "Thiên hư", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienHinh   = Star{Name: "Thiên hình", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("H"))}
	DiaVong     = Star{Name: "Địa võng", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThaiAm      = Star{Name: "Thái âm", Element: element.WATER, Type: nil, Highlight: nil, Status: ptr(StarStatus("M"))}
	Duong       = Star{Name: "Dưỡng", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	LongDuc     = Star{Name: "Long đức", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HongLoan    = Star{Name: "Hồng loan", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	ThienTai    = Star{Name: "Thiên tài", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienQuan   = Star{Name: "Thiên quan", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	VanTinh     = Star{Name: "Văn tinh", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	DauQuan     = Star{Name: "Đẩu quân", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	TieuHao     = Star{Name: "Tiểu hao", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus("H"))}
	LiemTrinh   = Star{Name: "Liêm trinh", Element: element.FIRE, Type: nil, Highlight: nil, Status: ptr(StarStatus("H"))}
	ThamLang    = Star{Name: "Tham lang", Element: element.WATER, Type: nil, Highlight: nil, Status: ptr(StarStatus("H"))}
	TruongSinh  = Star{Name: "Trường sinh", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	TuongQuan   = Star{Name: "Tướng quân", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	VanKhuc     = Star{Name: "Văn khúc", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("H"))}
	TamThai     = Star{Name: "Tam thai", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	BachHo      = Star{Name: "Bạch hổ", Element: element.METAL, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus("H"))}
	ThienThuong = Star{Name: "Thiên thương", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	CuMon       = Star{Name: "Cự môn", Element: element.WATER, Type: nil, Highlight: nil, Status: ptr(StarStatus("V"))}
	MocDuc      = Star{Name: "Mộc dục", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	PhucDuc     = Star{Name: "Phúc đức", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	TauThu      = Star{Name: "Tấu thư", Element: element.METAL, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienDuc    = Star{Name: "Thiên đức", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	DuongPhu    = Star{Name: "Đường phù", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	QuaTu       = Star{Name: "Quả tú", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	PhaToai     = Star{Name: "Phá toái", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienTuong  = Star{Name: "Thiên tướng", Element: element.WATER, Type: nil, Highlight: nil, Status: ptr(StarStatus("Đ"))}
	QuanDoi     = Star{Name: "Quan đới", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	VanXuong    = Star{Name: "Văn xương", Element: element.METAL, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("H"))}
	ThienViet   = Star{Name: "Thiên việt", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	BatToa      = Star{Name: "Bát tọa", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienY      = Star{Name: "Thiên y", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThaiPhu     = Star{Name: "Thai phụ", Element: element.METAL, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienMa     = Star{Name: "Thiên mã", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("Đ"))}
	ThienTru    = Star{Name: "Thiên trù", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	DieuKhach   = Star{Name: "Điếu khách", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	PhiLiem     = Star{Name: "Phi liêm", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	LinhTinh    = Star{Name: "Linh tinh", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("Đ"))}
	ThienKhoc   = Star{Name: "Thiên khốc", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienRieu   = Star{Name: "Thiên riêu", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus("Đ"))}
	ThienSu     = Star{Name: "Thiên sứ", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HoaKy       = Star{Name: "Hóa kỵ", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	ThienDong   = Star{Name: "Thiên đồng", Element: element.WATER, Type: nil, Highlight: nil, Status: ptr(StarStatus("M"))}
	ThienLuong  = Star{Name: "Thiên lương", Element: element.WOOD, Type: nil, Highlight: nil, Status: ptr(StarStatus("V"))}
	LamQuan     = Star{Name: "Lâm quan", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	TrucPhu     = Star{Name: "Trực phù", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HiThan      = Star{Name: "Hỉ thần", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienTho    = Star{Name: "Thiên thọ", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HoaQuyen    = Star{Name: "Hóa quyền", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	DiaKhong    = Star{Name: "Địa không", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("H"))}
	VuKhuc      = Star{Name: "Vũ khúc", Element: element.METAL, Type: nil, Highlight: nil, Status: ptr(StarStatus("Đ"))}
	ThatSat     = Star{Name: "Thất sát", Element: element.METAL, Type: nil, Highlight: nil, Status: ptr(StarStatus("H"))}
	DeVuong     = Star{Name: "Đế vượng", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	QuocAn      = Star{Name: "Quốc ấn", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	HoaLoc      = Star{Name: "Hóa lộc", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	HoaCai      = Star{Name: "Hoa cái", Element: element.METAL, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThaiTue     = Star{Name: "Thái tuế", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	BenhPhu     = Star{Name: "Bệnh phù", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienLa     = Star{Name: "Thiên la", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThaiDuong   = Star{Name: "Thái dương", Element: element.FIRE, Type: nil, Highlight: nil, Status: ptr(StarStatus("V"))}
	Suy         = Star{Name: "Suy", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	ThieuDuong  = Star{Name: "Thiếu dương", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus("Đ"))}
	TaPhu       = Star{Name: "Tả phù", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	ThienHi     = Star{Name: "Thiên hỉ", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	DaiHao      = Star{Name: "Đại hao", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus("H"))}
	CoThan      = Star{Name: "Cô thần", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	KiepSat     = Star{Name: "Kiếp sát", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienKhong  = Star{Name: "Thiên không", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	Benh        = Star{Name: "Bệnh", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	ThienQuy    = Star{Name: "Thiên quý", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienKhoi   = Star{Name: "Thiên khôi", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus(""))}
	PhuongCac   = Star{Name: "Phượng các", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	GiaiThan    = Star{Name: "Giải thần", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienPhuc   = Star{Name: "Thiên phúc", Element: element.EARTH, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	TangMon     = Star{Name: "Tang môn", Element: element.WOOD, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus("H"))}
	PhucBinh    = Star{Name: "Phục binh", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	ThienCo     = Star{Name: "Thiên cơ", Element: element.WOOD, Type: nil, Highlight: nil, Status: ptr(StarStatus("Đ"))}
	Tu          = Star{Name: "Tử", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	Triet       = Star{Name: "Triệt", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
	ThieuAm     = Star{Name: "Thiếu âm", Element: element.WATER, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus("H"))}
	QuanPhu     = Star{Name: "Quan phủ", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(0), Status: ptr(StarStatus(""))}
	DaLa        = Star{Name: "Đà la", Element: element.METAL, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("Đ"))}
	DiaKiep     = Star{Name: "Địa kiếp", Element: element.FIRE, Type: ptr(FixedStar), Highlight: ptr(1), Status: ptr(StarStatus("H"))}
	TuVi        = Star{Name: "Tử vi", Element: element.EARTH, Type: nil, Highlight: nil, Status: ptr(StarStatus("Đ"))}
	PhaQuan     = Star{Name: "Phá quân", Element: element.WATER, Type: nil, Highlight: nil, Status: ptr(StarStatus("V"))}
	Mo          = Star{Name: "Mộ", Element: element.UNKNOWN, Type: nil, Highlight: nil, Status: nil}
)

// const (
// 	_ StarId = iota

// 	// Chinh Tinh
// 	TuVi
// 	ThienPhu
// 	ThienTuong
// 	VuKhuc
// 	ThaiDuong
// 	ThaiAm
// 	ThienCo
// 	ThienDong
// 	ThienLuong
// 	ThatSat
// 	PhaQuan
// 	ThamLang
// 	CuMon
// 	LiemTrinh

// 	// Phu Tinh
// 	// Thai Tue
// 	ThaiTue
// 	ThieuDuong
// 	TangMon
// 	ThieuAm
// 	QuanPhu
// 	TuPhu
// 	TuePha
// 	LongDuc
// 	BachHo
// 	PhucDuc
// 	DieuKhach
// 	TrucPhu

// 	// Loc Ton
// 	LocTon
// 	LucSi
// 	ThanhLong
// 	TuongQuan
// 	TauThu
// 	PhiLiem
// 	HiThan
// 	BenhPhu
// 	PhucBinh

// 	// Trang Sinh
// 	TruongSinh
// 	MocDuc
// 	QuanDoi
// 	LamQuan
// 	DeVuong
// 	Suy
// 	Benh
// 	Tu
// 	Mo
// 	Tuyet
// 	Thai
// 	Duong

// 	// TuHoa
// 	HoaLoc
// 	HoaQuyen
// 	HoaKhoa
// 	HoaKy

// 	// Luc Sat
// 	KinhDuong
// 	DaLa
// 	DiaKhong
// 	DiaKiep
// 	HoaTinh
// 	LinhTinh

// 	// Bai Tinh
// 	PhaToai
// 	KiepSat
// 	ThienKhong
// 	LuuHa
// 	DaiHao
// 	TieuHao

// 	// Cat Tinh
// 	ThienKhoi
// 	ThienViet
// 	VanXuong
// 	VanKhuc
// 	TaPhu
// 	HuuBat

// 	// Sao Khac
// 	ThienHinh
// 	HongLoan
// 	DaoHoa
// 	TamThai
// 	BatToa
// 	AnQuang
// 	ThienQuy
// 	LongTri
// 	PhuongCac
// 	ThienHi
// 	ThaiPhu
// 	PhongCao
// 	ThienMa
// 	HoaCai
// 	CoThan
// 	QuaTu
// 	DauQuan
// 	ThienQuan
// 	ThienPhuc
// 	LNVanTinh
// 	BacSi
// 	ThienTru
// 	NguyetDuc
// 	ThienDuc
// 	ThienDieu
// 	ThienY
// 	QuocAn
// 	DuongPhu
// 	ThienTai
// 	ThienTho
// 	ThienThuong
// 	ThienSu
// 	ThienKhoc
// 	ThienHu
// 	ThienGiai
// 	DiaGiai
// 	GiaiThan

// 	// Tuan Triet
// 	TrietLo
// 	TuanKhong
// )

var (
// StarIds = map[string]StarId{
// 	"Tử vi":             TuVi,
// 	"Thiên phủ":         ThienPhu,
// 	"Thiên tướng":       ThienTuong,
// 	"Vũ khúc":           VuKhuc,
// 	"Thái dương":        ThaiDuong,
// 	"Thái âm":           ThaiAm,
// 	"Thiên cơ":          ThienCo,
// 	"Thiên đồng":        ThienDong,
// 	"Thiên lương":       ThienLuong,
// 	"Thất sát":          ThatSat,
// 	"Phá quân":          PhaQuan,
// 	"Tham lang":         ThamLang,
// 	"Cự môn":            CuMon,
// 	"Liêm trinh":        LiemTrinh,
// 	"Thái tuế":          ThaiTue,
// 	"Thiếu dương":       ThieuDuong,
// 	"Tang môn":          TangMon,
// 	"Thiếu âm":          ThieuAm,
// 	"Quan phù":          QuanPhu,
// 	"Tử phủ":            TuPhu,
// 	"Tuế phá":           TuePha,
// 	"Long đức":          LongDuc,
// 	"Bạch hổ":           BachHo,
// 	"Phúc đức":          PhucDuc,
// 	"Điếu khách":        DieuKhach,
// 	"Trực phù":          TrucPhu,
// 	"Lộc tồn":           LocTon,
// 	"Lục sí":            LucSi,
// 	"Thanh long":        ThanhLong,
// 	"Tướng quân":        TuongQuan,
// 	"Tàu thổ":           TauThu,
// 	"Phi liêm":          PhiLiem,
// 	"Hỉ thần":           HiThan,
// 	"Bệnh phù":          BenhPhu,
// 	"Phục binh":         PhucBinh,
// 	"Trường sinh":       TruongSinh,
// 	"Mộc dục":           MocDuc,
// 	"Quan đới":          QuanDoi,
// 	"Lâm quan":          LamQuan,
// 	"Đế vượng":          DeVuong,
// 	"Suy":               Suy,
// 	"Bệnh":              Benh,
// 	"Tử":                Tu,
// 	"Mộ":                Mo,
// 	"Tuyệt":             Tuyet,
// 	"Thai":              Thai,
// 	"Dưỡng":             Duong,
// 	"Hóa lộc":           HoaLoc,
// 	"Hóa quyền":         HoaQuyen,
// 	"Hóa khoa":          HoaKhoa,
// 	"Hóa kỵ":            HoaKy,
// 	"Kình dương":        KinhDuong,
// 	"Đà la":             DaLa,
// 	"Địa không":         DiaKhong,
// 	"Địa kiếp":          DiaKiep,
// 	"Hỏa tinh":          HoaTinh,
// 	"Linh tinh":         LinhTinh,
// 	"Phá toái":          PhaToai,
// 	"Kiếp sát":          KiepSat,
// 	"Thiên không":       ThienKhong,
// 	"Lưu hà":            LuuHa,
// 	"Đại hao":           DaiHao,
// 	"Tiểu hao":          TieuHao,
// 	"Thiên khôi":        ThienKhoi,
// 	"Thiên việt":        ThienViet,
// 	"Văn xương":         VanXuong,
// 	"Văn khúc":          VanKhuc,
// 	"Tả phù":            TaPhu,
// 	"Hữu bật":           HuuBat,
// 	"Thiên hình":        ThienHinh,
// 	"Hồng loan":         HongLoan,
// 	"Đào hoa":           DaoHoa,
// 	"Tam thai":          TamThai,
// 	"Bát tọa":           BatToa,
// 	"Ân quang":          AnQuang,
// 	"Thiên quý":         ThienQuy,
// 	"Long trì":          LongTri,
// 	"Phượng các":        PhuongCac,
// 	"Thiên hỉ":          ThienHi,
// 	"Thai phụ":          ThaiPhu,
// 	"Phong cáo":         PhongCao,
// 	"Thiên mã":          ThienMa,
// 	"Hoa cái":           HoaCai,
// 	"Cô thần":           CoThan,
// 	"Quả tú":            QuaTu,
// 	"Đẩu quân":          DauQuan,
// 	"Thiên quan":        ThienQuan,
// 	"Thiên phúc":        ThienPhuc,
// 	"Lưu niên văn tinh": LNVanTinh,
// 	"Bác sĩ":            BacSi,
// 	"Thiên trù":         ThienTru,
// 	"Nguyệt đức":        NguyetDuc,
// 	"Thiên đức":         ThienDuc,
// 	"Thiên riêu":        ThienDieu,
// 	"Thiên y":           ThienY,
// 	"Quốc ấn":           QuocAn,
// 	"Đường phù":         DuongPhu,
// 	"Thiên tài":         ThienTai,
// 	"Thiên thọ":         ThienTho,
// 	"Thiên thương":      ThienThuong,
// 	"Thiên sứ":          ThienSu,
// 	"Thiên khốc":        ThienKhoc,
// 	"Thiên hư":          ThienHu,
// 	"Thiên giải":        ThienGiai,
// 	"Địa giải":          DiaGiai,
// 	"Giải thần":         GiaiThan,
// 	"Triệt":             TrietLo,
// 	"Tuần":              TuanKhong,
// }
// StarName = map[StarId]string{
// 	TuVi:        "Tử vi",
// 	ThienPhu:    "Thiên phủ",
// 	ThienTuong:  "Thiên tướng",
// 	VuKhuc:      "Vũ khúc",
// 	ThaiDuong:   "Thái dương",
// 	ThaiAm:      "Thái âm",
// 	ThienCo:     "Thiên cơ",
// 	ThienDong:   "Thiên đồng",
// 	ThienLuong:  "Thiên lương",
// 	ThatSat:     "Thất sát",
// 	PhaQuan:     "Phá quân",
// 	ThamLang:    "Tham lang",
// 	CuMon:       "Cự môn",
// 	LiemTrinh:   "Liêm trinh",
// 	ThaiTue:     "Thái tuế",
// 	ThieuDuong:  "Thiếu dương",
// 	TangMon:     "Tang môn",
// 	ThieuAm:     "Thiếu âm",
// 	QuanPhu:     "Quan phù",
// 	TuPhu:       "Tử phủ",
// 	TuePha:      "Tuế phá",
// 	LongDuc:     "Long đức",
// 	BachHo:      "Bạch hổ",
// 	PhucDuc:     "Phúc đức",
// 	DieuKhach:   "Điếu khách",
// 	TrucPhu:     "Trực phù",
// 	LocTon:      "Lộc tồn",
// 	LucSi:       "Lục sí",
// 	ThanhLong:   "Thanh long",
// 	TuongQuan:   "Tướng quân",
// 	TauThu:      "Tàu thổ",
// 	PhiLiem:     "Phi liêm",
// 	HiThan:      "Hỉ thần",
// 	BenhPhu:     "Bệnh phù",
// 	PhucBinh:    "Phục binh",
// 	TruongSinh:  "Trường sinh",
// 	MocDuc:      "Mộc dục",
// 	QuanDoi:     "Quan đới",
// 	LamQuan:     "Lâm quan",
// 	DeVuong:     "Đế vượng",
// 	Suy:         "Suy",
// 	Benh:        "Bệnh",
// 	Tu:          "Tử",
// 	Mo:          "Mộ",
// 	Tuyet:       "Tuyệt",
// 	Thai:        "Thai",
// 	Duong:       "Dưỡng",
// 	HoaLoc:      "Hóa lộc",
// 	HoaQuyen:    "Hóa quyền",
// 	HoaKhoa:     "Hóa khoa",
// 	HoaKy:       "Hóa kỵ",
// 	KinhDuong:   "Kình dương",
// 	DaLa:        "Đà la",
// 	DiaKhong:    "Địa không",
// 	DiaKiep:     "Địa kiếp",
// 	HoaTinh:     "Hỏa tinh",
// 	LinhTinh:    "Linh tinh",
// 	PhaToai:     "Phá toái",
// 	KiepSat:     "Kiếp sát",
// 	ThienKhong:  "Thiên không",
// 	LuuHa:       "Lưu hà",
// 	DaiHao:      "Đại hao",
// 	TieuHao:     "Tiểu hao",
// 	ThienKhoi:   "Thiên khôi",
// 	ThienViet:   "Thiên việt",
// 	VanXuong:    "Văn xương",
// 	VanKhuc:     "Văn khúc",
// 	TaPhu:       "Tả phù",
// 	HuuBat:      "Hữu bật",
// 	ThienHinh:   "Thiên hình",
// 	HongLoan:    "Hồng loan",
// 	DaoHoa:      "Đào hoa",
// 	TamThai:     "Tam thai",
// 	BatToa:      "Bát tọa",
// 	AnQuang:     "Ân quang",
// 	ThienQuy:    "Thiên quý",
// 	LongTri:     "Long trì",
// 	PhuongCac:   "Phượng các",
// 	ThienHi:     "Thiên hỉ",
// 	ThaiPhu:     "Thai phụ",
// 	PhongCao:    "Phong cáo",
// 	ThienMa:     "Thiên mã",
// 	HoaCai:      "Hoa cái",
// 	CoThan:      "Cô thần",
// 	QuaTu:       "Quả tú",
// 	DauQuan:     "Đẩu quân",
// 	ThienQuan:   "Thiên quan",
// 	ThienPhuc:   "Thiên phúc",
// 	LNVanTinh:   "Lưu niên văn tinh",
// 	BacSi:       "Bác sĩ",
// 	ThienTru:    "Thiên trù",
// 	NguyetDuc:   "Nguyệt đức",
// 	ThienDuc:    "Thiên đức",
// 	ThienDieu:   "Thiên riêu",
// 	ThienY:      "Thiên y",
// 	QuocAn:      "Quốc ấn",
// 	DuongPhu:    "Đường phù",
// 	ThienTai:    "Thiên tài",
// 	ThienTho:    "Thiên thọ",
// 	ThienThuong: "Thiên thương",
// 	ThienSu:     "Thiên sứ",
// 	ThienKhoc:   "Thiên khốc",
// 	ThienHu:     "Thiên hư",
// 	ThienGiai:   "Thiên giải",
// 	DiaGiai:     "Địa giải",
// 	GiaiThan:    "Giải thần",
// 	TrietLo:     "Triệt",
// 	TuanKhong:   "Tuần",
// }

// TuVi        = Star{Name: "Tử vi"}
// ThienPhu    = Star{Name: "Thiên phủ"}
// ThienTuong  = Star{Name: "Thiên tướng"}
// VuKhuc      = Star{Name: "Vũ khúc"}
// ThaiDuong   = Star{Name: "Thái dương"}
// ThaiAm      = Star{Name: "Thái âm"}
// ThienCo     = Star{Name: "Thiên cơ"}
// ThienDong   = Star{Name: "Thiên đồng"}
// ThienLuong  = Star{Name: "Thiên lương"}
// ThatSat     = Star{Name: "Thất sát"}
// PhaQuan     = Star{Name: "Phá quân"}
// ThamLang    = Star{Name: "Tham lang"}
// CuMon       = Star{Name: "Cự môn"}
// LiemTrinh   = Star{Name: "Liêm trinh"}
// ThaiTue     = Star{Name: "Thái tuế"}
// ThieuDuong  = Star{Name: "Thiếu dương"}
// TangMon     = Star{Name: "Tang môn"}
// ThieuAm     = Star{Name: "Thiếu âm"}
// QuanPhu     = Star{Name: "Quan phù"}
// TuPhu       = Star{Name: "Tử phủ"}
// TuePha      = Star{Name: "Tuế phá"}
// LongDuc     = Star{Name: "Long đức"}
// BachHo      = Star{Name: "Bạch hổ"}
// PhucDuc     = Star{Name: "Phúc đức"}
// DieuKhach   = Star{Name: "Điếu khách"}
// TrucPhu     = Star{Name: "Trực phù"}
// LocTon      = Star{Name: "Lộc tồn"}
// LucSi       = Star{Name: "Lục sí"}
// ThanhLong   = Star{Name: "Thanh long"}
// TuongQuan   = Star{Name: "Tướng quân"}
// TauThu      = Star{Name: "Tàu thổ"}
// PhiLiem     = Star{Name: "Phi liêm"}
// HiThan      = Star{Name: "Hỉ thần"}
// BenhPhu     = Star{Name: "Bệnh phù"}
// PhucBinh    = Star{Name: "Phục binh"}
// TruongSinh  = Star{Name: "Trường sinh"}
// MocDuc      = Star{Name: "Mộc dục"}
// QuanDoi     = Star{Name: "Quan đới"}
// LamQuan     = Star{Name: "Lâm quan"}
// DeVuong     = Star{Name: "Đế vượng"}
// Suy         = Star{Name: "Suy"}
// Benh        = Star{Name: "Bệnh"}
// Tu          = Star{Name: "Tử"}
// Mo          = Star{Name: "Mộ"}
// Tuyet       = Star{Name: "Tuyệt"}
// Thai        = Star{Name: "Thai"}
// Duong       = Star{Name: "Dưỡng"}
// HoaLoc      = Star{Name: "Hóa lộc"}
// HoaQuyen    = Star{Name: "Hóa quyền"}
// HoaKhoa     = Star{Name: "Hóa khoa"}
// HoaKy       = Star{Name: "Hóa kỵ"}
// KinhDuong   = Star{Name: "Kình dương"}
// DaLa        = Star{Name: "Đà la"}
// DiaKhong    = Star{Name: "Địa không"}
// DiaKiep     = Star{Name: "Địa kiếp"}
// HoaTinh     = Star{Name: "Hỏa tinh"}
// LinhTinh    = Star{Name: "Linh tinh"}
// PhaToai     = Star{Name: "Phá toái"}
// KiepSat     = Star{Name: "Kiếp sát"}
// ThienKhong  = Star{Name: "Thiên không"}
// LuuHa       = Star{Name: "Lưu hà"}
// DaiHao      = Star{Name: "Đại hao"}
// TieuHao     = Star{Name: "Tiểu hao"}
// ThienKhoi   = Star{Name: "Thiên khôi"}
// ThienViet   = Star{Name: "Thiên việt"}
// VanXuong    = Star{Name: "Văn xương"}
// VanKhuc     = Star{Name: "Văn khúc"}
// TaPhu       = Star{Name: "Tả phù"}
// HuuBat      = Star{Name: "Hữu bật"}
// ThienHinh   = Star{Name: "Thiên hình"}
// HongLoan    = Star{Name: "Hồng loan"}
// DaoHoa      = Star{Name: "Đào hoa"}
// TamThai     = Star{Name: "Tam thai"}
// BatToa      = Star{Name: "Bát tọa"}
// AnQuang     = Star{Name: "Ân quang"}
// ThienQuy    = Star{Name: "Thiên quý"}
// LongTri     = Star{Name: "Long trì"}
// PhuongCac   = Star{Name: "Phượng các"}
// ThienHi     = Star{Name: "Thiên hỉ"}
// ThaiPhu     = Star{Name: "Thai phụ"}
// PhongCao    = Star{Name: "Phong cáo"}
// ThienMa     = Star{Name: "Thiên mã"}
// HoaCai      = Star{Name: "Hoa cái"}
// CoThan      = Star{Name: "Cô thần"}
// QuaTu       = Star{Name: "Quả tú"}
// DauQuan     = Star{Name: "Đẩu quân"}
// ThienQuan   = Star{Name: "Thiên quan"}
// ThienPhuc   = Star{Name: "Thiên phúc"}
// LNVanTinh   = Star{Name: "Lưu niên văn tinh"}
// BacSi       = Star{Name: "Bác sĩ"}
// ThienTru    = Star{Name: "Thiên trù"}
// NguyetDuc   = Star{Name: "Nguyệt đức"}
// ThienDuc    = Star{Name: "Thiên đức"}
// ThienDieu   = Star{Name: "Thiên riêu"}
// ThienY      = Star{Name: "Thiên y"}
// QuocAn      = Star{Name: "Quốc ấn"}
// DuongPhu    = Star{Name: "Đường phù"}
// ThienTai    = Star{Name: "Thiên tài"}
// ThienTho    = Star{Name: "Thiên thọ"}
// ThienThuong = Star{Name: "Thiên thương"}
// ThienSu     = Star{Name: "Thiên sứ"}
// ThienKhoc   = Star{Name: "Thiên khốc"}
// ThienHu     = Star{Name: "Thiên hư"}
// ThienGiai   = Star{Name: "Thiên giải"}
// DiaGiai     = Star{Name: "Địa giải"}
// GiaiThan    = Star{Name: "Giải thần"}
// TrietLo     = Star{Name: "Triệt"}
// TuanKhong   = Star{Name: "Tuần"}
)
