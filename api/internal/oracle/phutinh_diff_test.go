package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
)

var locTonRing = []canon.StarID{
	canon.StarLocTon,
	canon.StarKinhDuong,
	canon.StarDaLa,
	canon.StarBacSi,
	canon.StarLucSi,
	canon.StarThanhLong,
	canon.StarTieuHao,
	canon.StarTuongQuan,
	canon.StarTauThu,
	canon.StarPhiLiem,
	canon.StarHiThan,
	canon.StarBenhPhu,
	canon.StarDaiHao,
	canon.StarPhucBinh,
	canon.StarQuanPhuOffice,
}

var thaiTueRing = []canon.StarID{
	canon.StarThaiTue,
	canon.StarThieuDuong,
	canon.StarTangMon,
	canon.StarThieuAm,
	canon.StarQuanPhu,
	canon.StarTuPhu,
	canon.StarTuePha,
	canon.StarLongDuc,
	canon.StarBachHo,
	canon.StarPhucDuc,
	canon.StarDieuKhach,
	canon.StarTrucPhu,
}

var boundaryRoleStars = []canon.StarID{
	canon.StarThienLa,
	canon.StarDiaVong,
	canon.StarThienSu,
	canon.StarThienThuong,
}

var hourStars = []canon.StarID{
	canon.StarVanXuong,
	canon.StarVanKhuc,
	canon.StarDiaKhong,
	canon.StarDiaKiep,
}

var monthStars = []canon.StarID{
	canon.StarTaPhu,
	canon.StarHuuBat,
	canon.StarThienHinh,
	canon.StarThienRieu,
	canon.StarThienY,
	canon.StarThienGiai,
	canon.StarDiaGiai,
}

var stemStars = []canon.StarID{
	canon.StarThienKhoi,
	canon.StarThienViet,
	canon.StarThienQuan,
	canon.StarThienPhuc,
	canon.StarThienTru,
	canon.StarLuuHa,
	canon.StarQuocAn,
	canon.StarDuongPhu,
	canon.StarVanTinh,
}

var yearBranchStars = []canon.StarID{
	canon.StarThienMa,
	canon.StarDaoHoa,
	canon.StarHongLoan,
	canon.StarThienHi,
	canon.StarCoThan,
	canon.StarQuaTu,
	canon.StarHoaCai,
	canon.StarLongTri,
	canon.StarPhuongCac,
	canon.StarGiaiThan,
	canon.StarKiepSat,
	canon.StarThienKhoc,
	canon.StarThienHu,
	canon.StarPhaToai,
	canon.StarThienDuc,
	canon.StarNguyetDuc,
}

var dayStars = []canon.StarID{
	canon.StarTamThai,
	canon.StarBatToa,
	canon.StarAnQuang,
	canon.StarThienQuy,
}

var dauQuanStars = []canon.StarID{
	canon.StarDauQuan,
}

var secondaryAnchorStars = []canon.StarID{
	canon.StarThienKhong,
	canon.StarPhongCao,
	canon.StarThaiPhu,
}

var menhThanYearStars = []canon.StarID{
	canon.StarThienTai,
	canon.StarThienTho,
}

var fireBellStars = []canon.StarID{
	canon.StarHoaTinh,
	canon.StarLinhTinh,
}

func TestLocTonRingDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range locTonRing {
			require.Containsf(t, theirs, id, "%s: cohoc missing Lộc Tồn ring star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing Lộc Tồn ring star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: Lộc Tồn ring star %d", f.Name, id)
		}
	}
}

func TestThaiTueRingDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range thaiTueRing {
			require.Containsf(t, theirs, id, "%s: cohoc missing Thái Tuế ring star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing Thái Tuế ring star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: Thái Tuế ring star %d", f.Name, id)
		}
	}
}

func TestBoundaryRoleStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range boundaryRoleStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing boundary/role star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing boundary/role star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: boundary/role star %d", f.Name, id)
		}
	}
}

func TestHourStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range hourStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing hour star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing hour star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: hour star %d", f.Name, id)
		}
	}
}

func TestMonthStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range monthStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing month star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing month star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: month star %d", f.Name, id)
		}
	}
}

func TestStemStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range stemStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing stem star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing stem star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: stem star %d", f.Name, id)
		}
	}
}

func TestYearBranchStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range yearBranchStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing year-branch star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing year-branch star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: year-branch star %d", f.Name, id)
		}
	}
}

func TestDayStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range dayStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing day star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing day star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: day star %d", f.Name, id)
		}
	}
}

func TestDauQuanDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range dauQuanStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing Đẩu Quân star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing Đẩu Quân star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: Đẩu Quân star %d", f.Name, id)
		}
	}
}

func TestSecondaryAnchorStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range secondaryAnchorStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing secondary anchor star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing secondary anchor star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: secondary anchor star %d", f.Name, id)
		}
	}
}

func TestMenhThanYearStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range menhThanYearStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing Mệnh/Thân year star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing Mệnh/Thân year star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: Mệnh/Thân year star %d", f.Name, id)
		}
	}
}

func TestFireBellStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range fireBellStars {
			require.Containsf(t, theirs, id, "%s: cohoc missing Hỏa/Linh star %d", f.Name, id)
			require.Containsf(t, ours, id, "%s: ours missing Hỏa/Linh star %d", f.Name, id)
			require.Equalf(t, theirs[id], ours[id], "%s: Hỏa/Linh star %d", f.Name, id)
		}
	}
}

func TestKnownNatalStarDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}

		require.Lenf(t, theirs, 93, "%s: cohoc known natal stars", f.Name)
		require.Lenf(t, ours, 93, "%s: our natal stars", f.Name)
		for id, branch := range theirs {
			require.Containsf(t, ours, id, "%s: ours missing known natal star %d", f.Name, id)
			require.Equalf(t, branch, ours[id], "%s: known natal star %d", f.Name, id)
		}
	}
}
