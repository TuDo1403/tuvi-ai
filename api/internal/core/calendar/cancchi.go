package calendar

import "tuvi/internal/core/canon"

// YearStemBranch returns the can-chi of a LUNAR year. The caller must pass the
// lunar year (e.g. from SolarToLunar), not the solar year — they differ around Tết.
// Stem index = (year+6) mod 10, Branch index = (year+8) mod 12, matching the
// canonical canon orderings (StemGiap=0, BranchTy=0).
func YearStemBranch(lunarYear int) (canon.Stem, canon.Branch) {
	stem := canon.Stem(((lunarYear+6)%canon.StemCount + canon.StemCount) % canon.StemCount)
	branch := canon.Branch(((lunarYear+8)%canon.BranchCount + canon.BranchCount) % canon.BranchCount)
	return stem, branch
}

// HourBranch maps a 24-hour clock hour (0–23) to its Earthly Branch. Giờ Tý spans
// 23:00–00:59, Sửu 01:00–02:59, and so on (each branch = two hours).
func HourBranch(hour int) canon.Branch {
	return canon.Branch(((hour + 1) / 2) % canon.BranchCount)
}
