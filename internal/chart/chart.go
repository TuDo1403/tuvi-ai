package chart

type Sao struct {
	Name     string `json:"Name"`
	NguHanh  int    `json:"NguHanh"`
	Type     *int   `json:"Type,omitempty"`
	Highline *int   `json:"Highline,omitempty"`
	Status   string `json:"Status",omitempty`
}

type Cung struct {
	Name          string  `json:"Name"`
	Than          int     `json:"Than"`
	SoCuc         int     `json:"SoCuc"`
	Tuan          int     `json:"Tuan"`
	Triet         int     `json:"Triet"`
	LuuTuan       int     `json:"LuuTuan"`
	LuuTriet      int     `json:"LuuTriet"`
	NChinhTinh    int     `json:"nChinhTinh"`
	ChinhTinh     []Sao   `json:"ChinhTinh"`
	NSaoTot       int     `json:"nSaoTot"`
	Saotot        []Sao   `json:"Saotot"`
	NSaoXau       int     `json:"nSaoXau"`
	Saoxau        []Sao   `json:"Saoxau"`
	TrangSinh     string  `json:"TrangSinh"`
	TrangSinhNH   int     `json:"TrangSinhNH"`
	ThangHan      int     `json:"ThangHan"`
	LuuDaiHan     int     `json:"LuuDaiHan"`
	LuuDaiHanTen  string  `json:"LuuDaiHanTen"`
	LuuTieuHanTen string  `json:"LuuTieuHanTen"`
	LocNhap       *string `json:"LocNhap,omitempty"`
	KyNhap        *string `json:"KyNhap,omitempty"`
	QuyenNhap     *string `json:"QuyenNhap,omitempty"`
	KhoaNhap      *string `json:"KhoaNhap,omitempty"`
	TieuHan       string  `json:"TieuHan"`
	CanCung       int     `json:"CanCung"`
	ChiCung       int     `json:"ChiCung"`
	NguHanhCung   int     `json:"NguHanhCung"`
}

type Chart struct {
	Info struct {
		AmDuong      string      `json:"AmDuong"`
		VTMenh       int         `json:"VTMenh"`
		CanNam       int         `json:"CanNam"`
		ChiNam       int         `json:"ChiNam"`
		SoCuc        int         `json:"SoCuc"`
		GioCC        string      `json:"GioCC"`
		GioCCNH      int         `json:"GioCCNH"`
		NgayCC       string      `json:"NgayCC"`
		NgayCCNH     int         `json:"NgayCCNH"`
		ThangCC      string      `json:"ThangCC"`
		ThangCCNH    int         `json:"ThangCCNH"`
		Gio          string      `json:"Gio"`
		Ngay         int         `json:"Ngay"`
		Thang        int         `json:"Thang"`
		Nam          string      `json:"Nam"`
		NguyetHan    string      `json:"NguyetHan"`
		Cuc2         int         `json:"Cuc2"`
		TuoiAm       int         `json:"Tuoi"`
		TuoiDuong    int         `json:"Tuoi2"`
		NamHan       string      `json:"NamHan"`
		NguHanhHan   int         `json:"NguHanhHan"`
		Cuc          string      `json:"Cuc"`
		CucNH        int         `json:"CucNH"`
		MenhCuc      string      `json:"MenhCuc"`
		MenhCuc2     int         `json:"MenhCuc2"`
		ChuMenh      string      `json:"ChuMenh"`
		ChuThan      string      `json:"ChuThan"`
		SaoChuCuc    string      `json:"SaoChuCuc"`
		DiemHuyenKhi string      `json:"DiemHuyenKhi"`
		DiemCungKhi  string      `json:"DiemCungKhi"`
		LaiNhanCung  string      `json:"LaiNhanCung"`
		NguyenThan   string      `json:"NguyenThan"`
		CsrfToken    *string     `json:"csrfToken,omitempty"`
		Note         string      `json:"Note"`
		Slug         interface{} `json:"Slug"`
	} `json:"Info"`
	Cung []Cung `json:"Cac_cung"`
}

var (
	positions = []string{
		"Tý",
		"Sửu",
		"Dần",
		"Mão",
		"Thìn",
		"Tỵ",
		"Ngọ",
		"Mùi",
		"Thân",
		"Dậu",
		"Tuất",
		"Hợi",
	}
)

func (c *Chart) GetTamHop() {

}
