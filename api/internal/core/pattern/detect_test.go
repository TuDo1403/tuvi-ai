package pattern

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
)

func TestDetectSatPhaThamOnSampleChart(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)

	matches := Detect(view)
	match := requirePattern(t, matches, PatternSatPhaTham)

	require.ElementsMatch(t, []canon.Branch{canon.BranchDan, canon.BranchNgo, canon.BranchTuat}, match.Branches)
	require.ElementsMatch(t, []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang}, match.Stars)
	require.NotEmpty(t, match.Placements)
}

func TestDetectsRequestedPatternsOnDefaultChart(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(3, 12, 2004, 2, 30, false), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)
	matches := Detect(view)

	dongLuong := requirePattern(t, matches, ID("dong_luong_dac_cach_dan_than"))
	require.Equal(t, canon.BranchDan, dongLuong.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarThienDong, canon.StarThienLuong}, dongLuong.Stars)

	menhKhongThanKiep := requirePattern(t, matches, ID("menh_khong_than_kiep"))
	require.Equal(t, canon.BranchTuat, menhKhongThanKiep.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarDiaKhong, canon.StarDiaKiep}, menhKhongThanKiep.Stars)

	liemTham := requirePattern(t, matches, ID("liem_tham_ty_hoi"))
	require.Equal(t, canon.BranchHoi, liemTham.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarLiemTrinh, canon.StarThamLang}, liemTham.Stars)
}

func TestDetectsVCDDaLaByBirthYearElementOnDefaultMaleChart(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(14, 3, 2000, 15, 30, true), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)

	matches := Detect(view)
	var match Match
	found := false
	for _, m := range matches {
		if m.ID == ID("vcd_da_la_dac_dia_hop_hanh_voi_menh") && m.Focus == canon.BranchMui {
			match = m
			found = true
			break
		}
	}
	require.Truef(t, found, "missing VCD Đà La match at Mùi in %v", matches)
	require.Equal(t, canon.BranchMui, match.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarDaLa}, match.Stars)
}

func TestDetectsAssistPairsOnDefaultSolarChart(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(14, 3, 2000, 15, 30, true), conv)
	require.NoError(t, err)
	view, err := project.NatalView(nc, conv)
	require.NoError(t, err)
	matches := Detect(view)

	taHuu := requirePattern(t, matches, ID("ta_phu_huu_bat"))
	require.ElementsMatch(t, []canon.Branch{canon.BranchSuu, canon.BranchTi, canon.BranchDau}, taHuu.Branches)
	require.ElementsMatch(t, []canon.StarID{canon.StarTaPhu, canon.StarHuuBat}, taHuu.Stars)

	anQuy := requirePattern(t, matches, ID("an_quang_thien_quy"))
	require.ElementsMatch(t, []canon.Branch{canon.BranchSuu, canon.BranchTi, canon.BranchDau}, anQuy.Branches)
	require.ElementsMatch(t, []canon.StarID{canon.StarAnQuang, canon.StarThienQuy}, anQuy.Stars)
}

func TestAnQuangThienQuyPatternIsFocusAnchored(t *testing.T) {
	def := requireDefinition(t, DefaultDefinitions(), ID("an_quang_thien_quy"))
	require.Equal(t, AnchorFocus, def.Anchor)
	require.True(t, IsFocusAnchored(ID("an_quang_thien_quy")))
	require.False(t, IsFocusAnchored(ID("ta_phu_huu_bat")))
}

func TestThienPhuSongHaoPatternsAreFocusAnchored(t *testing.T) {
	for _, id := range []ID{
		ID("thien_phu_song_hao_tieu_hao"),
		ID("thien_phu_song_hao_dai_hao"),
	} {
		def := requireDefinition(t, DefaultDefinitions(), id)
		require.Equal(t, AnchorFocus, def.Anchor, "definition %s anchor", id)
		require.True(t, IsFocusAnchored(id), "definition %s should be focus anchored", id)
	}
}

func TestSpecialPatternDefinitionsRequireKnowledgeSearch(t *testing.T) {
	defs := DefaultDefinitions()
	phanViIDs := []ID{
		ID("vcd_dia_khong_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_dia_kiep_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_kinh_duong_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_da_la_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_linh_tinh_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_hoa_tinh_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_dac_nhi_khong_tuan_dia_khong"),
		ID("vcd_dac_nhi_khong_thien_khong_dia_khong"),
		ID("vcd_dac_nhi_khong_thien_khong_tuan"),
		ID("vcd_dac_tam_khong"),
		ID("tham_linh_tinh"),
		ID("tham_hoa_tinh"),
		ID("pha_khong_kiep"),
	}
	for _, id := range phanViIDs {
		def := requireDefinition(t, defs, id)
		require.Truef(t, def.RequiresKnowledgeSearch, "%s should require knowledge search", id)
		require.Containsf(t, def.SpecialTags, "phan_vi_ky_cach", "%s should be tagged as phản vi kỳ cách", id)
		require.NotEmptyf(t, def.KnowledgeQueries, "%s should expose doctrine search queries", id)
	}

	for _, id := range []ID{
		ID("menh_tai_quan_am_khong_vong"),
		ID("liem_trinh_hoa_ky"),
		ID("nhat_nguyet_dong_tranh_suu_mui"),
		ID("thai_am_cu_hoi"),
		ID("cu_nhat_dan"),
	} {
		def := requireDefinition(t, defs, id)
		require.Truef(t, def.RequiresKnowledgeSearch, "%s should require knowledge search", id)
		require.NotEmptyf(t, def.KnowledgeQueries, "%s should expose doctrine search queries", id)
	}

	require.Contains(t,
		requireDefinition(t, defs, ID("vcd_dac_tam_khong")).KnowledgeQueries,
		"vo chinh dieu Đắc Tam Không",
	)
	require.Contains(t,
		requireDefinition(t, defs, ID("vcd_dac_nhi_khong_tuan_dia_khong")).KnowledgeQueries,
		"vo chinh dieu Đắc Nhị Không",
	)
	require.Contains(t,
		requireDefinition(t, defs, ID("vcd_dia_khong_dac_dia_hop_hanh_voi_menh")).KnowledgeQueries,
		"vo chinh dieu Địa không Đắc Địa hợp hành với mệnh",
	)
}

func TestDefaultDefinitionsExposeKnowledgeProfilesForSubtlePatterns(t *testing.T) {
	defs := DefaultDefinitions()
	cases := []struct {
		id             ID
		positiveTerm   string
		breakerTerm    string
		reverseTerm    string
		requiredAnswer string
	}{
		{
			id:             ID("vcd_da_la_dac_dia_hop_hanh_voi_menh"),
			positiveTerm:   "sát tinh đắc địa độc thủ",
			breakerTerm:    "Không Kiếp Triệt",
			reverseTerm:    "Kim phùng Không tắc minh",
			requiredAnswer: "does_chart_qualify_for_good_side",
		},
		{
			id:             ID("menh_tai_quan_am_khong_vong"),
			positiveTerm:   "phản vi kỳ cách",
			breakerTerm:    "mệnh không vô chính diệu",
			reverseTerm:    "tam hợp không vong",
			requiredAnswer: "good_side_vs_breaker_side",
		},
		{
			id:             ID("liem_trinh_hoa_ky"),
			positiveTerm:   "Liêm Trinh Hóa Kị chuyển hóa",
			breakerTerm:    "Liêm Trinh Hóa Kị phá cách",
			reverseTerm:    "Liêm Trinh Kị xung chiếu",
			requiredAnswer: "good_side_vs_breaker_side",
		},
	}

	for _, tc := range cases {
		def := requireDefinition(t, defs, tc.id)
		require.NotEmptyf(t, def.KnowledgeProfile.PositiveTerms, "%s should expose positive doctrine terms", tc.id)
		require.NotEmptyf(t, def.KnowledgeProfile.BreakerTerms, "%s should expose breaker doctrine terms", tc.id)
		require.NotEmptyf(t, def.KnowledgeProfile.ReverseTerms, "%s should expose reverse lookup terms", tc.id)
		require.NotEmptyf(t, def.KnowledgeProfile.RequiredAnswers, "%s should expose required synthesis answers", tc.id)
		require.Contains(t, def.KnowledgeProfile.PositiveTerms, tc.positiveTerm)
		require.Contains(t, def.KnowledgeProfile.BreakerTerms, tc.breakerTerm)
		require.Contains(t, def.KnowledgeProfile.ReverseTerms, tc.reverseTerm)
		require.Contains(t, def.KnowledgeProfile.RequiredAnswers, tc.requiredAnswer)
		require.Contains(t, def.KnowledgeQueries, tc.positiveTerm)
		require.Contains(t, def.KnowledgeQueries, tc.breakerTerm)
		require.Contains(t, def.KnowledgeQueries, tc.reverseTerm)
	}
}

func TestDefaultDefinitionsExposeSatPhaThamRule(t *testing.T) {
	def := requireDefinition(t, DefaultDefinitions(), PatternSatPhaTham)

	require.Equal(t, "Sát Phá Tham", def.Name)
	require.Equal(t, RelationTriad, def.Relation)
	require.Equal(t, []RelationMode{RelationTriad}, def.Relations)
	require.Equal(t, ScopeNatal, def.Scope)
	require.ElementsMatch(t, []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang}, def.Required)
	require.ElementsMatch(t, []canon.StarID{canon.StarTuVi, canon.StarVuKhuc, canon.StarLiemTrinh}, def.Excluded)
}

func TestDefaultDefinitionsImportRepresentableLegacyCatalog(t *testing.T) {
	defs := DefaultDefinitions()
	expected := map[ID]struct {
		name      string
		required  []canon.StarID
		relations []RelationMode
	}{
		ID("ta_phu_huu_bat"):                 {"Tả Phù Hữu Bật", []canon.StarID{canon.StarTaPhu, canon.StarHuuBat}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("loc_ma_giao_tri"):                {"Lộc Mã Giao Trì", []canon.StarID{canon.StarLocTon, canon.StarThienMa}, []RelationMode{RelationConjunction, RelationOpposition}},
		ID("co_than_qua_tu"):                 {"Cô Thần Quả Tú", []canon.StarID{canon.StarCoThan, canon.StarQuaTu}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("an_quang_thien_quy"):             {"Ân Quang Thiên Quý", []canon.StarID{canon.StarAnQuang, canon.StarThienQuy}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("tam_thai_bat_toa"):               {"Tam Thai Bát Tọa", []canon.StarID{canon.StarTamThai, canon.StarBatToa}, []RelationMode{RelationTriad, RelationConjunction, RelationOpposition}},
		ID("thien_phu_song_hao_tieu_hao"):    {"Thiên phủ song hao", []canon.StarID{canon.StarThienPhu, canon.StarTieuHao}, []RelationMode{RelationOpposition, RelationTriad, RelationConjunction}},
		ID("thien_phu_song_hao_dai_hao"):     {"Thiên phủ song hao", []canon.StarID{canon.StarThienPhu, canon.StarDaiHao}, []RelationMode{RelationConjunction, RelationTriad, RelationOpposition}},
		ID("tang_mon_ngo_hoa"):               {"Tang Môn Ngộ Hỏa", []canon.StarID{canon.StarTangMon, canon.StarHoaTinh}, []RelationMode{RelationTriad}},
		ID("dao_hoa_ngo_thien_khong"):        {"Đào Hoa Ngộ Thiên Không", []canon.StarID{canon.StarDaoHoa, canon.StarThienKhong}, []RelationMode{RelationConjunction}},
		ID("dao_hong_hi"):                    {"Đào Hồng Hỉ", []canon.StarID{canon.StarDaoHoa, canon.StarHongLoan, canon.StarThienHi}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("linh_xuong_da_vu"):               {"Linh Xương Đà Vũ", []canon.StarID{canon.StarLinhTinh, canon.StarVanXuong, canon.StarDaLa, canon.StarVuKhuc}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("thien_quan_thien_phuc"):          {"Thiên Quan Thiên Phúc", []canon.StarID{canon.StarThienQuan, canon.StarThienPhuc}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("rieu_y"):                         {"Riêu Y", []canon.StarID{canon.StarThienRieu, canon.StarThienY}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("khoc_hu"):                        {"Khốc Hư", []canon.StarID{canon.StarThienKhoc, canon.StarThienHu}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("khong_kiep"):                     {"Không Kiếp", []canon.StarID{canon.StarDiaKhong, canon.StarDiaKiep}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("menh_khong_than_kiep"):           {"Mệnh Không Thân Kiếp", []canon.StarID{canon.StarDiaKhong, canon.StarDiaKiep}, []RelationMode{RelationConjunction}},
		ID("hoa_linh_hinh_viet"):             {"Hỏa Linh Hình Việt", []canon.StarID{canon.StarHoaTinh, canon.StarLinhTinh, canon.StarThienHinh, canon.StarThienViet}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("tu_duc"):                         {"Tứ Đức", []canon.StarID{canon.StarPhucDuc, canon.StarThienDuc, canon.StarNguyetDuc}, []RelationMode{RelationTriad}},
		ID("binh_hinh_tuong_an"):             {"Binh Hình Tướng Ấn", []canon.StarID{canon.StarPhucBinh, canon.StarThienHinh, canon.StarTuongQuan, canon.StarQuocAn}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("tham_linh_tinh"):                 {"Tham Linh Hỏa", []canon.StarID{canon.StarThamLang, canon.StarLinhTinh}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("tham_hoa_tinh"):                  {"Tham Linh Hỏa", []canon.StarID{canon.StarThamLang, canon.StarHoaTinh}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("tham_da"):                        {"Tham Đà", []canon.StarID{canon.StarThamLang, canon.StarDaLa}, []RelationMode{RelationConjunction}},
		ID("luong_tuong"):                    {"Lưỡng tướng", []canon.StarID{canon.StarThienTuong, canon.StarTuongQuan}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("luong_khuc"):                     {"Lưỡng Khúc", []canon.StarID{canon.StarVanKhuc, canon.StarVuKhuc}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("phu_phung_khong_xu_dia_khong"):   {"Phủ Phùng Không Xứ", []canon.StarID{canon.StarThienPhu, canon.StarDiaKhong}, []RelationMode{RelationConjunction}},
		ID("phu_phung_khong_xu_thien_khong"): {"Phủ Phùng Không Xứ", []canon.StarID{canon.StarThienPhu, canon.StarThienKhong}, []RelationMode{RelationConjunction}},
		ID("ma_ngo_khong_vong_dia_khong"):    {"Mã Ngộ Không Vong", []canon.StarID{canon.StarThienMa, canon.StarDiaKhong}, []RelationMode{RelationConjunction}},
		ID("ma_ngo_khong_vong_thien_khong"):  {"Mã Ngộ Không Vong", []canon.StarID{canon.StarThienMa, canon.StarThienKhong}, []RelationMode{RelationConjunction}},
		ID("ma_tang"):                        {"Mã Tang", []canon.StarID{canon.StarThienMa, canon.StarTangMon}, []RelationMode{RelationConjunction}},
		ID("ma_khoc_khach"):                  {"Mã Khốc Khách", []canon.StarID{canon.StarThienMa, canon.StarThienKhoc, canon.StarDieuKhach}, []RelationMode{RelationConjunction}},
		ID("tu_linh_cai_long_ho_phuong"):     {"Tứ linh cái long hổ phượng", []canon.StarID{canon.StarThanhLong, canon.StarHoaCai, canon.StarLongTri, canon.StarPhuongCac}, []RelationMode{RelationConjunction, RelationTriad}},
		ID("hong_khong_co_qua"):              {"Hồng Không Cô Quả", []canon.StarID{canon.StarHongLoan, canon.StarThienKhong, canon.StarCoThan, canon.StarQuaTu}, []RelationMode{RelationOpposition, RelationTriad}},
		ID("song_hao"):                       {"Song Hao", []canon.StarID{canon.StarDaiHao, canon.StarTieuHao}, []RelationMode{RelationOpposition, RelationTriad}},
		ID("thai_phu_phong_cao"):             {"Thai Phụ Phong Cáo", []canon.StarID{canon.StarThaiPhu, canon.StarPhongCao}, []RelationMode{RelationOpposition, RelationTriad}},
		ID("co_cu_dong"):                     {"Cơ Cự Đồng", []canon.StarID{canon.StarThienCo, canon.StarCuMon, canon.StarThienDong}, []RelationMode{RelationTriad}},
		ID("dong_luong_dac_cach_dan_than"):   {"Đồng Lương Đắc Cách Dần Thân", []canon.StarID{canon.StarThienDong, canon.StarThienLuong}, []RelationMode{RelationConjunction}},
		ID("cu_nhat"):                        {"Cự Nhật", []canon.StarID{canon.StarCuMon, canon.StarThaiDuong}, []RelationMode{RelationTriad}},
		ID("cu_nhat_dan"):                    {"Cự Nhật Dần", []canon.StarID{canon.StarCuMon, canon.StarThaiDuong}, []RelationMode{RelationConjunction}},
		ID("nhat_nguyet_dong_tranh_suu_mui"): {"Nhật Nguyệt Đồng Tranh Sửu Mùi", []canon.StarID{canon.StarThaiDuong, canon.StarThaiAm}, []RelationMode{RelationConjunction}},
		ID("thai_am_cu_hoi"):                 {"Thái Âm Cư Hợi", []canon.StarID{canon.StarThaiAm}, []RelationMode{RelationConjunction}},
		ID("liem_tham_ty_hoi"):               {"Liêm Tham Tỵ Hợi", []canon.StarID{canon.StarLiemTrinh, canon.StarThamLang}, []RelationMode{RelationConjunction}},
		ID("liem_trinh_hoa_ky"):              {"Liêm Trinh Hóa Kỵ", []canon.StarID{canon.StarLiemTrinh}, []RelationMode{RelationConjunction, RelationOpposition}},
		PatternSatPhaTham:                    {"Sát Phá Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang}, []RelationMode{RelationTriad}},
		ID("dao_hong_sat_pha_tham"):          {"Đào Hồng Sát Phá Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang, canon.StarDaoHoa}, []RelationMode{RelationTriad}},
		ID("sat_pha_liem_tham"):              {"Sát Phá Liêm Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang, canon.StarLiemTrinh}, []RelationMode{RelationTriad}},
		ID("dao_hong_sat_pha_liem_tham"):     {"Đào Hồng Sát Phá Liêm Tham", []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang, canon.StarLiemTrinh, canon.StarDaoHoa}, []RelationMode{RelationTriad}},
		ID("phu_tuong_trieu_vien"):           {"Phủ Tướng Triều Viên", []canon.StarID{canon.StarThienTuong, canon.StarThienPhu}, []RelationMode{RelationTriad}},
		ID("am_duong_luong"):                 {"Âm Dương Lương", []canon.StarID{canon.StarThaiDuong, canon.StarThaiAm, canon.StarThienLuong}, []RelationMode{RelationTriad}},
		ID("tu_phu_vu_tuong"):                {"Tử Phủ Vũ Tướng", []canon.StarID{canon.StarTuVi, canon.StarThienPhu, canon.StarVuKhuc, canon.StarThienTuong}, []RelationMode{RelationTriad, RelationConjunction}},
		ID("co_nguyet_dong_luong"):           {"Cơ Nguyệt Đồng Lương", []canon.StarID{canon.StarThienCo, canon.StarThaiAm, canon.StarThienDong, canon.StarThienLuong}, []RelationMode{RelationTriad, RelationConjunction}},
		ID("loc_ton_circle"):                 {"Lộc Tồn", []canon.StarID{canon.StarLocTon}, []RelationMode{RelationTriad}},
		ID("thai_tue"):                       {"Thái Tuế", []canon.StarID{canon.StarThaiTue, canon.StarBachHo, canon.StarQuanPhu}, []RelationMode{RelationTriad}},
		ID("am_long_truc"):                   {"Âm Long Trực", []canon.StarID{canon.StarThieuAm, canon.StarLongDuc, canon.StarTrucPhu}, []RelationMode{RelationTriad}},
		ID("dao_khong_sat"):                  {"Đào Không Sát", []canon.StarID{canon.StarDaoHoa, canon.StarThienKhong, canon.StarKiepSat}, []RelationMode{RelationTriad}},
		ID("tang_tue_dieu"):                  {"Tang Tuế Điếu", []canon.StarID{canon.StarTangMon, canon.StarTuePha, canon.StarDieuKhach}, []RelationMode{RelationTriad}},
	}

	require.GreaterOrEqual(t, len(defs), len(expected))
	seen := make(map[ID]bool, len(defs))
	for _, def := range defs {
		require.Falsef(t, seen[def.ID], "duplicate definition id %s", def.ID)
		seen[def.ID] = true
	}

	for id, want := range expected {
		def := requireDefinition(t, defs, id)
		require.Equal(t, want.name, def.Name, "definition %s name", id)
		require.ElementsMatch(t, want.required, def.Required, "definition %s required stars", id)
		require.Equal(t, want.relations, def.Relations, "definition %s relations", id)
	}
}

func TestDefaultDefinitionsImportFullSourceCatalog(t *testing.T) {
	defs := DefaultDefinitions()
	expectedIDs := []ID{
		ID("song_loc_trieu_vien"),
		ID("ta_phu_huu_bat"),
		ID("loc_ma_giao_tri"),
		ID("co_than_qua_tu"),
		ID("an_quang_thien_quy"),
		ID("tam_thai_bat_toa"),
		ID("vcd_dia_khong_dac_dia_hop_hanh_voi_menh"),
		ID("thien_phu_song_hao_tieu_hao"),
		ID("thien_phu_song_hao_dai_hao"),
		ID("vcd_dia_kiep_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_kinh_duong_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_da_la_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_linh_tinh_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_hoa_tinh_dac_dia_hop_hanh_voi_menh"),
		ID("vcd_dac_nhi_khong_tuan_dia_khong"),
		ID("vcd_dac_nhi_khong_thien_khong_dia_khong"),
		ID("vcd_dac_nhi_khong_thien_khong_tuan"),
		ID("tang_mon_ngo_hoa"),
		ID("dao_hoa_ngo_thien_khong"),
		ID("dao_hong_hi"),
		ID("kinh_quyen_ky"),
		ID("tam_hoa_lien_chau"),
		ID("linh_xuong_da_vu"),
		ID("thien_quan_thien_phuc"),
		ID("rieu_y"),
		ID("khoc_hu"),
		ID("khong_kiep"),
		ID("menh_khong_than_kiep"),
		ID("vcd_dac_tam_khong"),
		ID("hoa_linh_hinh_viet"),
		ID("tu_duc"),
		ID("binh_hinh_tuong_an"),
		ID("pha_khong_kiep"),
		ID("tham_linh_tinh"),
		ID("tham_hoa_tinh"),
		ID("tham_da"),
		ID("khuc_xuong_ngo_ky_van_khuc"),
		ID("khuc_xuong_ngo_ky_van_xuong"),
		ID("tu_vi_gap_triet"),
		ID("tuong_quan_triet"),
		ID("thien_tuong_triet"),
		ID("luong_tuong"),
		ID("luong_khuc"),
		ID("ma_ngo_khong_vong_tuan"),
		ID("ma_ngo_triet"),
		ID("ma_ngo_lam_quan"),
		ID("ma_tang"),
		ID("phu_phung_khong_xu_tuan"),
		ID("phu_phung_khong_xu_dia_khong"),
		ID("phu_phung_khong_xu_thien_khong"),
		ID("ma_ngo_khong_vong_dia_khong"),
		ID("ma_ngo_khong_vong_thien_khong"),
		ID("ma_ngo_truong_sinh"),
		ID("ma_khoc_khach"),
		ID("tu_linh_cai_long_ho_phuong"),
		ID("thai_phuc_vuong_tuong_thien_tuong"),
		ID("thai_phuc_vuong_tuong_tuong_quan"),
		ID("hong_khong_co_qua"),
		ID("song_hao"),
		ID("thai_phu_phong_cao"),
		ID("co_cu_dong"),
		ID("dong_luong_dac_cach_dan_than"),
		ID("cu_nhat"),
		ID("cu_nhat_dan"),
		ID("nhat_nguyet_dong_tranh_suu_mui"),
		ID("thai_am_cu_hoi"),
		ID("liem_tham_ty_hoi"),
		ID("liem_trinh_hoa_ky"),
		ID("menh_tai_quan_am_khong_vong"),
		PatternSatPhaTham,
		ID("dao_hong_sat_pha_tham"),
		ID("sat_pha_liem_tham"),
		ID("dao_hong_sat_pha_liem_tham"),
		ID("phu_tuong_trieu_vien"),
		ID("am_duong_luong"),
		ID("tu_phu_vu_tuong"),
		ID("co_nguyet_dong_luong"),
		ID("loc_ton_circle"),
		ID("thai_tue"),
		ID("am_long_truc"),
		ID("dao_khong_sat"),
		ID("tang_tue_dieu"),
		ID("sinh_vuong_mo"),
		ID("moc_suy_tuyet"),
		ID("thai_doi_benh"),
		ID("lam_duong_tu"),
	}

	seen := make(map[ID]bool, len(defs))
	for _, def := range defs {
		require.Falsef(t, seen[def.ID], "duplicate definition id %s", def.ID)
		seen[def.ID] = true
		require.NotEmptyf(t, definitionRequirements(def), "definition %s has no active requirements", def.ID)
	}
	for _, id := range expectedIDs {
		requireDefinition(t, defs, id)
	}

	phaKhongKiep := requireDefinition(t, defs, ID("pha_khong_kiep"))
	require.ElementsMatch(t, []canon.StarID{canon.StarPhaQuan, canon.StarDiaKhong, canon.StarDiaKiep}, phaKhongKiep.Required)
}

func TestDefaultDefinitionsCloneRelationSlices(t *testing.T) {
	def := requireDefinition(t, DefaultDefinitions(), ID("ta_phu_huu_bat"))
	require.NotEmpty(t, def.Relations)
	def.Relations[0] = RelationOpposition

	next := requireDefinition(t, DefaultDefinitions(), ID("ta_phu_huu_bat"))
	require.Equal(t, []RelationMode{RelationConjunction, RelationTriad}, next.Relations)
}

func TestDetectWithDefinitionsEvaluatesAnyConfiguredRelation(t *testing.T) {
	view := project.ChartView{Effective: []resolve.ResolvedPlacement{
		{
			Placement: chart.Placement{
				ID:     canon.StarTaPhu,
				At:     canon.BranchTy,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
		{
			Placement: chart.Placement{
				ID:     canon.StarHuuBat,
				At:     canon.BranchNgo,
				Source: chart.SourceRef{Layer: canon.LayerNatal},
			},
		},
	}}

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("opposition_pair"),
			Name:      "Opposition Pair",
			Required:  []canon.StarID{canon.StarTaPhu, canon.StarHuuBat},
			Relation:  RelationConjunction,
			Relations: []RelationMode{RelationConjunction, RelationOpposition},
			Scope:     ScopeNatal,
		},
	})

	match := requirePattern(t, matches, ID("opposition_pair"))
	require.ElementsMatch(t, []canon.Branch{canon.BranchTy, canon.BranchNgo}, match.Branches)
	require.ElementsMatch(t, []canon.StarID{canon.StarTaPhu, canon.StarHuuBat}, match.Stars)
	require.Len(t, match.Placements, 2)
}

func TestDetectWithDefinitionsKeepsProjectedStarPatternOccurrence(t *testing.T) {
	view := project.ChartView{Effective: []resolve.ResolvedPlacement{
		syntheticPlacementInLayer(canon.StarTaPhu, canon.BranchTy, canon.LayerNatal),
		syntheticPlacementInLayer(canon.StarHuuBat, canon.BranchTy, canon.LayerNatal),
		syntheticPlacementInLayer(canon.StarTaPhu, canon.BranchTy, canon.LayerAnnual),
		syntheticPlacementInLayer(canon.StarHuuBat, canon.BranchTy, canon.LayerAnnual),
	}}

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("same_palace_pair"),
			Name:      "Same Palace Pair",
			Required:  []canon.StarID{canon.StarTaPhu, canon.StarHuuBat},
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
		},
	})

	require.Len(t, matches, 2)
	require.Contains(t, placementSets(matches), "0,1")
	require.Contains(t, placementSets(matches), "2,3")
}

func TestDefaultDefinitionsDetectProjectedMaTang(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacementInLayer(canon.StarThienMa, canon.BranchThan, canon.LayerAnnual),
		syntheticPlacementInLayer(canon.StarTangMon, canon.BranchThan, canon.LayerAnnual),
	}, nil)

	matches := DetectWithDefinitions(view, DefaultDefinitions())
	match := requirePattern(t, matches, ID("ma_tang"))
	require.Equal(t, RelationConjunction, match.Relation)
	require.Equal(t, canon.BranchThan, match.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarThienMa, canon.StarTangMon}, match.Stars)
	require.ElementsMatch(t, []int{0, 1}, match.Placements)
}

func TestProjectedPassDoesNotCreateVCDFromFlowingMalefic(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacementInLayer(canon.StarDaLa, canon.BranchThin, canon.LayerAnnual),
	}, nil)

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("projected_vcd_leak"),
			Name:      "Projected VCD Leak",
			Required:  []canon.StarID{canon.StarDaLa},
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				EmptyMajorPalaceRequirement(),
				FocusStarRequirement(canon.StarDaLa),
			},
		},
	})

	require.Empty(t, matches)
}

func TestMenhTaiQuanAmKhongVongRequiresNonVCDMenh(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarTuVi, canon.BranchTy, canon.StarMajor, canon.BrightnessMieu, 0),
		syntheticPlacement(canon.StarDiaKhong, canon.BranchThin, canon.StarMalefic, canon.BrightnessNone, 0),
		syntheticPlacement(canon.StarThienKhong, canon.BranchThan, canon.StarMalefic, canon.BrightnessNone, 0),
	}, []chart.MarkerSpan{
		{Kind: canon.MarkerTuan, Seats: [2]canon.Branch{canon.BranchTy, canon.BranchSuu}, Source: chart.SourceRef{Layer: canon.LayerNatal}},
	})

	matches := DetectWithDefinitions(view, DefaultDefinitions())
	match := requirePattern(t, matches, ID("menh_tai_quan_am_khong_vong"))
	require.Equal(t, canon.BranchTy, match.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarDiaKhong, canon.StarThienKhong}, match.Stars)

	vcdView := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarDiaKhong, canon.BranchThin, canon.StarMalefic, canon.BrightnessNone, 0),
		syntheticPlacement(canon.StarThienKhong, canon.BranchThan, canon.StarMalefic, canon.BrightnessNone, 0),
	}, []chart.MarkerSpan{
		{Kind: canon.MarkerTuan, Seats: [2]canon.Branch{canon.BranchTy, canon.BranchSuu}, Source: chart.SourceRef{Layer: canon.LayerNatal}},
	})
	for _, match := range DetectWithDefinitions(vcdView, DefaultDefinitions()) {
		require.NotEqual(t, ID("menh_tai_quan_am_khong_vong"), match.ID)
	}
}

func TestLiemTrinhHoaKyRequiresKyOnLiemTrinh(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarLiemTrinh, canon.BranchTy, canon.StarMajor, canon.BrightnessMieu, canon.TransformBit(canon.LayerNatal, canon.TransformKy)),
	}, nil)

	match := requirePattern(t, DetectWithDefinitions(view, DefaultDefinitions()), ID("liem_trinh_hoa_ky"))
	require.Equal(t, canon.BranchTy, match.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarLiemTrinh}, match.Stars)

	withoutKy := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarLiemTrinh, canon.BranchTy, canon.StarMajor, canon.BrightnessMieu, 0),
	}, nil)
	for _, match := range DetectWithDefinitions(withoutKy, DefaultDefinitions()) {
		require.NotEqual(t, ID("liem_trinh_hoa_ky"), match.ID)
	}
}
