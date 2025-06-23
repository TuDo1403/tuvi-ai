package chart

// models.go - Pure data structures and type definitions
// No methods or business logic - just clean type definitions

// UserInfo represents user birth information for chart generation
type UserInfo struct {
	Solar         int
	Male          int
	EarthlyBranch int
	Hour          int
	Minute        int
	Day           int
	Month         int
	Year          int
	TargetYear    int
}

// Star represents a TuVi astrological star
type Star struct {
	Name      string      `json:"Name"`
	Element   Element     `json:"NguHanh"`
	Type      *StarType   `json:"Type,omitempty"`
	Highlight *int        `json:"Highline,omitempty"`
	Status    *StarStatus `json:"Status,omitempty"`
}

// StarType categorizes stars as fixed or flying
type StarType int

const (
	_ StarType = iota + 2
	FixedStar
	_ StarType = iota + 3
	FlyingStar
)

// StarStatus represents the positional status of a star
type StarStatus string

// Palace represents a house/palace in the TuVi chart
type Palace struct {
	Name           string        `json:"Name"`
	Body           int           `json:"Than"`
	DecadePeriod   int           `json:"SoCuc"`
	Patrol         int           `json:"Tuan"`  // Tuần (巡) - Unstable/wandering energy
	Withdrawal     int           `json:"Triet"` // Triệt (撤) - Energy being withdrawn/removed
	FlowingDecade  int           `json:"LuuTuan"`
	FlowingDestroy int           `json:"LuuTriet"`
	NumMainStars   int           `json:"nChinhTinh"`
	MainStars      []Star        `json:"ChinhTinh"`
	NumGoodStars   int           `json:"nSaoTot"`
	GoodStars      []Star        `json:"Saotot"`
	NumBadStars    int           `json:"nSaoXau"`
	BadStars       []Star        `json:"Saoxau"`
	LifeCycle      string        `json:"TrangSinh"`
	LifeCycleElem  int           `json:"TrangSinhNH"`
	MonthlyPeriod  int           `json:"ThangHan"`
	FlowingDecadeP int           `json:"LuuDaiHan"`
	FlowingDecadeN string        `json:"LuuDaiHanTen"`
	FlowingYearlyN string        `json:"LuuTieuHanTen"`
	WealthIn       *string       `json:"LocNhap,omitempty"`
	TabooIn        *string       `json:"KyNhap,omitempty"`
	PowerIn        *string       `json:"QuyenNhap,omitempty"`
	FameIn         *string       `json:"KhoaNhap,omitempty"`
	YearlyPeriod   EarthlyBranch `json:"TieuHan"`
	PalaceStem     int           `json:"CanCung"`
	PalaceBranch   int           `json:"ChiCung"`
	PalaceElement  int           `json:"NguHanhCung"`
}

// PalaceType represents the 12 different palace types in TuVi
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

// Star combination types are defined in combinations.go

// Chart represents a processed TuVi chart
type Chart struct {
	Info     ChartInfo
	Palaces  []Palace
	UserInfo UserInfo
}

// ChartInfo represents processed chart metadata and calculations
type ChartInfo struct {
	YinYang           string
	AscendantPos      int
	YearlyStem        int
	YearlyBranch      int
	Division          int
	HourStemBranch    string
	DayStemBranch     int
	DayStemBranchStr  string
	DayStemBranchElem int
	MonthStemBranch   string
	MonthStemBranchEl int
	Time              string
	Day               int
	Month             int
	Year              string
	MonthlyPeriod     string
	Division2         int
	LunarAge          int
	SolarAge          int
	YearlyPeriod      string
	YearlyPeriodElem  int
	Fate              string
	FateElem          int
	DestinyFate       string
	SelfElement       Element
	DestinyRuler      string
	BodyRuler         string
	FateStarRuler     string
	MysticalPoint     string
	PalacePoint       string
	ReceptionPalace   string
	OriginalBody      string
}

// ChartDetails and ChartRequest are defined in calculator.go and client.go respectively

// RawChartData represents the raw JSON response from the external API
type RawChartData struct {
	Info struct {
		YinYang           string  `json:"AmDuong"`
		AscendantPos      int     `json:"VTMenh"`
		YearlyStem        int     `json:"CanNam"`
		YearlyBranch      int     `json:"ChiNam"`
		Division          int     `json:"SoCuc"`
		HourStemBranch    string  `json:"GioCC"`
		DayStemBranch     int     `json:"GioCCNH"`
		DayStemBranchStr  string  `json:"NgayCC"`
		DayStemBranchElem int     `json:"NgayCCNH"`
		MonthStemBranch   string  `json:"ThangCC"`
		MonthStemBranchEl int     `json:"ThangCCNH"`
		Time              string  `json:"Gio"`
		Day               int     `json:"Ngay"`
		Month             int     `json:"Thang"`
		Year              string  `json:"Nam"`
		MonthlyPeriod     string  `json:"NguyetHan"`
		Division2         int     `json:"Cuc2"`
		LunarAge          int     `json:"Tuoi"`
		SolarAge          int     `json:"Tuoi2"`
		YearlyPeriod      string  `json:"NamHan"`
		YearlyPeriodElem  int     `json:"NguHanhHan"`
		Fate              string  `json:"Cuc"`
		FateElem          int     `json:"CucNH"`
		DestinyFate       string  `json:"MenhCuc"`
		SelfElement       Element `json:"MenhCuc2"`
		DestinyRuler      string  `json:"ChuMenh"`
		BodyRuler         string  `json:"ChuThan"`
		FateStarRuler     string  `json:"SaoChuCuc"`
		MysticalPoint     string  `json:"DiemHuyenKhi"`
		PalacePoint       string  `json:"DiemCungKhi"`
		ReceptionPalace   string  `json:"LaiNhanCung"`
		OriginalBody      string  `json:"NguyenThan"`
	} `json:"Info"`
	Palaces []Palace `json:"Cac_cung"`
}
