package canon

// Stem is a Heavenly Stem (Thiên Can): one of 10, in canonical order.
type Stem uint8

const (
	StemGiap Stem = iota // Giáp
	StemAt               // Ất
	StemBinh             // Bính
	StemDinh             // Đinh
	StemMau              // Mậu
	StemKy               // Kỷ
	StemCanh             // Canh
	StemTan              // Tân
	StemNham             // Nhâm
	StemQuy              // Quý
)

// StemCount is the number of Heavenly Stems.
const StemCount = 10

// Add returns the stem n steps away around the 10-cycle; n may be negative.
func (s Stem) Add(n int) Stem {
	x := (int(s) + n) % StemCount
	if x < 0 {
		x += StemCount
	}
	return Stem(x)
}
