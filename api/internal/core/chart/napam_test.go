package chart

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestNapAmElement(t *testing.T) {
	// classical nạp-âm anchors
	cases := []struct {
		stem   canon.Stem
		branch canon.Branch
		elem   canon.Element
	}{
		{canon.StemGiap, canon.BranchTy, canon.ElementMetal},   // Giáp Tý = Hải Trung Kim
		{canon.StemBinh, canon.BranchDan, canon.ElementFire},   // Bính Dần = Lư Trung Hỏa
		{canon.StemMau, canon.BranchThin, canon.ElementWood},   // Mậu Thìn = Đại Lâm Mộc
		{canon.StemCanh, canon.BranchNgo, canon.ElementEarth},  // Canh Ngọ = Lộ Bàng Thổ
		{canon.StemBinh, canon.BranchTy, canon.ElementWater},   // Bính Tý = Giản Hạ Thủy
		{canon.StemKy, canon.BranchSuu, canon.ElementFire},     // Kỷ Sửu → Fire (chart Mệnh@Sửu, Hỏa lục)
		{canon.StemBinh, canon.BranchTuat, canon.ElementEarth}, // Bính Tuất → Earth (Thổ ngũ)
	}
	for _, c := range cases {
		require.Equalf(t, c.elem, NapAmElement(c.stem, c.branch), "napam %d/%d", c.stem, c.branch)
	}
}

func TestBureauFromElement(t *testing.T) {
	require.Equal(t, BureauWater2, BureauFromElement(canon.ElementWater))
	require.Equal(t, BureauFire6, BureauFromElement(canon.ElementFire))
	require.Equal(t, 6, BureauNumber(BureauFire6))
	require.Equal(t, 2, BureauNumber(BureauWater2))
}
