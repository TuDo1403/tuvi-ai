package chart

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestIndexBySeatGroupsContiguously(t *testing.T) {
	// Deliberately unsorted input across three seats.
	in := []Placement{
		{ID: 10, At: canon.BranchNgo},
		{ID: 20, At: canon.BranchTy},
		{ID: 11, At: canon.BranchNgo},
		{ID: 21, At: canon.BranchTy},
		{ID: 30, At: canon.BranchTuat},
	}
	sorted, bySeat := IndexBySeat(in)

	// Every seat's range must point to a contiguous run all sharing that branch.
	for b := canon.Branch(0); b < canon.BranchCount; b++ {
		r := bySeat[b]
		for _, p := range sorted[r.Off : r.Off+r.Len] {
			require.Equal(t, b, p.At)
		}
	}
	require.Equal(t, uint16(2), bySeat[canon.BranchTy].Len)
	require.Equal(t, uint16(2), bySeat[canon.BranchNgo].Len)
	require.Equal(t, uint16(1), bySeat[canon.BranchTuat].Len)
	require.Equal(t, uint16(0), bySeat[canon.BranchDan].Len)
}

func TestNatalAtAndRoleAt(t *testing.T) {
	sorted, bySeat := IndexBySeat([]Placement{
		{ID: 1, At: canon.BranchTuat},
		{ID: 2, At: canon.BranchTuat},
	})
	c := &NatalChart{Placements: sorted, BySeat: bySeat}
	c.RoleAt[canon.RoleSelf] = canon.BranchTuat
	c.BodyAt = canon.BranchTy

	require.Len(t, c.NatalAt(canon.BranchTuat), 2)
	require.Empty(t, c.NatalAt(canon.BranchDan))
	require.Equal(t, canon.BranchTuat, c.SeatOf(canon.RoleSelf))
}
