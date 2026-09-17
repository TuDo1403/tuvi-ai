package chart

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestOpposition(t *testing.T) {
	require.Equal(t, canon.BranchNgo, Opposition(canon.BranchTy))    // Tý ↔ Ngọ
	require.Equal(t, canon.BranchThin, Opposition(canon.BranchTuat)) // Tuất ↔ Thìn
	// opposition is its own inverse for every seat
	for b := canon.Branch(0); b < canon.BranchCount; b++ {
		require.Equal(t, b, Opposition(Opposition(b)))
	}
}

func TestViewingSetMenhAtTuat(t *testing.T) {
	// Mệnh at Tuất → tam phương tứ chính = {Tuất, Dần, Ngọ, Thìn}
	// (Mệnh + Tài Bạch + Quan Lộc + Thiên Di)
	got := ViewingSet(canon.BranchTuat)
	require.ElementsMatch(t,
		[]canon.Branch{canon.BranchTuat, canon.BranchDan, canon.BranchNgo, canon.BranchThin},
		got[:])
}

func TestTriadIsWaterTrine(t *testing.T) {
	// Thủy trine: Thân, Tý, Thìn
	got := Triad(canon.BranchTy)
	require.ElementsMatch(t,
		[]canon.Branch{canon.BranchTy, canon.BranchThin, canon.BranchThan},
		got[:])
}

func TestHarmonyAllSixPairs(t *testing.T) {
	pairs := [][2]canon.Branch{
		{canon.BranchTy, canon.BranchSuu},
		{canon.BranchDan, canon.BranchHoi},
		{canon.BranchMao, canon.BranchTuat},
		{canon.BranchThin, canon.BranchDau},
		{canon.BranchTi, canon.BranchThan},
		{canon.BranchNgo, canon.BranchMui},
	}
	for _, p := range pairs {
		require.Equal(t, p[1], Harmony(p[0]), "harmony of %d", p[0])
		require.Equal(t, p[0], Harmony(p[1]), "harmony of %d", p[1])
	}
}

func TestFlanking(t *testing.T) {
	l, r := Flanking(canon.BranchTy)
	require.Equal(t, canon.BranchHoi, l)
	require.Equal(t, canon.BranchSuu, r)
}
