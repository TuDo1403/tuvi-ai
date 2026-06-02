// Package canon holds the chart's canonical identities — pure codes with no
// display text. Vietnamese / Hán-Việt / chữ Hán names live in the lexicon,
// never here. No logic in the engine ever branches on a Vietnamese string.
package canon

// Branch is an Earthly Branch (Địa Chi): one of the 12 fixed seats of the chart
// ring, in canonical ring order. The visual board layout (GridCoord) is a
// separate presentation concern and is irrelevant to calculation.
type Branch uint8

const (
	BranchTy   Branch = iota // Tý
	BranchSuu                // Sửu
	BranchDan                // Dần
	BranchMao                // Mão
	BranchThin               // Thìn
	BranchTi                 // Tỵ  (romanized "Ti" to disambiguate from Tý)
	BranchNgo                // Ngọ
	BranchMui                // Mùi
	BranchThan               // Thân
	BranchDau                // Dậu
	BranchTuat               // Tuất
	BranchHoi                // Hợi
)

// BranchCount is the size of the ring.
const BranchCount = 12

// Add returns the branch n seats away around the ring; n may be negative.
func (b Branch) Add(n int) Branch {
	x := (int(b) + n) % BranchCount
	if x < 0 {
		x += BranchCount
	}
	return Branch(x)
}
