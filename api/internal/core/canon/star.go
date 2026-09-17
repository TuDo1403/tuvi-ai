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

	// Lục sát (six harmful stars) — all Malefic
	StarKinhDuong
	StarDaLa
	StarDiaKhong
	StarDiaKiep
	StarHoaTinh
	StarLinhTinh

	// Phụ/cát tinh (support stars)
	StarVanXuong
	StarVanKhuc
	StarThienKhoi
	StarThienViet
	StarTaPhu
	StarHuuBat
	StarLocTon
	StarThienMa
	StarThienKhong
	StarCoThan
	StarQuaTu
	StarAnQuang
	StarThienQuy
	StarTamThai
	StarBatToa
	StarTieuHao
	StarDaiHao

	// Tạp/niên tinh (additional and yearly-cycle stars)
	StarTuongQuan
	StarPhucBinh
	StarThienHinh
	StarQuocAn
	StarDaoHoa
	StarHongLoan
	StarThienHi
	StarTangMon
	StarThienKhoc
	StarDieuKhach
	StarTuePha
	StarThienRieu
	StarThienY
	StarThienHu
	StarPhongCao
	StarThaiPhu
	StarThanhLong
	StarHoaCai
	StarLongTri
	StarPhuongCac
	StarThaiTue
	StarBachHo
	StarQuanPhu
	StarThieuAm
	StarLongDuc
	StarTrucPhu
	StarKiepSat
	StarPhucDuc
	StarThienDuc
	StarNguyetDuc
	StarThienQuan
	StarThienPhuc

	// vòng Bác Sĩ (those not already modeled by the existing phuTinh)
	StarBacSi
	StarLucSi
	StarTauThu
	StarPhiLiem
	StarHiThan        // Hỉ thần
	StarBenhPhu       // Bệnh phù
	StarQuanPhuOffice // Quan phủ (官府) — distinct from StarQuanPhu "Quan phù" (官符)

	// solitary / boundary stars
	StarThienSu     // Thiên sứ
	StarThienThuong // Thiên thương
	StarThienTho    // Thiên thọ
	StarThienTru    // Thiên trù
	StarThienTai    // Thiên tài
	StarThienLa     // Thiên la
	StarDiaVong     // Địa võng
	StarThienGiai   // Thiên giải
	StarDiaGiai     // Địa giải
	StarGiaiThan    // Giải thần
	StarLuuHa       // Lưu hà
	StarPhaToai     // Phá toái
	StarDauQuan     // Đẩu quân
	StarTuPhu       // Tử phù
	StarThieuDuong  // Thiếu dương
	StarDuongPhu    // Đường phù
	StarVanTinh     // Văn tinh
)
