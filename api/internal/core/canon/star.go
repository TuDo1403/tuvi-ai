package canon

// StarID constants. StarNone is the zero sentinel. The 14 chính tinh are listed
// in their two placement families (Tử Vi group, then Thiên Phủ group); the rest
// of the catalog is appended in M1c-2.
const (
	StarNone StarID = iota

	// Tử Vi group (chính tinh)
	StarTuVi
	StarThienCo
	StarThaiDuong
	StarVuKhuc
	StarThienDong
	StarLiemTrinh

	// Thiên Phủ group (chính tinh)
	StarThienPhu
	StarThaiAm
	StarThamLang
	StarCuMon
	StarThienTuong
	StarThienLuong
	StarThatSat
	StarPhaQuan
)
