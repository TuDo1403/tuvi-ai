package board

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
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
	require.Equal(t, "Thổ", stars[0].Element)
	require.Equal(t, "B", stars[0].Brightness)
	require.Equal(t, uint16(canon.StarBacSi), stars[1].StarID)
	require.Equal(t, "Bác sĩ", stars[1].Name)
	require.Empty(t, stars[1].Element)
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

func TestBuildDTOExposesPalacePhiHoaFlights(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(3, 12, 2004, 2, 30, false), conv)
	require.NoError(t, err)

	dto, err := Build(nc, conv)
	require.NoError(t, err)

	require.Len(t, dto.PhiHoa, canon.BranchCount*canon.TransformCount)
	source := canon.BranchTy
	locAssignment := ansao.NatalTuHoa(nc.Seats[source].Stem)[0]
	targetBranch := requirePlacementBranch(t, nc, locAssignment.Star)

	flight := requirePhiHoa(t, dto, source, canon.TransformLoc)
	require.Equal(t, uint8(source), flight.FromBranchID)
	require.Equal(t, lexicon.Vietnamese.Stem(nc.Seats[source].Stem), flight.FromStem)
	require.Equal(t, uint8(targetBranch), flight.ToBranchID)
	require.Equal(t, uint16(locAssignment.Star), flight.StarID)
	require.Equal(t, lexicon.Vietnamese.Transform(canon.TransformLoc), flight.Transform)
	require.Contains(t, flight.Label, flight.Star)
	require.Contains(t, flight.Label, flight.ToRole)
}

func TestBuildViewExposesProjectedCyclesAndStars(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	require.NoError(t, err)
	time := project.TimeCoord{Year: 2026, Month: 4, Day: 10}
	view, err := project.Project(nc, time, conv)
	require.NoError(t, err)

	dto, err := BuildView(nc, time, conv)
	require.NoError(t, err)

	annual := dto.Cells[view.Cycles.Annual.Palace]
	require.Contains(t, cycleLabels(annual.Cycles), "Lưu niên")
	monthly := dto.Cells[view.Cycles.Monthly.Palace]
	require.Contains(t, cycleLabels(monthly.Cycles), "Nguyệt hạn")
	daily := dto.Cells[view.Cycles.Daily.Palace]
	require.Contains(t, cycleLabels(daily.Cycles), "Nhật hạn")
	require.Equal(t, view.Cycles.Monthly.Palace.Add(9), view.Cycles.Daily.Palace)
	require.True(t, containsStarPrefix(dto, "L."), "projected board should include annual flowing stars")
	require.True(t, containsFlowStarWithElement(dto), "flowing stars should expose canonical star elements for coloring")
	require.Equal(t, len(view.Effective), starCount(dto), "projected board should render every effective placement")
}

func TestBuildViewLabelsProjectedTransformsWithLayerPrefix(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	require.NoError(t, err)
	time := project.TimeCoord{Year: 2026, Month: 4}
	view, err := project.Project(nc, time, conv)
	require.NoError(t, err)
	targetStar, transform := requireFirstAnnualTransform(t, view)

	dto, err := BuildView(nc, time, conv)
	require.NoError(t, err)

	star := requireStar(t, dto, targetStar)
	expected := lexicon.Vietnamese.SourcePrefix(canon.LayerAnnual) + " " + lexicon.Vietnamese.Transform(transform)
	require.Contains(t, star.Transforms, expected)
}

func TestStarDTOLabelsProjectedModifiersWithLayerPrefix(t *testing.T) {
	conv := convention.CohocVNReference()
	rp := resolve.ResolvedPlacement{
		Placement: chart.Placement{ID: canon.StarTuVi, At: canon.BranchThin, Source: chart.SourceRef{Layer: canon.LayerNatal}},
		Strength: resolve.EffectiveStrength{
			Modifiers: []resolve.StrengthModifier{
				{
					Kind:   canon.ModifierTriet,
					Source: chart.SourceRef{Layer: canon.LayerAnnual, Year: 2026},
				},
			},
		},
	}

	star := starDTO(rp, conv.Registry, lexicon.Vietnamese)

	require.Equal(t, []string{"L. Triệt"}, star.Modifiers)
}

func TestPalaceByRoleReturnsRequestedCell(t *testing.T) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromLunar(15, 6, 1990, false, 12, true), conv)
	require.NoError(t, err)
	dto, err := Build(nc, conv)
	require.NoError(t, err)

	self, ok := PalaceByRole(dto, canon.RoleSelf)
	require.True(t, ok)
	require.Equal(t, "Mệnh", self.Role)
	require.Equal(t, uint8(canon.RoleSelf), self.RoleID)
	require.False(t, self.Grid == GridCoord{}, "returned cell should preserve board coordinates")

	_, ok = PalaceByRole(dto, canon.PalaceRole(canon.RoleCount))
	require.False(t, ok)
}

func cycleLabels(cycles []CycleDTO) []string {
	labels := make([]string, 0, len(cycles))
	for _, cycle := range cycles {
		labels = append(labels, cycle.Label)
	}
	return labels
}

func containsStarPrefix(dto DTO, prefix string) bool {
	for _, cell := range dto.Cells {
		for _, star := range cell.Stars {
			if star.Prefix == prefix {
				return true
			}
		}
	}
	return false
}

func starCount(dto DTO) int {
	count := 0
	for _, cell := range dto.Cells {
		count += len(cell.Stars)
	}
	return count
}

func containsFlowStarWithElement(dto DTO) bool {
	for _, cell := range dto.Cells {
		for _, star := range cell.Stars {
			if star.Prefix != "" && star.Element != "" {
				return true
			}
		}
	}
	return false
}

func requireFirstAnnualTransform(t *testing.T, view project.ChartView) (canon.StarID, canon.Transform) {
	t.Helper()
	for _, rp := range view.Effective {
		for _, transform := range []canon.Transform{canon.TransformLoc, canon.TransformQuyen, canon.TransformKhoa, canon.TransformKy} {
			if rp.Transforms.Has(canon.LayerAnnual, transform) {
				return rp.ID, transform
			}
		}
	}
	t.Fatal("projected view should include at least one annual transform")
	return 0, 0
}

func requireStar(t *testing.T, dto DTO, id canon.StarID) StarDTO {
	t.Helper()
	for _, cell := range dto.Cells {
		for _, star := range cell.Stars {
			if star.StarID == uint16(id) {
				return star
			}
		}
	}
	t.Fatalf("star %d not found", id)
	return StarDTO{}
}

func requirePhiHoa(t *testing.T, dto DTO, from canon.Branch, transform canon.Transform) PhiHoaDTO {
	t.Helper()
	for _, flight := range dto.PhiHoa {
		if flight.FromBranchID == uint8(from) && flight.TransformID == uint8(transform) {
			return flight
		}
	}
	t.Fatalf("phi hoa flight from branch %d transform %d not found", from, transform)
	return PhiHoaDTO{}
}

func requirePlacementBranch(t *testing.T, nc *chart.NatalChart, star canon.StarID) canon.Branch {
	t.Helper()
	for _, placement := range nc.Placements {
		if placement.ID == star && placement.Source.Layer == canon.LayerNatal {
			return placement.At
		}
	}
	t.Fatalf("natal placement for star %d not found", star)
	return 0
}
