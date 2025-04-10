package chart

type Star struct {
	Name      string    `json:"Name"`
	Element   Element   `json:"NguHanh"`
	Type      *StarType `json:"Type,omitempty"`
	Highlight *int      `json:"Highline,omitempty"`
	Status    *string   `json:"Status,omitempty"`
}

type StarType int

const (
	_ StarType = iota + 2
	FixedStar
	_ StarType = iota + 3
	FlyingStar
)

type StarId int

func (si StarId) Raw() int {
	return int(si)
}

func (si StarId) String() string {
	if name, ok := StarNames[si]; ok {
		return name
	}
	return ""
}

const (
	_ StarId = iota

	// Chinh Tinh
	TuVi
	ThienPhu
	ThienTuong
	VuKhuc
	ThaiDuong
	ThaiAm
	ThienCo
	ThienDong
	ThienLuong
	ThatSat
	PhaQuan
	ThamLang
	CuMon
	LiemTrinh

	// Phu Tinh
	// Thai Tue
	ThaiTue
	ThieuDuong
	TangMon
	ThieuAm
	QuanPhu
	TuPhu
	TuePha
	LongDuc
	BachHo
	PhucDuc
	DieuKhach
	TrucPhu

	// Loc Ton
	LocTon
	LucSi
	ThanhLong
	TuongQuan
	TauThu
	PhiLiem
	HiThan
	BenhPhu
	PhucBinh

	// Trang Sinh
	TruongSinh
	MocDuc
	QuanDoi
	LamQuan
	DeVuong
	Suy
	Benh
	Tu
	Mo
	Tuyet
	Thai
	Duong

	// TuHoa
	HoaLoc
	HoaQuyen
	HoaKhoa
	HoaKy

	// Luc Sat
	KinhDuong
	DaLa
	DiaKhong
	DiaKiep
	HoaTinh
	LinhTinh

	// Bai Tinh
	PhaToai
	KiepSat
	ThienKhong
	LuuHa
	DaiHao
	TieuHao

	// Cat Tinh
	ThienKhoi
	ThienViet
	VanXuong
	VanKhuc
	TaPhu
	HuuBat

	// Sao Khac
	ThienHinh
	HongLoan
	DaoHoa
	TamThai
	BatToa
	AnQuang
	ThienQuy
	LongTri
	PhuongCac
	ThienHi
	ThaiPhu
	PhongCao
	ThienMa
	HoaCai
	CoThan
	QuaTu
	DauQuan
	ThienQuan
	ThienPhuc
	LNVanTinh
	BacSi
	ThienTru
	NguyetDuc
	ThienDuc
	ThienDieu
	ThienY
	QuocAn
	DuongPhu
	ThienTai
	ThienTho
	ThienThuong
	ThienSu
	ThienKhoc
	ThienHu
	ThienGiai
	DiaGiai
	GiaiThan

	// Tuan Triet
	TrietLo
	TuanKhong
)

type CombinationMethod int

const (
	_           CombinationMethod = iota
	Conjunction                   // Dong Cung
	Opposition                    // Doi Cung
	Trine                         // Tam Hợp
)

type CombinationType int

const (
	None         CombinationType = iota
	TaiSuiCircle                 // Vong Thai Tue
	GrowthCircle                 // Vong Trang Sinh
)

type StarCombination struct {
	Name            string
	Stars           []StarId
	RequiredStars   []StarId
	Methods         []CombinationMethod
	CombinationType CombinationType
}

var (
	StarIds = map[string]StarId{
		"Tử vi":             TuVi,
		"Thiên phủ":         ThienPhu,
		"Thiên tướng":       ThienTuong,
		"Vũ khúc":           VuKhuc,
		"Thái dương":        ThaiDuong,
		"Thái âm":           ThaiAm,
		"Thiên cơ":          ThienCo,
		"Thiên đồng":        ThienDong,
		"Thiên lương":       ThienLuong,
		"Thất sát":          ThatSat,
		"Phá quân":          PhaQuan,
		"Tham lang":         ThamLang,
		"Cự môn":            CuMon,
		"Liêm trinh":        LiemTrinh,
		"Thái tuế":          ThaiTue,
		"Thiếu dương":       ThieuDuong,
		"Tang môn":          TangMon,
		"Thiếu âm":          ThieuAm,
		"Quan phù":          QuanPhu,
		"Tử phủ":            TuPhu,
		"Tuế phá":           TuePha,
		"Long đức":          LongDuc,
		"Bạch hổ":           BachHo,
		"Phúc đức":          PhucDuc,
		"Điếu khách":        DieuKhach,
		"Trực phù":          TrucPhu,
		"Lộc tồn":           LocTon,
		"Lục sí":            LucSi,
		"Thanh long":        ThanhLong,
		"Tướng quân":        TuongQuan,
		"Tàu thổ":           TauThu,
		"Phi liêm":          PhiLiem,
		"Hỉ thần":           HiThan,
		"Bệnh phù":          BenhPhu,
		"Phục binh":         PhucBinh,
		"Trường sinh":       TruongSinh,
		"Mộc dục":           MocDuc,
		"Quan đới":          QuanDoi,
		"Lâm quan":          LamQuan,
		"Đế vượng":          DeVuong,
		"Suy":               Suy,
		"Bệnh":              Benh,
		"Tử":                Tu,
		"Mộ":                Mo,
		"Tuyệt":             Tuyet,
		"Thai":              Thai,
		"Dưỡng":             Duong,
		"Hóa lộc":           HoaLoc,
		"Hóa quyền":         HoaQuyen,
		"Hóa khoa":          HoaKhoa,
		"Hóa kỵ":            HoaKy,
		"Kình dương":        KinhDuong,
		"Đà la":             DaLa,
		"Địa không":         DiaKhong,
		"Địa kiếp":          DiaKiep,
		"Hỏa tinh":          HoaTinh,
		"Linh tinh":         LinhTinh,
		"Phá toái":          PhaToai,
		"Kiếp sát":          KiepSat,
		"Thiên không":       ThienKhong,
		"Lưu hà":            LuuHa,
		"Đại hao":           DaiHao,
		"Tiểu hao":          TieuHao,
		"Thiên khôi":        ThienKhoi,
		"Thiên việt":        ThienViet,
		"Văn xương":         VanXuong,
		"Văn khúc":          VanKhuc,
		"Tả phù":            TaPhu,
		"Hữu bật":           HuuBat,
		"Thiên hình":        ThienHinh,
		"Hồng loan":         HongLoan,
		"Đào hoa":           DaoHoa,
		"Tam thai":          TamThai,
		"Bát tọa":           BatToa,
		"Ân quang":          AnQuang,
		"Thiên quý":         ThienQuy,
		"Long trì":          LongTri,
		"Phượng các":        PhuongCac,
		"Thiên hỉ":          ThienHi,
		"Thai phụ":          ThaiPhu,
		"Phong cáo":         PhongCao,
		"Thiên mã":          ThienMa,
		"Hoa cái":           HoaCai,
		"Cô thần":           CoThan,
		"Quả tú":            QuaTu,
		"Đẩu quân":          DauQuan,
		"Thiên quan":        ThienQuan,
		"Thiên phúc":        ThienPhuc,
		"Lưu niên văn tinh": LNVanTinh,
		"Bác sĩ":            BacSi,
		"Thiên trù":         ThienTru,
		"Nguyệt đức":        NguyetDuc,
		"Thiên đức":         ThienDuc,
		"Thiên riêu":        ThienDieu,
		"Thiên y":           ThienY,
		"Quốc ấn":           QuocAn,
		"Đường phù":         DuongPhu,
		"Thiên tài":         ThienTai,
		"Thiên thọ":         ThienTho,
		"Thiên thương":      ThienThuong,
		"Thiên sứ":          ThienSu,
		"Thiên khốc":        ThienKhoc,
		"Thiên hư":          ThienHu,
		"Thiên giải":        ThienGiai,
		"Địa giải":          DiaGiai,
		"Giải thần":         GiaiThan,
		"Triệt":             TrietLo,
		"Tuần":              TuanKhong,
	}
	StarNames = map[StarId]string{
		TuVi:        "Tử vi",
		ThienPhu:    "Thiên phủ",
		ThienTuong:  "Thiên tướng",
		VuKhuc:      "Vũ khúc",
		ThaiDuong:   "Thái dương",
		ThaiAm:      "Thái âm",
		ThienCo:     "Thiên cơ",
		ThienDong:   "Thiên đồng",
		ThienLuong:  "Thiên lương",
		ThatSat:     "Thất sát",
		PhaQuan:     "Phá quân",
		ThamLang:    "Tham lang",
		CuMon:       "Cự môn",
		LiemTrinh:   "Liêm trinh",
		ThaiTue:     "Thái tuế",
		ThieuDuong:  "Thiếu dương",
		TangMon:     "Tang môn",
		ThieuAm:     "Thiếu âm",
		QuanPhu:     "Quan phù",
		TuPhu:       "Tử phủ",
		TuePha:      "Tuế phá",
		LongDuc:     "Long đức",
		BachHo:      "Bạch hổ",
		PhucDuc:     "Phúc đức",
		DieuKhach:   "Điếu khách",
		TrucPhu:     "Trực phù",
		LocTon:      "Lộc tồn",
		LucSi:       "Lục sí",
		ThanhLong:   "Thanh long",
		TuongQuan:   "Tướng quân",
		TauThu:      "Tàu thổ",
		PhiLiem:     "Phi liêm",
		HiThan:      "Hỉ thần",
		BenhPhu:     "Bệnh phù",
		PhucBinh:    "Phục binh",
		TruongSinh:  "Trường sinh",
		MocDuc:      "Mộc dục",
		QuanDoi:     "Quan đới",
		LamQuan:     "Lâm quan",
		DeVuong:     "Đế vượng",
		Suy:         "Suy",
		Benh:        "Bệnh",
		Tu:          "Tử",
		Mo:          "Mộ",
		Tuyet:       "Tuyệt",
		Thai:        "Thai",
		Duong:       "Dưỡng",
		HoaLoc:      "Hóa lộc",
		HoaQuyen:    "Hóa quyền",
		HoaKhoa:     "Hóa khoa",
		HoaKy:       "Hóa kỵ",
		KinhDuong:   "Kình dương",
		DaLa:        "Đà la",
		DiaKhong:    "Địa không",
		DiaKiep:     "Địa kiếp",
		HoaTinh:     "Hỏa tinh",
		LinhTinh:    "Linh tinh",
		PhaToai:     "Phá toái",
		KiepSat:     "Kiếp sát",
		ThienKhong:  "Thiên không",
		LuuHa:       "Lưu hà",
		DaiHao:      "Đại hao",
		TieuHao:     "Tiểu hao",
		ThienKhoi:   "Thiên khôi",
		ThienViet:   "Thiên việt",
		VanXuong:    "Văn xương",
		VanKhuc:     "Văn khúc",
		TaPhu:       "Tả phù",
		HuuBat:      "Hữu bật",
		ThienHinh:   "Thiên hình",
		HongLoan:    "Hồng loan",
		DaoHoa:      "Đào hoa",
		TamThai:     "Tam thai",
		BatToa:      "Bát tọa",
		AnQuang:     "Ân quang",
		ThienQuy:    "Thiên quý",
		LongTri:     "Long trì",
		PhuongCac:   "Phượng các",
		ThienHi:     "Thiên hỉ",
		ThaiPhu:     "Thai phụ",
		PhongCao:    "Phong cáo",
		ThienMa:     "Thiên mã",
		HoaCai:      "Hoa cái",
		CoThan:      "Cô thần",
		QuaTu:       "Quả tú",
		DauQuan:     "Đẩu quân",
		ThienQuan:   "Thiên quan",
		ThienPhuc:   "Thiên phúc",
		LNVanTinh:   "Lưu niên văn tinh",
		BacSi:       "Bác sĩ",
		ThienTru:    "Thiên trù",
		NguyetDuc:   "Nguyệt đức",
		ThienDuc:    "Thiên đức",
		ThienDieu:   "Thiên riêu",
		ThienY:      "Thiên y",
		QuocAn:      "Quốc ấn",
		DuongPhu:    "Đường phù",
		ThienTai:    "Thiên tài",
		ThienTho:    "Thiên thọ",
		ThienThuong: "Thiên thương",
		ThienSu:     "Thiên sứ",
		ThienKhoc:   "Thiên khốc",
		ThienHu:     "Thiên hư",
		ThienGiai:   "Thiên giải",
		DiaGiai:     "Địa giải",
		GiaiThan:    "Giải thần",
		TrietLo:     "Triệt",
		TuanKhong:   "Tuần",
	}

	Combinations = []StarCombination{
		{Name: "Tử Vi Gặp Triệt", Stars: []StarId{TuVi, TrietLo}, Methods: []CombinationMethod{Conjunction}, RequiredStars: []StarId{TuVi}},
		{Name: "Song Lộc Triều Viên", Stars: []StarId{LocTon, HoaLoc}, Methods: []CombinationMethod{Opposition}},
		{Name: "Tả Phù Hữu Bật", Stars: []StarId{TaPhu, HuuBat}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Lộc Mã Giao Trì", Stars: []StarId{LocTon, ThienMa}, Methods: []CombinationMethod{Opposition, Conjunction}, RequiredStars: []StarId{LocTon}},
		{Name: "Cô Thần Quả Tú", Stars: []StarId{CoThan, QuaTu}, Methods: []CombinationMethod{Conjunction, Trine}, RequiredStars: []StarId{CoThan, QuaTu}},
		{Name: "Ân Quang Thiên Quý", Stars: []StarId{AnQuang, ThienQuy}, Methods: []CombinationMethod{Conjunction, Trine}, RequiredStars: []StarId{AnQuang, ThienQuy}},
		{Name: "Tam Thai Bát Tọa", Stars: []StarId{TamThai, BatToa}, Methods: []CombinationMethod{Trine, Conjunction}, RequiredStars: []StarId{TamThai, BatToa}},
		{Name: "Tham Đà", Stars: []StarId{ThamLang, DaLa}, Methods: []CombinationMethod{Conjunction}, RequiredStars: []StarId{ThamLang, DaLa}},
		{Name: "Phủ Phùng Không Xứ #1", Stars: []StarId{ThienPhu, DiaKhong}, Methods: []CombinationMethod{Conjunction}, RequiredStars: []StarId{ThienPhu}},
		{Name: "Tướng Triệt #2", Stars: []StarId{TuongQuan, TrietLo}, Methods: []CombinationMethod{Conjunction}, RequiredStars: []StarId{TuongQuan}},
		{Name: "Đắc Nhị Không #2", Stars: []StarId{TuanKhong, DiaKhong}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Phủ Phùng Không Xứ #2", Stars: []StarId{ThienPhu, ThienKhong}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Phủ Tướng Triều Viên", Stars: []StarId{ThienTuong, ThienPhu}, Methods: []CombinationMethod{Trine}},
		{Name: "Đắc Nhị Không #1", Stars: []StarId{ThienKhong, DiaKhong}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Đắc Nhị Không #3", Stars: []StarId{ThienKhong, TuanKhong}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Phủ Phùng Không Xứ #3", Stars: []StarId{ThienPhu, TuanKhong}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Tướng Triệt #1", Stars: []StarId{ThienTuong, TrietLo}, Methods: []CombinationMethod{Conjunction}},
		{Name: "Mã Ngộ Lâm Quan", Stars: []StarId{ThienMa, LamQuan}, Methods: []CombinationMethod{Conjunction}},
		{Name: "Mã Ngộ Trường Sinh", Stars: []StarId{ThienMa, TruongSinh}, Methods: []CombinationMethod{Conjunction}},
		{Name: "Mã Ngộ Không Vong #1", Stars: []StarId{ThienMa, DiaKhong}, Methods: []CombinationMethod{Conjunction}},
		{Name: "Mã Ngộ Không Vong #2", Stars: []StarId{ThienMa, TuanKhong}, Methods: []CombinationMethod{Conjunction}},
		{Name: "Mã Ngộ Không Vong #3", Stars: []StarId{ThienMa, ThienKhong}, Methods: []CombinationMethod{Conjunction}},
		{Name: "Song Hỉ Lâm Môn", Stars: []StarId{HiThan, ThienHi}, Methods: []CombinationMethod{Trine}},

		{Name: "Hỏa Linh Hình Việt", Stars: []StarId{HoaTinh, LinhTinh, ThienHinh, ThienViet}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Linh Xương Đà Vũ", Stars: []StarId{LinhTinh, VanXuong, DaLa, VuKhuc}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Đào Hồng Hỉ", Stars: []StarId{DaoHoa, HongLoan, ThienHi}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Kình Quyền Kỵ", Stars: []StarId{KinhDuong, HoaQuyen, HoaKy}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Tam Hóa Liên Châu", Stars: []StarId{HoaLoc, HoaQuyen, HoaKhoa}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Cơ Cự Đồng", Stars: []StarId{ThienCo, CuMon, ThienDong}, Methods: []CombinationMethod{Trine}},
		{Name: "Âm Dương Lương", Stars: []StarId{ThaiDuong, ThaiAm, ThienLuong}, Methods: []CombinationMethod{Trine}},
		{Name: "Sát Phá Tham", Stars: []StarId{ThatSat, PhaQuan, ThamLang}, Methods: []CombinationMethod{Trine}},
		{Name: "Tham Linh Hỏa", Stars: []StarId{ThamLang, HoaTinh, LinhTinh}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Phá Không Kiếp", Stars: []StarId{PhaQuan, DiaKhong, DiaKhong}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Mã Khốc Khách", Stars: []StarId{ThienMa, ThienKhoc, DieuKhach}, Methods: []CombinationMethod{Conjunction}},
		{Name: "Đắc Tam Không", Stars: []StarId{ThienKhong, DiaKhong, TuanKhong}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Tứ Đức", Stars: []StarId{PhucDuc, ThienDuc, NguyetDuc}, Methods: []CombinationMethod{Trine}},

		{Name: "Tứ linh cái long hổ phượng", Stars: []StarId{ThanhLong, HoaCai, LongTri, PhuongCac}, Methods: []CombinationMethod{Conjunction, Trine}},

		{Name: "Thai Phục Vượng Tướng #1", Stars: []StarId{Thai, PhucBinh, DeVuong, ThienTuong}, Methods: []CombinationMethod{Opposition}},
		{Name: "Thai Phục Vượng Tướng #2", Stars: []StarId{Thai, PhucBinh, DeVuong, TuongQuan}, Methods: []CombinationMethod{Opposition}},
		{Name: "Hồng Không Cô Quả", Stars: []StarId{HongLoan, ThienKhong, CoThan, QuaTu}, Methods: []CombinationMethod{Opposition, Trine}},
		{Name: "Binh Hình Tướng Ấn", Stars: []StarId{PhucBinh, ThienHinh, TuongQuan, QuocAn}, Methods: []CombinationMethod{Conjunction, Trine}},
		{Name: "Tử Phủ Vũ Tướng", Stars: []StarId{TuVi, ThienPhu, VuKhuc, ThienTuong}, Methods: []CombinationMethod{Trine, Conjunction}},
		{Name: "Cơ Nguyệt Đồng Lương", Stars: []StarId{ThienCo, ThaiAm, ThienDong, ThienLuong}, Methods: []CombinationMethod{Trine, Conjunction}},

		{Name: "Vòng Âm Long Trực", Stars: []StarId{ThieuAm, LongDuc, TrucPhu}, Methods: []CombinationMethod{Trine}, CombinationType: TaiSuiCircle},
		{Name: "Vòng Thái Tuế", Stars: []StarId{ThaiTue, BachHo, QuanPhu}, Methods: []CombinationMethod{Trine}, CombinationType: TaiSuiCircle},
		{Name: "Vòng Đào Không Sát", Stars: []StarId{DaoHoa, ThienKhong, KiepSat}, Methods: []CombinationMethod{Trine}, CombinationType: TaiSuiCircle},
		{Name: "Vòng Tang Tuế Điếu", Stars: []StarId{TangMon, ThaiTue, DieuKhach}, Methods: []CombinationMethod{Trine}, CombinationType: TaiSuiCircle},

		{Name: "Vòng Sinh Vượng Mộ", Stars: []StarId{TruongSinh, DeVuong, Mo}, Methods: []CombinationMethod{Conjunction}, CombinationType: GrowthCircle},
		{Name: "Vòng Mộc Suy Tuyệt", Stars: []StarId{MocDuc, Suy, Tuyet}, Methods: []CombinationMethod{Conjunction}, CombinationType: GrowthCircle},
		{Name: "Vòng Thai Đới Bệnh", Stars: []StarId{Thai, QuanDoi, Benh}, Methods: []CombinationMethod{Conjunction}, CombinationType: GrowthCircle},
		{Name: "Vòng Lâm Dưỡng Tử", Stars: []StarId{LamQuan, Duong, Tu}, Methods: []CombinationMethod{Conjunction}, CombinationType: GrowthCircle},
	}
)

func Wraps(raw []int) []StarId {
	ids := make([]StarId, len(raw))

	for i, r := range raw {
		ids[i] = StarId(r)
	}

	return ids
}

func Raws(sis []StarId) []int {
	ids := make([]int, len(sis))

	for i, si := range sis {
		ids[i] = si.Raw()
	}

	return ids
}

func BulkGetRawStarIds(ss []*Star) []int {
	ids := make([]int, len(ss))

	for i, s := range ss {
		if id, ok := StarIds[s.Name]; ok {
			ids[i] = id.Raw()
		}
	}

	return ids
}
