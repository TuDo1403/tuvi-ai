package constant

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

// PalaceType behavior methods

// String returns the Vietnamese name of the palace type
func (pt PalaceType) String() string {
	names := map[PalaceType]string{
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

	if name, ok := names[pt]; ok {
		return name
	}
	return ""
}
