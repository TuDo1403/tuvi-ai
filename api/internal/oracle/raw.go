// Package oracle parses committed cohoc golden fixtures and adapts them to a
// canonical comparable form for the differential. Test/tooling tier — it reads
// fixture files and is NOT part of the pure engine core.
package oracle

// RawChart is the cohoc response (only the fields the differential needs).
type RawChart struct {
	Info    RawInfo     `json:"Info"`
	Palaces []RawPalace `json:"Cac_cung"`
}

type RawInfo struct {
	AmDuong string `json:"AmDuong"` // "Dương Nam" / "Âm Nữ" / …
	VTMenh  int    `json:"VTMenh"`  // Mệnh's ChiCung
	Cuc2    int    `json:"Cuc2"`    // 2..6 → Bureau
	Nam     string `json:"Nam"`     // birth-year can-chi, e.g. "Canh Ngọ"
	Ngay    int    `json:"Ngay"`    // cohoc's computed lunar day
	Thang   int    `json:"Thang"`   // cohoc's computed lunar month
	Tuoi    int    `json:"Tuoi"`    // mụ age for the requested namHan
	Tuoi2   int    `json:"Tuoi2"`   // ordinary age for the requested namHan
	NamHan  string `json:"NamHan"`  // projection year can-chi, e.g. "Bính Ngọ"
}

type RawPalace struct {
	Name          string    `json:"Name"`
	ChiCung       int       `json:"ChiCung"`       // 0..11; canon.Branch = (ChiCung+8)%12
	SoCuc         int       `json:"SoCuc"`         // đại-hạn start age for this palace
	Tuan          int       `json:"Tuan"`          // 1 = natal Tuần here
	Triet         int       `json:"Triet"`         // 1 = natal Triệt here
	LuuTuan       int       `json:"LuuTuan"`       // 1 = annual Tuần here
	LuuTriet      int       `json:"LuuTriet"`      // 1 = annual Triệt here
	LuuDaiHan     int       `json:"LuuDaiHan"`     // cohoc emits 1 for every palace; not an active flag
	LuuDaiHanTen  string    `json:"LuuDaiHanTen"`  // active cycle label; "ĐV. Mệnh" marks selected palace
	LuuTieuHanTen string    `json:"LuuTieuHanTen"` // future minor-cycle oracle label
	ThangHan      int       `json:"ThangHan"`      // 1..12 monthly-period ring label
	TrangSinh     string    `json:"TrangSinh"`     // life-cycle stage name
	ChinhTinh     []RawStar `json:"ChinhTinh"`
	Saotot        []RawStar `json:"Saotot"`
	Saoxau        []RawStar `json:"Saoxau"`
}

type RawStar struct {
	Name   string `json:"Name"`   // Hán-Việt; an "L." prefix = lưu (flowing)
	Status string `json:"Status"` // M/V/Đ/B/H or ""
}

// Fixture is one committed golden chart: the input subject + cohoc's response.
type Fixture struct {
	Name  string   // file name
	Input RawInput `json:"input"`
	Cohoc RawChart `json:"cohoc"`
}

type RawInput struct {
	Year, Month, Day, Hour, Minute int
	Male, Solar                    bool
	NamHan                         int `json:"namHan"`
}
