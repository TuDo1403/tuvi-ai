package calendar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestYearStemBranch(t *testing.T) {
	// Well-known can-chi years (computed from the LUNAR year).
	cases := []struct {
		year   int
		stem   canon.Stem
		branch canon.Branch
	}{
		{1984, canon.StemGiap, canon.BranchTy},   // Giáp Tý
		{2000, canon.StemCanh, canon.BranchThin}, // Canh Thìn
		{2024, canon.StemGiap, canon.BranchThin}, // Giáp Thìn
		{1990, canon.StemCanh, canon.BranchNgo},  // Canh Ngọ
	}
	for _, c := range cases {
		s, b := YearStemBranch(c.year)
		require.Equalf(t, c.stem, s, "stem for %d", c.year)
		require.Equalf(t, c.branch, b, "branch for %d", c.year)
	}
}

func TestHourBranch(t *testing.T) {
	cases := []struct {
		hour   int
		branch canon.Branch
	}{
		{23, canon.BranchTy},  // giờ Tý starts at 23:00
		{0, canon.BranchTy},   // 00:xx still Tý
		{1, canon.BranchSuu},
		{2, canon.BranchSuu},
		{11, canon.BranchNgo}, // 11:xx is Ngọ
		{12, canon.BranchNgo}, // 12:xx is Ngọ
		{13, canon.BranchMui},
		{22, canon.BranchHoi},
	}
	for _, c := range cases {
		require.Equalf(t, c.branch, HourBranch(c.hour), "hour %d", c.hour)
	}
}
