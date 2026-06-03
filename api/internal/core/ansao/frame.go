// Package ansao is the an-sao engine: it builds an immutable NatalChart from a
// Subject via pure, documented rules. No I/O.
package ansao

import "tuvi/internal/core/canon"

// PolarityOf: even-indexed stems (Giáp, Bính, Mậu, Canh, Nhâm) are Dương.
func PolarityOf(yearStem canon.Stem) canon.Polarity {
	if int(yearStem)%2 == 0 {
		return canon.Yang
	}
	return canon.Yin
}

// Forward reports the thuận (forward) direction for đại-hạn / vòng Tràng Sinh:
// true for Dương Nam or Âm Nữ; false (nghịch) for Dương Nữ or Âm Nam.
func Forward(p canon.Polarity, male bool) bool {
	return (p == canon.Yang) == male
}

// MenhBranch = Dần + (lunarMonth-1) - hourIndex, where hourIndex is the hour branch
// as Tý=0 (i.e. its canon.Branch value). Leap months use the same numeric lunarMonth
// (the leap flag is not consulted here); the giờ-Tý 23:00 boundary is handled upstream
// by calendar.HourBranch.
func MenhBranch(lunarMonth int, hourBranch canon.Branch) canon.Branch {
	return canon.BranchDan.Add(lunarMonth - 1).Add(-int(hourBranch))
}

// ThanBranch = Dần + (lunarMonth-1) + hourIndex.
func ThanBranch(lunarMonth int, hourBranch canon.Branch) canon.Branch {
	return canon.BranchDan.Add(lunarMonth - 1).Add(int(hourBranch))
}

// danStem is the stem of the Dần palace (ngũ hổ độn): (yearStem*2 + 2) mod 10.
func danStem(yearStem canon.Stem) canon.Stem {
	return canon.Stem((int(yearStem)*2 + 2) % 10)
}

// PalaceStem returns the stem of the palace at branch b under a given year stem.
func PalaceStem(yearStem canon.Stem, b canon.Branch) canon.Stem {
	off := (int(b) - int(canon.BranchDan) + 12) % 12
	return canon.Stem((int(danStem(yearStem)) + off) % 10)
}

// roleOrder is the palace-role sequence going forward (branch +1) from Mệnh,
// verified against cohoc (Phụ Mẫu = Mệnh+1).
var roleOrder = [12]canon.PalaceRole{
	canon.RoleSelf, canon.RoleParents, canon.RoleFortune, canon.RoleProperty,
	canon.RoleCareer, canon.RoleFriends, canon.RoleTravel, canon.RoleHealth,
	canon.RoleWealth, canon.RoleChildren, canon.RoleSpouse, canon.RoleSiblings,
}
