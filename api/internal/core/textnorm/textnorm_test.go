package textnorm

import "testing"

func TestNormalizeSearchFoldsVietnameseAndWhitespace(t *testing.T) {
	got := NormalizeSearch("  Phúc-Đức, Tài Bạch / Hóa Kỵ!  ")
	want := "phuc duc tai bach hoa ky"
	if got != want {
		t.Fatalf("NormalizeSearch() = %q, want %q", got, want)
	}
}
