package ansao

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestLocTonPosition(t *testing.T) {
	tests := []struct {
		stem canon.Stem
		want canon.Branch
	}{
		{canon.StemGiap, canon.BranchDan},
		{canon.StemAt, canon.BranchMao},
		{canon.StemBinh, canon.BranchTi},
		{canon.StemDinh, canon.BranchNgo},
		{canon.StemMau, canon.BranchTi},
		{canon.StemKy, canon.BranchNgo},
		{canon.StemCanh, canon.BranchThan},
		{canon.StemTan, canon.BranchDau},
		{canon.StemNham, canon.BranchHoi},
		{canon.StemQuy, canon.BranchTy},
	}
	for _, tt := range tests {
		require.Equal(t, tt.want, LocTonPosition(tt.stem), "stem %d", tt.stem)
	}
}

func TestPlaceLocTonRingReversed(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceLocTonRing(canon.StemMau, false) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchTi, got[canon.StarLocTon])
	require.Equal(t, canon.BranchTi, got[canon.StarBacSi])
	require.Equal(t, canon.BranchThin, got[canon.StarLucSi])
	require.Equal(t, canon.BranchMao, got[canon.StarThanhLong])
	require.Equal(t, canon.BranchNgo, got[canon.StarKinhDuong])
	require.Equal(t, canon.BranchThin, got[canon.StarDaLa])
	require.Len(t, got, 15)
}

func TestPlaceThaiTueRing(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceThaiTueRing(canon.BranchNgo) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchNgo, got[canon.StarThaiTue])
	require.Equal(t, canon.BranchMui, got[canon.StarThieuDuong])
	require.Equal(t, canon.BranchThan, got[canon.StarTangMon])
	require.Equal(t, canon.BranchDau, got[canon.StarThieuAm])
	require.Equal(t, canon.BranchTuat, got[canon.StarQuanPhu])
	require.Equal(t, canon.BranchHoi, got[canon.StarTuPhu])
	require.Equal(t, canon.BranchTy, got[canon.StarTuePha])
	require.Equal(t, canon.BranchSuu, got[canon.StarLongDuc])
	require.Equal(t, canon.BranchDan, got[canon.StarBachHo])
	require.Equal(t, canon.BranchMao, got[canon.StarPhucDuc])
	require.Equal(t, canon.BranchThin, got[canon.StarDieuKhach])
	require.Equal(t, canon.BranchTi, got[canon.StarTrucPhu])
	require.Len(t, got, 12)
}

func TestPlaceBoundaryRoleStars(t *testing.T) {
	var roleAt [canon.RoleCount]canon.Branch
	roleAt[canon.RoleHealth] = canon.BranchTy
	roleAt[canon.RoleFriends] = canon.BranchNgo

	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceBoundaryRoleStars(roleAt) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchThin, got[canon.StarThienLa])
	require.Equal(t, canon.BranchTuat, got[canon.StarDiaVong])
	require.Equal(t, canon.BranchTy, got[canon.StarThienSu])
	require.Equal(t, canon.BranchNgo, got[canon.StarThienThuong])
	require.Len(t, got, 4)
}

func TestPlaceHourStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceHourStars(canon.BranchMao) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchMui, got[canon.StarVanXuong])
	require.Equal(t, canon.BranchMui, got[canon.StarVanKhuc])
	require.Equal(t, canon.BranchThan, got[canon.StarDiaKhong])
	require.Equal(t, canon.BranchDan, got[canon.StarDiaKiep])
	require.Len(t, got, 4)
}

func TestPlaceMonthStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceMonthStars(7) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchTuat, got[canon.StarTaPhu])
	require.Equal(t, canon.BranchThin, got[canon.StarHuuBat])
	require.Equal(t, canon.BranchMao, got[canon.StarThienHinh])
	require.Equal(t, canon.BranchMui, got[canon.StarThienRieu])
	require.Equal(t, canon.BranchMui, got[canon.StarThienY])
	require.Equal(t, canon.BranchDan, got[canon.StarThienGiai])
	require.Equal(t, canon.BranchSuu, got[canon.StarDiaGiai])
	require.Len(t, got, 7)
}

func TestPlaceStemStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceStemStars(canon.StemCanh) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchNgo, got[canon.StarThienKhoi])
	require.Equal(t, canon.BranchDan, got[canon.StarThienViet])
	require.Equal(t, canon.BranchHoi, got[canon.StarThienQuan])
	require.Equal(t, canon.BranchNgo, got[canon.StarThienPhuc])
	require.Equal(t, canon.BranchDan, got[canon.StarThienTru])
	require.Equal(t, canon.BranchThan, got[canon.StarLuuHa])
	require.Equal(t, canon.BranchThin, got[canon.StarQuocAn])
	require.Equal(t, canon.BranchSuu, got[canon.StarDuongPhu])
	require.Equal(t, canon.BranchHoi, got[canon.StarVanTinh])
	require.Len(t, got, 9)
}

func TestPlaceYearBranchStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceYearBranchStars(canon.BranchNgo) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchThan, got[canon.StarThienMa])
	require.Equal(t, canon.BranchMao, got[canon.StarDaoHoa])
	require.Equal(t, canon.BranchDau, got[canon.StarHongLoan])
	require.Equal(t, canon.BranchMao, got[canon.StarThienHi])
	require.Equal(t, canon.BranchThan, got[canon.StarCoThan])
	require.Equal(t, canon.BranchThin, got[canon.StarQuaTu])
	require.Equal(t, canon.BranchTuat, got[canon.StarHoaCai])
	require.Equal(t, canon.BranchTuat, got[canon.StarLongTri])
	require.Equal(t, canon.BranchThin, got[canon.StarPhuongCac])
	require.Equal(t, canon.BranchThin, got[canon.StarGiaiThan])
	require.Equal(t, canon.BranchHoi, got[canon.StarKiepSat])
	require.Equal(t, canon.BranchTy, got[canon.StarThienKhoc])
	require.Equal(t, canon.BranchTy, got[canon.StarThienHu])
	require.Equal(t, canon.BranchTi, got[canon.StarPhaToai])
	require.Equal(t, canon.BranchMao, got[canon.StarThienDuc])
	require.Equal(t, canon.BranchHoi, got[canon.StarNguyetDuc])
	require.Len(t, got, 16)
}

func TestPlaceDayStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceDayStars(8, 2, canon.BranchTy) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchTy, got[canon.StarTamThai])
	require.Equal(t, canon.BranchDan, got[canon.StarBatToa])
	require.Equal(t, canon.BranchThin, got[canon.StarAnQuang])
	require.Equal(t, canon.BranchTuat, got[canon.StarThienQuy])
	require.Len(t, got, 4)
}

func TestPlaceDauQuan(t *testing.T) {
	got := PlaceDauQuan(canon.BranchNgo, 6, canon.BranchDau)
	require.Equal(t, canon.StarDauQuan, got.ID)
	require.Equal(t, canon.BranchTuat, got.At)
}

func TestPlaceSecondaryAnchorStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceSecondaryAnchorStars(canon.BranchNgo, canon.BranchMao) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchMui, got[canon.StarThienKhong])
	require.Equal(t, canon.BranchTi, got[canon.StarPhongCao])
	require.Equal(t, canon.BranchDau, got[canon.StarThaiPhu])
	require.Len(t, got, 3)
}

func TestPlaceMenhThanYearStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceMenhThanYearStars(canon.BranchTuat, canon.BranchThin, canon.BranchNgo) {
		got[p.ID] = p.At
	}

	require.Equal(t, canon.BranchThin, got[canon.StarThienTai])
	require.Equal(t, canon.BranchTuat, got[canon.StarThienTho])
	require.Len(t, got, 2)
}

func TestPlaceFireBellStars(t *testing.T) {
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceFireBellStars(canon.BranchTy, true, canon.BranchTy) {
		got[p.ID] = p.At
	}
	require.Equal(t, canon.BranchDan, got[canon.StarHoaTinh])
	require.Equal(t, canon.BranchTuat, got[canon.StarLinhTinh])

	got = map[canon.StarID]canon.Branch{}
	for _, p := range PlaceFireBellStars(canon.BranchDan, false, canon.BranchMui) {
		got[p.ID] = p.At
	}
	require.Equal(t, canon.BranchNgo, got[canon.StarHoaTinh])
	require.Equal(t, canon.BranchTuat, got[canon.StarLinhTinh])
}
