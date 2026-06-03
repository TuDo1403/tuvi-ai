package ansao

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

// truongSinhStart returns the branch where Trường Sinh (the first of the 12 vòng
// Tràng Sinh stages) begins for a Cục. Thủy nhị and Thổ ngũ cục share Thân.
// Derived from the oracle fixtures and locked by TestTrangSinhDifferential.
func truongSinhStart(b chart.Bureau) canon.Branch {
	switch b {
	case chart.BureauWood3:
		return canon.BranchHoi
	case chart.BureauMetal4:
		return canon.BranchTi // Tỵ
	case chart.BureauFire6:
		return canon.BranchDan
	default: // Thủy nhị & Thổ ngũ cục
		return canon.BranchThan
	}
}

// PlaceTrangSinh maps each branch to its vòng Tràng Sinh stage. The cycle starts
// at Trường Sinh (truongSinhStart) and advances one branch per stage — thuận when
// forward (Dương Nam / Âm Nữ), nghịch otherwise — the same direction as đại hạn.
// All 12 stages are placed, one per branch.
func PlaceTrangSinh(bureau chart.Bureau, forward bool) [canon.BranchCount]canon.LifeStage {
	var out [canon.BranchCount]canon.LifeStage
	start := truongSinhStart(bureau)
	step := 1
	if !forward {
		step = -1
	}
	for i := 0; i < canon.BranchCount; i++ {
		out[start.Add(step*i)] = canon.LifeStage(i)
	}
	return out
}
