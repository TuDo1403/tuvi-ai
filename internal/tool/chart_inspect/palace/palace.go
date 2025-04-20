package palace

import (
	"tuvi/internal/tool/chart_inspect/earth_branch"
	"tuvi/internal/tool/chart_inspect/star"
)

type Palace struct {
	Name          string           `json:"Name"`
	Than          int              `json:"Than"`
	DaiVan        int              `json:"SoCuc"`
	Tuan          int              `json:"Tuan"`
	Triet         int              `json:"Triet"`
	LuuTuan       int              `json:"LuuTuan"`
	LuuTriet      int              `json:"LuuTriet"`
	NChinhTinh    int              `json:"nChinhTinh"`
	MainStars     []star.Star      `json:"ChinhTinh"`
	NSaoTot       int              `json:"nSaoTot"`
	Saotot        []star.Star      `json:"Saotot"`
	NSaoXau       int              `json:"nSaoXau"`
	Saoxau        []star.Star      `json:"Saoxau"`
	TrangSinh     string           `json:"TrangSinh"`
	TrangSinhNH   int              `json:"TrangSinhNH"`
	NguyetVan     int              `json:"ThangHan"`
	LuuDaiHan     int              `json:"LuuDaiHan"`
	LuuDaiHanTen  string           `json:"LuuDaiHanTen"`
	LuuTieuHanTen string           `json:"LuuTieuHanTen"`
	LocNhap       *string          `json:"LocNhap,omitempty"`
	KyNhap        *string          `json:"KyNhap,omitempty"`
	QuyenNhap     *string          `json:"QuyenNhap,omitempty"`
	KhoaNhap      *string          `json:"KhoaNhap,omitempty"`
	TieuHan       earth_branch.Chi `json:"TieuHan"`
	CanCung       int              `json:"CanCung"`
	ChiCung       int              `json:"ChiCung"`
	NguHanhCung   int              `json:"NguHanhCung"`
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
	palaceNames = map[PalaceType]string{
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
)

func (pt PalaceType) String() string {
	if name, ok := palaceNames[pt]; ok {
		return "Cung " + name
	}
	return ""
}

func (p *Palace) GetFlyingStars() []star.Star {
	stars := make([]star.Star, 0)
	for i := 0; i < p.NSaoTot; i++ {
		if *p.Saotot[i].Type != star.FlyingStar {
			continue
		}
		stars = append(stars, p.Saotot[i])
	}

	for i := 0; i < p.NSaoXau; i++ {
		if *p.Saoxau[i].Type != star.FlyingStar {
			continue
		}

		stars = append(stars, p.Saoxau[i])

	}
	return stars
}

func (p *Palace) GetFixedStars() []star.Star {
	stars := make([]star.Star, 0)
	for i := 0; i < p.NSaoTot; i++ {
		if *p.Saotot[i].Type == star.FlyingStar {
			continue
		}
		stars = append(stars, p.Saotot[i])
	}

	for i := 0; i < p.NSaoXau; i++ {
		if *p.Saoxau[i].Type == star.FlyingStar {
			continue
		}

		stars = append(stars, p.Saoxau[i])

	}
	for i := 0; i < p.NChinhTinh; i++ {
		stars = append(stars, p.MainStars[i])

	}

	stars = append(stars, star.Star{
		Name: p.TrangSinh,
	})

	if p.NChinhTinh == 0 {
		stars = append(stars, star.Vcd)
	}

	if p.Triet != 0 {
		stars = append(stars, star.Triet)
	}
	if p.Tuan != 0 {
		stars = append(stars, star.Tuan)
	}

	return stars
}
