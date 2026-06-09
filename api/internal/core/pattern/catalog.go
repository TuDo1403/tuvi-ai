package pattern

import (
	"strings"

	"github.com/samber/lo"

	"tuvi/internal/core/canon"
)

var defaultDefinitions = []Definition{
	sourceDefinition(ID("song_loc_trieu_vien"), "Song Lộc Triều Viên", []Requirement{StarRequirement(canon.StarLocTon), TransformRequirement(canon.TransformLoc)}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("ta_phu_huu_bat"), "Tả Phù Hữu Bật", []canon.StarID{canon.StarTaPhu, canon.StarHuuBat}, nil, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("loc_ma_giao_tri"), "Lộc Mã Giao Trì", []canon.StarID{canon.StarLocTon, canon.StarThienMa}, []Requirement{FocusStarRequirement(canon.StarLocTon)}, nil, RelationConjunction, RelationOpposition),
	sourceStarDefinition(ID("co_than_qua_tu"), "Cô Thần Quả Tú", []canon.StarID{canon.StarCoThan, canon.StarQuaTu}, []Requirement{FocusAnyStarRequirement(canon.StarCoThan, canon.StarQuaTu)}, nil, RelationConjunction, RelationTriad),
	focusAnchored(sourceStarDefinition(ID("an_quang_thien_quy"), "Ân Quang Thiên Quý", []canon.StarID{canon.StarAnQuang, canon.StarThienQuy}, []Requirement{FocusAnyStarRequirement(canon.StarAnQuang, canon.StarThienQuy)}, nil, RelationConjunction, RelationTriad)),
	sourceStarDefinition(ID("tam_thai_bat_toa"), "Tam Thai Bát Tọa", []canon.StarID{canon.StarTamThai, canon.StarBatToa}, []Requirement{FocusAnyStarRequirement(canon.StarTamThai, canon.StarBatToa)}, nil, RelationTriad, RelationConjunction, RelationOpposition),

	vcdExaltedDefinition(ID("vcd_dia_khong_dac_dia_hop_hanh_voi_menh"), "VCD Địa không Đắc Địa hợp hành với mệnh", canon.StarDiaKhong),
	focusAnchored(sourceStarDefinition(ID("thien_phu_song_hao_tieu_hao"), "Thiên phủ song hao", []canon.StarID{canon.StarThienPhu, canon.StarTieuHao}, []Requirement{FocusStarRequirement(canon.StarThienPhu)}, nil, RelationOpposition, RelationTriad, RelationConjunction)),
	focusAnchored(sourceStarDefinition(ID("thien_phu_song_hao_dai_hao"), "Thiên phủ song hao", []canon.StarID{canon.StarThienPhu, canon.StarDaiHao}, []Requirement{FocusStarRequirement(canon.StarThienPhu)}, nil, RelationConjunction, RelationTriad, RelationOpposition)),
	vcdExaltedDefinition(ID("vcd_dia_kiep_dac_dia_hop_hanh_voi_menh"), "VCD Địa kiếp Đắc Địa hợp hành với mệnh", canon.StarDiaKiep),
	vcdExaltedDefinition(ID("vcd_kinh_duong_dac_dia_hop_hanh_voi_menh"), "VCD Kình dương Đắc Địa hợp hành với mệnh", canon.StarKinhDuong),
	vcdExaltedDefinition(ID("vcd_da_la_dac_dia_hop_hanh_voi_menh"), "VCD Đà la Đắc Địa hợp hành với mệnh", canon.StarDaLa),
	vcdExaltedDefinition(ID("vcd_linh_tinh_dac_dia_hop_hanh_voi_menh"), "VCD Linh tinh Đắc Địa hợp hành với mệnh", canon.StarLinhTinh),
	vcdExaltedDefinition(ID("vcd_hoa_tinh_dac_dia_hop_hanh_voi_menh"), "VCD Hỏa tinh Đắc Địa hợp hành với mệnh", canon.StarHoaTinh),
	vcdDefinition(ID("vcd_dac_nhi_khong_tuan_dia_khong"), "VCD Đắc Nhị Không", []Requirement{EmptyMajorPalaceRequirement(), MarkerRequirement(canon.MarkerTuan), StarRequirement(canon.StarDiaKhong)}, RelationConjunction, RelationTriad),
	vcdDefinition(ID("vcd_dac_nhi_khong_thien_khong_dia_khong"), "VCD Đắc Nhị Không", []Requirement{EmptyMajorPalaceRequirement(), StarRequirement(canon.StarThienKhong), StarRequirement(canon.StarDiaKhong)}, RelationConjunction, RelationTriad),
	vcdDefinition(ID("vcd_dac_nhi_khong_thien_khong_tuan"), "VCD Đắc Nhị Không", []Requirement{EmptyMajorPalaceRequirement(), StarRequirement(canon.StarThienKhong), MarkerRequirement(canon.MarkerTuan)}, RelationConjunction, RelationTriad),

	sourceStarDefinition(ID("tang_mon_ngo_hoa"), "Tang Môn Ngộ Hỏa", []canon.StarID{canon.StarTangMon, canon.StarHoaTinh}, []Requirement{FocusStarRequirement(canon.StarTangMon)}, nil, RelationTriad),
	sourceStarDefinition(ID("dao_hoa_ngo_thien_khong"), "Đào Hoa Ngộ Thiên Không", []canon.StarID{canon.StarDaoHoa, canon.StarThienKhong}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("dao_hong_hi"), "Đào Hồng Hỉ", []canon.StarID{canon.StarDaoHoa, canon.StarHongLoan, canon.StarThienHi}, nil, nil, RelationConjunction, RelationTriad),
	sourceDefinition(ID("kinh_quyen_ky"), "Kình Quyền Kỵ", []Requirement{StarRequirement(canon.StarKinhDuong), TransformRequirement(canon.TransformQuyen), TransformRequirement(canon.TransformKy)}, nil, nil, RelationConjunction, RelationTriad),
	sourceDefinition(ID("tam_hoa_lien_chau"), "Tam Hóa Liên Châu", []Requirement{TransformRequirement(canon.TransformLoc), TransformRequirement(canon.TransformQuyen), TransformRequirement(canon.TransformKhoa)}, nil, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("linh_xuong_da_vu"), "Linh Xương Đà Vũ", []canon.StarID{canon.StarLinhTinh, canon.StarVanXuong, canon.StarDaLa, canon.StarVuKhuc}, nil, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("thien_quan_thien_phuc"), "Thiên Quan Thiên Phúc", []canon.StarID{canon.StarThienQuan, canon.StarThienPhuc}, nil, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("rieu_y"), "Riêu Y", []canon.StarID{canon.StarThienRieu, canon.StarThienY}, []Requirement{FocusAnyStarRequirement(canon.StarThienRieu, canon.StarThienY)}, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("khoc_hu"), "Khốc Hư", []canon.StarID{canon.StarThienKhoc, canon.StarThienHu}, []Requirement{FocusAnyStarRequirement(canon.StarThienKhoc, canon.StarThienHu)}, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("khong_kiep"), "Không Kiếp", []canon.StarID{canon.StarDiaKhong, canon.StarDiaKiep}, nil, nil, RelationConjunction, RelationTriad),
	sourceDefinition(ID("menh_khong_than_kiep"), "Mệnh Không Thân Kiếp", []Requirement{FocusRoleRequirement(canon.RoleSelf), RoleStarRequirement(canon.RoleSelf, canon.StarDiaKhong), BodySeatStarRequirement(canon.StarDiaKiep)}, nil, nil, RelationConjunction),

	vcdDefinition(ID("vcd_dac_tam_khong"), "VCD Đắc Tam Không", []Requirement{EmptyMajorPalaceRequirement(), StarRequirement(canon.StarThienKhong), StarRequirement(canon.StarDiaKhong), MarkerRequirement(canon.MarkerTuan)}, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("hoa_linh_hinh_viet"), "Hỏa Linh Hình Việt", []canon.StarID{canon.StarHoaTinh, canon.StarLinhTinh, canon.StarThienHinh, canon.StarThienViet}, nil, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("tu_duc"), "Tứ Đức", []canon.StarID{canon.StarPhucDuc, canon.StarThienDuc, canon.StarNguyetDuc}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("binh_hinh_tuong_an"), "Binh Hình Tướng Ấn", []canon.StarID{canon.StarPhucBinh, canon.StarThienHinh, canon.StarTuongQuan, canon.StarQuocAn}, nil, nil, RelationConjunction, RelationTriad),

	phanViKyCach(sourceStarDefinition(ID("pha_khong_kiep"), "Phá Không Kiếp", []canon.StarID{canon.StarPhaQuan, canon.StarDiaKhong, canon.StarDiaKiep}, []Requirement{FocusStarRequirement(canon.StarPhaQuan)}, nil, RelationConjunction, RelationTriad), "Phá Quân Không Kiếp phản vi kỳ cách", "Phá Không Kiếp luận tốt xấu"),
	phanViKyCach(focusAnchored(sourceStarDefinition(ID("tham_linh_tinh"), "Tham Linh Hỏa", []canon.StarID{canon.StarThamLang, canon.StarLinhTinh}, []Requirement{FocusStarRequirement(canon.StarThamLang)}, nil, RelationConjunction, RelationTriad)), "Tham Linh Hỏa phản vi kỳ cách", "Tham Lang Linh Tinh cách cục"),
	phanViKyCach(focusAnchored(sourceStarDefinition(ID("tham_hoa_tinh"), "Tham Linh Hỏa", []canon.StarID{canon.StarThamLang, canon.StarHoaTinh}, []Requirement{FocusStarRequirement(canon.StarThamLang)}, nil, RelationConjunction, RelationTriad)), "Tham Hỏa phản vi kỳ cách", "Tham Lang Hỏa Tinh cách cục"),

	sourceStarDefinition(ID("tham_da"), "Tham Đà", []canon.StarID{canon.StarThamLang, canon.StarDaLa}, nil, nil, RelationConjunction),
	sourceDefinition(ID("khuc_xuong_ngo_ky_van_khuc"), "Khúc Xương Ngộ Kỵ", []Requirement{StarRequirement(canon.StarVanKhuc), TransformRequirement(canon.TransformKy)}, nil, nil, RelationConjunction),
	sourceDefinition(ID("khuc_xuong_ngo_ky_van_xuong"), "Khúc Xương Ngộ Kỵ", []Requirement{StarRequirement(canon.StarVanXuong), TransformRequirement(canon.TransformKy)}, nil, nil, RelationConjunction),
	sourceDefinition(ID("tu_vi_gap_triet"), "Tử Vi Gặp Triệt", []Requirement{StarRequirement(canon.StarTuVi), MarkerRequirement(canon.MarkerTriet)}, nil, nil, RelationConjunction),
	sourceDefinition(ID("tuong_quan_triet"), "Tướng Triệt", []Requirement{StarRequirement(canon.StarTuongQuan), MarkerRequirement(canon.MarkerTriet)}, nil, nil, RelationConjunction),
	sourceDefinition(ID("thien_tuong_triet"), "Tướng Triệt", []Requirement{StarRequirement(canon.StarThienTuong), MarkerRequirement(canon.MarkerTriet)}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("luong_tuong"), "Lưỡng tướng", []canon.StarID{canon.StarThienTuong, canon.StarTuongQuan}, []Requirement{FocusAnyStarRequirement(canon.StarThienTuong, canon.StarTuongQuan)}, nil, RelationConjunction, RelationTriad),
	sourceStarDefinition(ID("luong_khuc"), "Lưỡng Khúc", []canon.StarID{canon.StarVanKhuc, canon.StarVuKhuc}, []Requirement{FocusAnyStarRequirement(canon.StarVanKhuc, canon.StarVuKhuc)}, nil, RelationConjunction, RelationTriad),

	sourceDefinition(ID("ma_ngo_khong_vong_tuan"), "Mã Ngộ Không Vong", []Requirement{StarRequirement(canon.StarThienMa), MarkerRequirement(canon.MarkerTuan)}, nil, nil, RelationConjunction),
	sourceDefinition(ID("ma_ngo_triet"), "Mã Ngộ Triệt", []Requirement{StarRequirement(canon.StarThienMa), MarkerRequirement(canon.MarkerTriet)}, nil, nil, RelationConjunction),
	sourceDefinition(ID("ma_ngo_lam_quan"), "Mã Ngộ Lâm Quan", []Requirement{StarRequirement(canon.StarThienMa), LifeStageRequirement(canon.LifeOffice)}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("ma_tang"), "Mã Tang", []canon.StarID{canon.StarThienMa, canon.StarTangMon}, nil, nil, RelationConjunction),
	sourceDefinition(ID("phu_phung_khong_xu_tuan"), "Phủ Phùng Không Xứ", []Requirement{StarRequirement(canon.StarThienPhu), MarkerRequirement(canon.MarkerTuan)}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("phu_phung_khong_xu_dia_khong"), "Phủ Phùng Không Xứ", []canon.StarID{canon.StarThienPhu, canon.StarDiaKhong}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("phu_phung_khong_xu_thien_khong"), "Phủ Phùng Không Xứ", []canon.StarID{canon.StarThienPhu, canon.StarThienKhong}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("ma_ngo_khong_vong_dia_khong"), "Mã Ngộ Không Vong", []canon.StarID{canon.StarThienMa, canon.StarDiaKhong}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("ma_ngo_khong_vong_thien_khong"), "Mã Ngộ Không Vong", []canon.StarID{canon.StarThienMa, canon.StarThienKhong}, nil, nil, RelationConjunction),
	sourceDefinition(ID("ma_ngo_truong_sinh"), "Mã Ngộ Trường Sinh", []Requirement{StarRequirement(canon.StarThienMa), LifeStageRequirement(canon.LifeBirth)}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("ma_khoc_khach"), "Mã Khốc Khách", []canon.StarID{canon.StarThienMa, canon.StarThienKhoc, canon.StarDieuKhach}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("tu_linh_cai_long_ho_phuong"), "Tứ linh cái long hổ phượng", []canon.StarID{canon.StarThanhLong, canon.StarHoaCai, canon.StarLongTri, canon.StarPhuongCac}, nil, nil, RelationConjunction, RelationTriad),

	sourceDefinition(ID("thai_phuc_vuong_tuong_thien_tuong"), "Thai Phục Vượng Tướng", []Requirement{LifeStageRequirement(canon.LifeConceive), StarRequirement(canon.StarPhucBinh), LifeStageRequirement(canon.LifePeak), StarRequirement(canon.StarThienTuong)}, nil, nil, RelationOpposition),
	sourceDefinition(ID("thai_phuc_vuong_tuong_tuong_quan"), "Thai Phục Vượng Tướng", []Requirement{LifeStageRequirement(canon.LifeConceive), StarRequirement(canon.StarPhucBinh), LifeStageRequirement(canon.LifePeak), StarRequirement(canon.StarTuongQuan)}, nil, nil, RelationOpposition),
	sourceStarDefinition(ID("hong_khong_co_qua"), "Hồng Không Cô Quả", []canon.StarID{canon.StarHongLoan, canon.StarThienKhong, canon.StarCoThan, canon.StarQuaTu}, nil, nil, RelationOpposition, RelationTriad),
	sourceStarDefinition(ID("song_hao"), "Song Hao", []canon.StarID{canon.StarDaiHao, canon.StarTieuHao}, []Requirement{FocusAnyStarRequirement(canon.StarDaiHao, canon.StarTieuHao)}, nil, RelationOpposition, RelationTriad),
	sourceStarDefinition(ID("thai_phu_phong_cao"), "Thai Phụ Phong Cáo", []canon.StarID{canon.StarThaiPhu, canon.StarPhongCao}, []Requirement{FocusAnyStarRequirement(canon.StarThaiPhu, canon.StarPhongCao)}, nil, RelationOpposition, RelationTriad),

	sourceStarDefinition(ID("co_cu_dong"), "Cơ Cự Đồng", []canon.StarID{canon.StarThienCo, canon.StarCuMon, canon.StarThienDong}, nil, nil, RelationTriad),
	sourceDefinition(ID("dong_luong_dac_cach_dan_than"), "Đồng Lương Đắc Cách Dần Thân", []Requirement{FocusBranchRequirement(canon.BranchDan, canon.BranchThan), StarRequirement(canon.StarThienDong), StarRequirement(canon.StarThienLuong)}, nil, nil, RelationConjunction),
	sourceStarDefinition(ID("cu_nhat"), "Cự Nhật", []canon.StarID{canon.StarCuMon, canon.StarThaiDuong}, nil, nil, RelationTriad),
	requiresKnowledge(sourceDefinition(ID("cu_nhat_dan"), "Cự Nhật Dần", []Requirement{FocusBranchRequirement(canon.BranchDan), StarRequirement(canon.StarCuMon), StarRequirement(canon.StarThaiDuong)}, nil, nil, RelationConjunction), "Cự Nhật Dần", "Cự Môn Thái Dương tại Dần"),
	requiresKnowledge(sourceDefinition(ID("nhat_nguyet_dong_tranh_suu_mui"), "Nhật Nguyệt Đồng Tranh Sửu Mùi", []Requirement{FocusBranchRequirement(canon.BranchSuu, canon.BranchMui), StarRequirement(canon.StarThaiDuong), StarRequirement(canon.StarThaiAm)}, nil, nil, RelationConjunction), "Nhật Nguyệt đồng tranh Sửu Mùi", "Thái Dương Thái Âm đồng cung Sửu Mùi"),
	requiresKnowledge(sourceDefinition(ID("thai_am_cu_hoi"), "Thái Âm Cư Hợi", []Requirement{FocusBranchRequirement(canon.BranchHoi), StarRequirement(canon.StarThaiAm)}, nil, nil, RelationConjunction), "Thái Âm cư Hợi", "Thái Âm tại Hợi"),
	sourceDefinition(ID("liem_tham_ty_hoi"), "Liêm Tham Tỵ Hợi", []Requirement{FocusBranchRequirement(canon.BranchTi, canon.BranchHoi), StarRequirement(canon.StarLiemTrinh), StarRequirement(canon.StarThamLang)}, nil, nil, RelationConjunction),
	withKnowledgeProfile(requiresKnowledge(sourceDefinition(ID("liem_trinh_hoa_ky"), "Liêm Trinh Hóa Kỵ", []Requirement{StarTransformRequirement(canon.StarLiemTrinh, canon.TransformKy)}, []Requirement{FocusStarRequirement(canon.StarLiemTrinh)}, nil, RelationConjunction, RelationOpposition), "Liêm Trinh Hóa Kỵ", "Liêm Trinh Hóa Kỵ đồng cung xung chiếu"), liemTrinhHoaKyProfile()),
	withKnowledgeProfile(requiresKnowledge(sourceDefinition(ID("menh_tai_quan_am_khong_vong"), "Mệnh Tài Quan Ám Không Vong", []Requirement{FocusRoleRequirement(canon.RoleSelf), NonEmptyMajorPalaceRequirement(), MarkerRequirement(canon.MarkerTuan), StarRequirement(canon.StarDiaKhong), StarRequirement(canon.StarThienKhong)}, nil, nil, RelationTriad), "Mệnh Tài Quan ám Không Vong", "Mệnh Tài Quan Tuần Địa Không Thiên Không không vô chính diệu"), khongVongProfile()),
	sourceStarDefinition(PatternSatPhaTham, "Sát Phá Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang}, nil, []Requirement{FocusStarRequirement(canon.StarVuKhuc), FocusStarRequirement(canon.StarLiemTrinh), FocusStarRequirement(canon.StarTuVi)}, RelationTriad),
	sourceStarDefinition(ID("dao_hong_sat_pha_tham"), "Đào Hồng Sát Phá Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang, canon.StarDaoHoa}, nil, []Requirement{FocusStarRequirement(canon.StarVuKhuc), FocusStarRequirement(canon.StarLiemTrinh), FocusStarRequirement(canon.StarTuVi)}, RelationTriad),
	sourceStarDefinition(ID("sat_pha_liem_tham"), "Sát Phá Liêm Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang, canon.StarLiemTrinh}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("dao_hong_sat_pha_liem_tham"), "Đào Hồng Sát Phá Liêm Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang, canon.StarLiemTrinh, canon.StarDaoHoa}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("phu_tuong_trieu_vien"), "Phủ Tướng Triều Viên", []canon.StarID{canon.StarThienTuong, canon.StarThienPhu}, nil, []Requirement{FocusStarRequirement(canon.StarTuVi), FocusStarRequirement(canon.StarVuKhuc), FocusStarRequirement(canon.StarLiemTrinh)}, RelationTriad),
	sourceStarDefinition(ID("am_duong_luong"), "Âm Dương Lương", []canon.StarID{canon.StarThaiDuong, canon.StarThaiAm, canon.StarThienLuong}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("tu_phu_vu_tuong"), "Tử Phủ Vũ Tướng", []canon.StarID{canon.StarTuVi, canon.StarThienPhu, canon.StarVuKhuc, canon.StarThienTuong}, nil, nil, RelationTriad, RelationConjunction),
	sourceStarDefinition(ID("co_nguyet_dong_luong"), "Cơ Nguyệt Đồng Lương", []canon.StarID{canon.StarThienCo, canon.StarThaiAm, canon.StarThienDong, canon.StarThienLuong}, nil, nil, RelationTriad, RelationConjunction),

	sourceStarDefinition(ID("loc_ton_circle"), "Lộc Tồn", []canon.StarID{canon.StarLocTon}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("thai_tue"), "Thái Tuế", []canon.StarID{canon.StarThaiTue, canon.StarBachHo, canon.StarQuanPhu}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("am_long_truc"), "Âm Long Trực", []canon.StarID{canon.StarThieuAm, canon.StarLongDuc, canon.StarTrucPhu}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("dao_khong_sat"), "Đào Không Sát", []canon.StarID{canon.StarDaoHoa, canon.StarThienKhong, canon.StarKiepSat}, nil, nil, RelationTriad),
	sourceStarDefinition(ID("tang_tue_dieu"), "Tang Tuế Điếu", []canon.StarID{canon.StarTangMon, canon.StarTuePha, canon.StarDieuKhach}, nil, nil, RelationTriad),
	sourceDefinition(ID("sinh_vuong_mo"), "Sinh Vượng Mộ", []Requirement{LifeStageRequirement(canon.LifeBirth), LifeStageRequirement(canon.LifePeak), LifeStageRequirement(canon.LifeTomb)}, nil, nil, RelationTriad),
	sourceDefinition(ID("moc_suy_tuyet"), "Mộc Suy Tuyệt", []Requirement{LifeStageRequirement(canon.LifeBath), LifeStageRequirement(canon.LifeDecline), LifeStageRequirement(canon.LifeExtinct)}, nil, nil, RelationTriad),
	sourceDefinition(ID("thai_doi_benh"), "Thai Đới Bệnh", []Requirement{LifeStageRequirement(canon.LifeConceive), LifeStageRequirement(canon.LifeCap), LifeStageRequirement(canon.LifeSick)}, nil, nil, RelationTriad),
	sourceDefinition(ID("lam_duong_tu"), "Lâm Dưỡng Tử", []Requirement{LifeStageRequirement(canon.LifeOffice), LifeStageRequirement(canon.LifeNurture), LifeStageRequirement(canon.LifeDeath)}, nil, nil, RelationTriad),
}

func sourceStarDefinition(id ID, name string, stars []canon.StarID, focus, focusExcluded []Requirement, relations ...RelationMode) Definition {
	reqs := lo.Map(stars, func(star canon.StarID, _ int) Requirement {
		return StarRequirement(star)
	})
	def := sourceDefinition(id, name, reqs, focus, focusExcluded, relations...)
	def.Required = append([]canon.StarID(nil), stars...)
	def.Excluded = starIDsFromRequirements(focusExcluded)
	return def
}

func sourceDefinition(id ID, name string, reqs, focus, focusExcluded []Requirement, relations ...RelationMode) Definition {
	relation := RelationConjunction
	if len(relations) > 0 {
		relation = relations[0]
	}
	return Definition{
		ID:            id,
		Name:          name,
		Relation:      relation,
		Relations:     append([]RelationMode(nil), relations...),
		Scope:         ScopeNatal,
		Requirements:  cloneRequirements(reqs),
		Focus:         cloneRequirements(focus),
		FocusExcluded: cloneRequirements(focusExcluded),
		Required:      starIDsFromRequirements(reqs),
		Excluded:      starIDsFromRequirements(focusExcluded),
	}
}

func requiresKnowledge(def Definition, queries ...string) Definition {
	def.RequiresKnowledgeSearch = true
	def.InterpretationRisk = "subtle_pattern_requires_doctrine_validation"
	def.KnowledgeQueries = appendUniqueStrings(def.KnowledgeQueries, queries...)
	if len(def.KnowledgeQueries) == 0 {
		def.KnowledgeQueries = append(def.KnowledgeQueries, def.Name)
	}
	return def
}

func phanViKyCach(def Definition, queries ...string) Definition {
	def = requiresKnowledge(def, queries...)
	def.SpecialTags = append(def.SpecialTags, "phan_vi_ky_cach")
	return withKnowledgeProfile(def, phanViKyCachProfile())
}

func withKnowledgeProfile(def Definition, profile KnowledgeProfile) Definition {
	def.RequiresKnowledgeSearch = true
	if def.InterpretationRisk == "" {
		def.InterpretationRisk = "subtle_pattern_requires_doctrine_validation"
	}
	def.KnowledgeProfile.PositiveTerms = appendUniqueStrings(def.KnowledgeProfile.PositiveTerms, profile.PositiveTerms...)
	def.KnowledgeProfile.BreakerTerms = appendUniqueStrings(def.KnowledgeProfile.BreakerTerms, profile.BreakerTerms...)
	def.KnowledgeProfile.ReverseTerms = appendUniqueStrings(def.KnowledgeProfile.ReverseTerms, profile.ReverseTerms...)
	def.KnowledgeProfile.RequiredAnswers = appendUniqueStrings(def.KnowledgeProfile.RequiredAnswers, profile.RequiredAnswers...)
	if def.KnowledgeProfile.ReconciliationStyle == "" {
		def.KnowledgeProfile.ReconciliationStyle = profile.ReconciliationStyle
	}
	def.KnowledgeQueries = appendUniqueStrings(def.KnowledgeQueries, profile.PositiveTerms...)
	def.KnowledgeQueries = appendUniqueStrings(def.KnowledgeQueries, profile.BreakerTerms...)
	def.KnowledgeQueries = appendUniqueStrings(def.KnowledgeQueries, profile.ReverseTerms...)
	return def
}

func phanViKyCachProfile() KnowledgeProfile {
	return KnowledgeProfile{
		PositiveTerms:       []string{"phản vi kỳ cách", "cách cục có thể chuyển xấu thành tốt"},
		BreakerTerms:        []string{"phá cách", "điều kiện không thành cách"},
		ReverseTerms:        []string{"luận tốt xấu", "cách cục tốt hay xấu"},
		RequiredAnswers:     []string{"good_side_vs_breaker_side", "chart_fit_verdict"},
		ReconciliationStyle: "good_side_vs_breaker_side",
	}
}

func vcdKnowledgeProfile() KnowledgeProfile {
	return KnowledgeProfile{
		PositiveTerms: []string{
			"sát tinh đắc địa độc thủ",
			"VCD đắc Tam Không",
			"VCD đắc Nhị Không",
			"VCD đắc Nhất Không",
			"bạch thủ thành gia",
		},
		BreakerTerms: []string{
			"Không Kiếp Triệt",
			"sát tinh hãm địa",
			"thiếu cát tinh hội chiếu",
		},
		ReverseTerms: []string{
			"Kim phùng Không tắc minh",
			"Hỏa phùng Không tắc phát",
			"Mệnh Kim Hỏa gặp Không",
			"vo chinh dieu sat tinh doc thu",
			"vo chinh dieu tam khong nhi khong nhat khong",
		},
		RequiredAnswers:     []string{"does_chart_qualify_for_good_side", "good_side_vs_breaker_side", "chart_fit_verdict"},
		ReconciliationStyle: "good_side_vs_breaker_side",
	}
}

func khongVongProfile() KnowledgeProfile {
	return KnowledgeProfile{
		PositiveTerms:       []string{"phản vi kỳ cách", "Mệnh Tài Quan ám Không Vong", "Không Vong phát cách"},
		BreakerTerms:        []string{"mệnh không vô chính diệu", "thiếu điều kiện Không Vong", "Không Vong phá cách"},
		ReverseTerms:        []string{"tam hợp không vong", "tuan dia khong thien khong", "menh tai quan khong vong"},
		RequiredAnswers:     []string{"good_side_vs_breaker_side", "chart_fit_verdict"},
		ReconciliationStyle: "good_side_vs_breaker_side",
	}
}

func liemTrinhHoaKyProfile() KnowledgeProfile {
	return KnowledgeProfile{
		PositiveTerms:       []string{"Liêm Trinh Hóa Kị chuyển hóa", "Liêm Trinh Hóa Kị có thể tốt"},
		BreakerTerms:        []string{"Liêm Trinh Hóa Kị phá cách", "Liêm Trinh Kị bất lợi"},
		ReverseTerms:        []string{"Liêm Trinh Kị xung chiếu", "Liêm Trinh Hóa Kỵ đồng cung xung chiếu", "liem trinh hoa ky"},
		RequiredAnswers:     []string{"good_side_vs_breaker_side", "chart_fit_verdict"},
		ReconciliationStyle: "good_side_vs_breaker_side",
	}
}

func appendUniqueStrings(base []string, values ...string) []string {
	seen := make(map[string]bool, len(base)+len(values))
	out := make([]string, 0, len(base)+len(values))
	for _, value := range base {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	return out
}

func focusAnchored(def Definition) Definition {
	def.Anchor = AnchorFocus
	return def
}

func vcdDefinition(id ID, name string, reqs []Requirement, relations ...RelationMode) Definition {
	return withKnowledgeProfile(phanViKyCach(
		focusAnchored(sourceDefinition(id, name, reqs, nil, nil, relations...)),
		name,
		strings.Replace(name, "VCD", "Vô chính diệu", 1),
		strings.Replace(name, "VCD", "vo chinh dieu", 1),
		"Vô chính diệu Đắc Không phản vi kỳ cách",
		"vo chinh dieu dac khong phan vi ky cach",
	), vcdKnowledgeProfile())
}

func vcdExaltedDefinition(id ID, name string, star canon.StarID) Definition {
	return vcdDefinition(id, name, []Requirement{
		EmptyMajorPalaceRequirement(),
		FocusStarRequirement(star),
		ExaltedSelfElementRequirement(star),
	}, RelationConjunction)
}

func starIDsFromRequirements(reqs []Requirement) []canon.StarID {
	var out []canon.StarID
	seen := map[canon.StarID]bool{}
	for _, req := range reqs {
		switch req.Kind {
		case RequirementStar, RequirementExaltedSelfElement, RequirementRoleStar, RequirementBodySeatStar, RequirementStarTransform:
			if req.Star != canon.StarNone && !seen[req.Star] {
				seen[req.Star] = true
				out = append(out, req.Star)
			}
		case RequirementAnyStar:
			for _, star := range req.Stars {
				if star != canon.StarNone && !seen[star] {
					seen[star] = true
					out = append(out, star)
				}
			}
		}
	}
	return out
}
