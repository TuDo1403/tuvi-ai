package board

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
)

func TestBuildDTOExposesSquareCellsAndStars(t *testing.T) {
	conv := convention.CohocVNReference()
	s := ansao.SubjectFromLunar(15, 6, 1990, false, 12, true)
	nc, err := ansao.Build(s, conv)
	require.NoError(t, err)

	dto, err := Build(nc, conv)
	require.NoError(t, err)

	require.NotEmpty(t, dto.Center.BuildHash)
	require.Equal(t, "cohoc_vn_reference", dto.Center.Convention)
	require.Equal(t, "Dương", dto.Center.Polarity)
	require.Equal(t, "Thuận", dto.Center.Direction)
	require.Equal(t, "Nam", dto.Center.Gender)
	require.Equal(t, "Canh", dto.Center.YearStem)
	require.Equal(t, "Ngọ", dto.Center.YearBranch)
	require.Equal(t, "Ngọ", dto.Center.HourBranch)

	self := dto.Cells[nc.RoleAt[canon.RoleSelf]]
	require.Equal(t, "Mệnh", self.Role)
	require.Equal(t, "Sửu", self.Branch)
	require.True(t, self.IsBodySeat)
	require.NotEmpty(t, self.Stars)

	body := dto.Cells[nc.BodyAt]
	require.True(t, body.IsBodySeat)
	require.NotEmpty(t, body.Role)

	seenGrid := map[GridCoord]bool{}
	starCount := 0
	for _, cell := range dto.Cells {
		require.False(t, seenGrid[cell.Grid], "duplicate grid cell %+v", cell.Grid)
		seenGrid[cell.Grid] = true
		require.NotEmpty(t, cell.Branch)
		require.NotEmpty(t, cell.Stem)
		require.NotEmpty(t, cell.Role)
		starCount += len(cell.Stars)
	}
	require.Equal(t, 12, len(seenGrid))
	require.Equal(t, len(nc.Placements), starCount)
}

func TestBuildDTOSortsStarsByRegistryOrder(t *testing.T) {
	conv := convention.CohocVNReference()
	nc := &chart.NatalChart{Convention: conv.ID}
	nc.Seats[canon.BranchTy] = chart.Seat{Branch: canon.BranchTy, Stem: canon.StemGiap, Role: canon.RoleSelf}
	nc.RoleAt[canon.RoleSelf] = canon.BranchTy
	nc.Placements, nc.BySeat = chart.IndexBySeat([]chart.Placement{
		{ID: canon.StarBacSi, At: canon.BranchTy, Source: chart.SourceRef{Layer: canon.LayerNatal}},
		{ID: canon.StarTuVi, At: canon.BranchTy, Source: chart.SourceRef{Layer: canon.LayerNatal}},
	})

	dto, err := Build(nc, conv)
	require.NoError(t, err)

	stars := dto.Cells[canon.BranchTy].Stars
	require.Len(t, stars, 2)
	require.Equal(t, uint16(canon.StarTuVi), stars[0].StarID)
	require.Equal(t, "Tử vi", stars[0].Name)
	require.Equal(t, "B", stars[0].Brightness)
	require.Equal(t, uint16(canon.StarBacSi), stars[1].StarID)
	require.Equal(t, "Bác sĩ", stars[1].Name)
	require.Empty(t, stars[1].Brightness)
	// New fields present and well-formed even when empty.
	require.NotNil(t, stars[0].Transforms)
	require.NotNil(t, stars[0].Modifiers)
}

// TestTuHoaAppearsOnBoard builds a Giáp Ngọ chart (solar 15 Mar 2014, hour 7 → Giáp year)
// and verifies that Liêm Trinh carries "Hóa Lộc" in its Transforms slice.
// Giáp → Liêm Trinh=Hóa Lộc, Phá Quân=Hóa Quyền, Vũ Khúc=Hóa Khoa, Thái Dương=Hóa Kỵ.
func TestTuHoaAppearsOnBoard(t *testing.T) {
	conv := convention.CohocVNReference()
	s := ansao.SubjectFromSolar(15, 3, 2014, 7, 0, true) // Giáp Ngọ year
	nc, err := ansao.Build(s, conv)
	require.NoError(t, err)
	require.Equal(t, canon.StemGiap, nc.Subject.YearStem, "precondition: year stem must be Giáp")

	dto, err := Build(nc, conv)
	require.NoError(t, err)

	// Find Liêm Trinh across all cells.
	var liemTrinh *StarDTO
	for i := range dto.Cells {
		for j := range dto.Cells[i].Stars {
			star := &dto.Cells[i].Stars[j]
			if star.StarID == uint16(canon.StarLiemTrinh) {
				liemTrinh = star
				break
			}
		}
		if liemTrinh != nil {
			break
		}
	}
	require.NotNil(t, liemTrinh, "Liêm Trinh must appear on the board")
	require.Contains(t, liemTrinh.Transforms, lexicon.Vietnamese.Transform(canon.TransformLoc),
		"Giáp year: Liêm Trinh must carry Hóa Lộc")
}
