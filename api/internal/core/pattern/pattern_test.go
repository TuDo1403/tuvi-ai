package pattern

import (
	"fmt"
	"strings"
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
		ID("liem_tham_ty_hoi"):               {"Liêm Tham Tỵ Hợi", []canon.StarID{canon.StarLiemTrinh, canon.StarThamLang}, []RelationMode{RelationConjunction}},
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
		ID("liem_tham_ty_hoi"),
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

func TestDetectWithDefinitionsByFocusReportsFocusPalace(t *testing.T) {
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

	matches := DetectWithDefinitionsByFocus(view, []Definition{
		{
			ID:        ID("opposition_pair"),
			Name:      "Opposition Pair",
			Required:  []canon.StarID{canon.StarTaPhu, canon.StarHuuBat},
			Relations: []RelationMode{RelationOpposition},
			Scope:     ScopeNatal,
		},
	})

	require.Len(t, matches, 2)
	require.ElementsMatch(t, []canon.Branch{canon.BranchTy, canon.BranchNgo}, []canon.Branch{matches[0].Focus, matches[1].Focus})
	for _, fm := range matches {
		require.Equal(t, ID("opposition_pair"), fm.Match.ID)
		require.ElementsMatch(t, []canon.Branch{canon.BranchTy, canon.BranchNgo}, fm.Match.Branches)
	}
}

func TestDetectWithDefinitionsByFocusExplainsMatchedRequirements(t *testing.T) {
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

	matches := DetectWithDefinitionsByFocus(view, []Definition{
		{
			ID:        ID("opposition_pair"),
			Name:      "Opposition Pair",
			Required:  []canon.StarID{canon.StarTaPhu, canon.StarHuuBat},
			Relations: []RelationMode{RelationOpposition},
			Scope:     ScopeNatal,
		},
	})

	require.NotEmpty(t, matches)
	require.Equal(t, RelationOpposition, matches[0].Match.Relation)
	require.Equal(t, matches[0].Focus, matches[0].Match.Focus)
	require.Len(t, matches[0].Match.Explanation, 2)
	require.Equal(t, RequirementStar, matches[0].Match.Explanation[0].Kind)
	require.Equal(t, canon.StarTaPhu, matches[0].Match.Explanation[0].Star)
	require.Contains(t, matches[0].Match.Explanation[0].Branches, canon.BranchTy)
	require.NotEmpty(t, matches[0].Match.Explanation[0].Placements)
}

func TestDetectWithDefinitionsMatchesTransformRequirements(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarVanXuong, canon.BranchTy, canon.StarAssist, canon.BrightnessNone, canon.TransformBits(0).Set(canon.LayerNatal, canon.TransformKy)),
	}, nil)

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("transform_requirement"),
			Name:      "Transform Requirement",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				StarRequirement(canon.StarVanXuong),
				TransformRequirement(canon.TransformKy),
			},
		},
	})

	match := requirePattern(t, matches, ID("transform_requirement"))
	require.ElementsMatch(t, []canon.Branch{canon.BranchTy}, match.Branches)
	require.ElementsMatch(t, []canon.StarID{canon.StarVanXuong}, match.Stars)
	require.Len(t, match.Placements, 1)
}

func TestDetectWithDefinitionsMatchesMarkerRequirements(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarTuVi, canon.BranchTy, canon.StarMajor, canon.BrightnessMieu, 0),
	}, []chart.MarkerSpan{
		{Kind: canon.MarkerTriet, Seats: [2]canon.Branch{canon.BranchTy, canon.BranchSuu}, Source: chart.SourceRef{Layer: canon.LayerNatal}},
	})

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("marker_requirement"),
			Name:      "Marker Requirement",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				StarRequirement(canon.StarTuVi),
				MarkerRequirement(canon.MarkerTriet),
			},
		},
	})

	match := requirePattern(t, matches, ID("marker_requirement"))
	require.ElementsMatch(t, []canon.Branch{canon.BranchTy}, match.Branches)
}

func TestDetectWithDefinitionsMatchesEmptyMajorPalaceAndExaltedSelfElement(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarDiaKhong, canon.BranchTy, canon.StarMalefic, canon.BrightnessDac, 0),
	}, nil)
	view.Natal.Subject.YearStem = canon.StemBinh
	view.Natal.Subject.YearBranch = canon.BranchDan
	view.Natal.Seats[canon.BranchTy].Element = canon.ElementMetal
	view.Natal.RoleAt[canon.RoleSelf] = canon.BranchTy

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("vcd_exalted_self_element"),
			Name:      "VCD Exalted Self Element",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				EmptyMajorPalaceRequirement(),
				StarRequirement(canon.StarDiaKhong),
				ExaltedSelfElementRequirement(canon.StarDiaKhong),
			},
		},
	})

	requirePattern(t, matches, ID("vcd_exalted_self_element"))
}

func TestDetectWithDefinitionsMatchesDaLaAgainstBirthYearElement(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarDaLa, canon.BranchTy, canon.StarMalefic, canon.BrightnessDac, 0),
	}, nil)
	view.Natal.Subject.YearStem = canon.StemGiap
	view.Natal.Subject.YearBranch = canon.BranchTy
	view.Natal.Seats[canon.BranchTy].Element = canon.ElementFire
	view.Natal.RoleAt[canon.RoleSelf] = canon.BranchTy

	matches := DetectWithDefinitions(view, DefaultDefinitions())

	match := requirePattern(t, matches, ID("vcd_da_la_dac_dia_hop_hanh_voi_menh"))
	require.Equal(t, canon.BranchTy, match.Focus)
	require.ElementsMatch(t, []canon.StarID{canon.StarDaLa}, match.Stars)
}

func TestDetectWithDefinitionsRejectsEmptyMajorPalaceWhenMajorStarPresent(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarDiaKhong, canon.BranchTy, canon.StarMalefic, canon.BrightnessDac, 0),
		syntheticPlacement(canon.StarTuVi, canon.BranchTy, canon.StarMajor, canon.BrightnessMieu, 0),
	}, nil)
	view.Natal.Subject.YearStem = canon.StemBinh
	view.Natal.Subject.YearBranch = canon.BranchDan
	view.Natal.Seats[canon.BranchTy].Element = canon.ElementFire
	view.Natal.RoleAt[canon.RoleSelf] = canon.BranchTy

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("vcd_rejected"),
			Name:      "VCD Rejected",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				EmptyMajorPalaceRequirement(),
				StarRequirement(canon.StarDiaKhong),
				ExaltedSelfElementRequirement(canon.StarDiaKhong),
			},
		},
	})

	require.Empty(t, matches)
}

func TestDetectWithDefinitionsMatchesLifeStageRequirements(t *testing.T) {
	view := syntheticPatternView([]resolve.ResolvedPlacement{
		syntheticPlacement(canon.StarThienMa, canon.BranchTy, canon.StarAssist, canon.BrightnessNone, 0),
	}, nil)
	view.Natal.Seats[canon.BranchTy].LifeStage = canon.LifeOffice

	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:        ID("life_stage_requirement"),
			Name:      "Life Stage Requirement",
			Relations: []RelationMode{RelationConjunction},
			Scope:     ScopeNatal,
			Requirements: []Requirement{
				StarRequirement(canon.StarThienMa),
				LifeStageRequirement(canon.LifeOffice),
			},
		},
	})

	requirePattern(t, matches, ID("life_stage_requirement"))
}

func TestDetectWithDefinitionsUsesProvidedRegistry(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	require.NoError(t, err)
	view, err := project.Project(nc, project.TimeCoord{Year: 2026}, conv)
	require.NoError(t, err)

	customID := ID("custom_spt")
	matches := DetectWithDefinitions(view, []Definition{
		{
			ID:       customID,
			Name:     "Custom SPT",
			Required: []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang},
			Relation: RelationTriad,
			Scope:    ScopeNatal,
		},
	})

	match := requirePattern(t, matches, customID)
	require.Equal(t, "Custom SPT", match.Name)
	require.ElementsMatch(t, []canon.StarID{canon.StarThatSat, canon.StarPhaQuan, canon.StarThamLang}, match.Stars)
}

func requireDefinition(t *testing.T, defs []Definition, id ID) Definition {
	t.Helper()
	for _, def := range defs {
		if def.ID == id {
			return def
		}
	}
	require.Failf(t, "missing definition", "definition %s not found in %v", id, defs)
	return Definition{}
}

func requirePattern(t *testing.T, matches []Match, id ID) Match {
	t.Helper()
	for _, m := range matches {
		if m.ID == id {
			return m
		}
	}
	require.Failf(t, "missing pattern", "pattern %s not found in %v", id, matches)
	return Match{}
}

func syntheticPatternView(placements []resolve.ResolvedPlacement, markers []chart.MarkerSpan) project.ChartView {
	nc := &chart.NatalChart{}
	nc.RoleAt[canon.RoleSelf] = canon.BranchTy
	for i := 0; i < canon.BranchCount; i++ {
		nc.Seats[i] = chart.Seat{Branch: canon.Branch(i)}
	}
	return project.ChartView{
		Natal:     nc,
		Effective: placements,
		Markers:   markers,
	}
}

func syntheticPlacement(star canon.StarID, branch canon.Branch, class canon.StarKind, brightness canon.Brightness, transforms canon.TransformBits) resolve.ResolvedPlacement {
	return resolve.ResolvedPlacement{
		Placement: chart.Placement{
			ID:     star,
			At:     branch,
			Source: chart.SourceRef{Layer: canon.LayerNatal},
		},
		Brightness: brightness,
		Transforms: transforms,
		Class:      class,
	}
}

func syntheticPlacementInLayer(star canon.StarID, branch canon.Branch, layer canon.SourceLayer) resolve.ResolvedPlacement {
	placement := syntheticPlacement(star, branch, canon.StarAssist, canon.BrightnessNone, 0)
	placement.Source.Layer = layer
	return placement
}

func placementSets(matches []Match) []string {
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		parts := make([]string, 0, len(match.Placements))
		for _, placement := range match.Placements {
			parts = append(parts, fmt.Sprintf("%d", placement))
		}
		out = append(out, strings.Join(parts, ","))
	}
	return out
}
