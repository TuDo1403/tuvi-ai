package ansao

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestTuViPosition(t *testing.T) {
	require.Equal(t, canon.BranchSuu, TuViPosition(6, 25)) // Hỏa lục, day 25 → Sửu (chart 1)
	require.Equal(t, canon.BranchNgo, TuViPosition(5, 25)) // Thổ ngũ, day 25 → Ngọ
}

func TestPlaceChinhTinh(t *testing.T) {
	// Tử Vi at Sửu (chart 1) — full 14-star layout incl. all four conjunctions.
	want := map[canon.StarID]canon.Branch{
		canon.StarTuVi:       canon.BranchSuu,
		canon.StarThienCo:    canon.BranchTy,
		canon.StarThaiDuong:  canon.BranchTuat,
		canon.StarVuKhuc:     canon.BranchDau,
		canon.StarThienDong:  canon.BranchThan,
		canon.StarLiemTrinh:  canon.BranchTi, // Tỵ — with Tham Lang
		canon.StarThienPhu:   canon.BranchMao,
		canon.StarThaiAm:     canon.BranchThin,
		canon.StarThamLang:   canon.BranchTi, // Tỵ — Liêm-Tham conjoin
		canon.StarCuMon:      canon.BranchNgo,
		canon.StarThienTuong: canon.BranchMui,
		canon.StarThienLuong: canon.BranchThan, // Đồng-Lương conjoin
		canon.StarThatSat:    canon.BranchDau,  // Vũ-Sát conjoin
		canon.StarPhaQuan:    canon.BranchSuu,  // Tử-Phá conjoin
	}
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceChinhTinh(canon.BranchSuu) {
		got[p.ID] = p.At
	}
	require.Len(t, got, 14)
	for id, br := range want {
		require.Equalf(t, br, got[id], "star %d", id)
	}
}
