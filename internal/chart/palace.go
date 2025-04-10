package chart

import "fmt"

type Palace struct {
	Name          string  `json:"Name"`
	Than          int     `json:"Than"`
	SoCuc         int     `json:"SoCuc"`
	Tuan          int     `json:"Tuan"`
	Triet         int     `json:"Triet"`
	LuuTuan       int     `json:"LuuTuan"`
	LuuTriet      int     `json:"LuuTriet"`
	NChinhTinh    int     `json:"nChinhTinh"`
	MainStars     []Star  `json:"ChinhTinh"`
	NSaoTot       int     `json:"nSaoTot"`
	Saotot        []Star  `json:"Saotot"`
	NSaoXau       int     `json:"nSaoXau"`
	Saoxau        []Star  `json:"Saoxau"`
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

type PalaceType int

const (
	_              PalaceType = iota
	DestinyPalace             // Cung Menh
	WealthPalace              // Cung Tai
	ChildrenPalace            // Cung Tu
	TravelPalace              // Cung Thien Di
	ParentsPalace             // Cung Phu Mau
	SpousePalace              // Cung Phu The
	HealthPalace              // Cung Tat Ach
	CareerPalace              // Cung Quan Loc
	PropertyPalace            // Cung Dien Trach
	ServantsPalace            // Cung No Boc
	BrothersPalace            // Cung Huynh De
	BlessingPalace            // Cung Phuc Duc
)

var (
	PalaceNames = map[PalaceType]string{
		DestinyPalace:  "Mệnh",
		WealthPalace:   "Tài bạch",
		ChildrenPalace: "Tử tức",
		TravelPalace:   "Thiên di",
		ParentsPalace:  "Phụ mẫu",
		SpousePalace:   "Phu thê",
		HealthPalace:   "Tật ách",
		CareerPalace:   "Quan lộc",
		PropertyPalace: "Điền trạch",
		ServantsPalace: "Nô bộc",
		BrothersPalace: "Huynh đệ",
		BlessingPalace: "Phúc đức",
	}
	PalaceTypes = map[string]PalaceType{
		"Mệnh":       DestinyPalace,
		"Tài bạch":   WealthPalace,
		"Tử tức":     ChildrenPalace,
		"Thiên di":   TravelPalace,
		"Phụ mẫu":    ParentsPalace,
		"Phu thê":    SpousePalace,
		"Tật ách":    HealthPalace,
		"Quan lộc":   CareerPalace,
		"Điền trạch": PropertyPalace,
		"Nô bộc":     ServantsPalace,
		"Huynh đệ":   BrothersPalace,
		"Phúc đức":   BlessingPalace,
	}
)

func (pt PalaceType) String() string {
	if name, ok := PalaceNames[pt]; ok {
		return "Cung " + name
	}
	return ""
}

func (p *Palace) GetAllFixedStars() []*Star {
	stars := make([]*Star, p.NSaoTot+p.NSaoXau+p.NChinhTinh+1)
	counter := 0

	for i := 0; i < p.NSaoTot; i++ {
		stars[counter] = &p.Saotot[i]
		counter++
	}
	for i := 0; i < p.NSaoXau; i++ {
		stars[counter] = &p.Saoxau[i]
		counter++
	}
	for i := 0; i < p.NChinhTinh; i++ {
		stars[counter] = &p.MainStars[i]
		counter++
	}

	stars[counter] = &Star{
		Name: p.TrangSinh,
	}

	if p.Triet != 0 {
		fmt.Println("Triet:", p.Triet)
		stars = append(stars, &Star{
			Name: TrietLo.String(),
		})
	}
	if p.Tuan != 0 {
		stars = append(stars, &Star{
			Name: TuanKhong.String(),
		})
	}

	return stars
}
