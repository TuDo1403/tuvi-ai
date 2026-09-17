package registry

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestFullCatalog(t *testing.T) {
	r := ClassicVN()
	require.Equal(t, 93, r.Len(), "14 chính tinh + 55 phụ tinh + 24 gap stars")
}

func TestPhuTinhPresentWithFacts(t *testing.T) {
	r := ClassicVN()
	cases := []struct {
		id      canon.StarID
		kind    canon.StarKind
		element canon.Element
		hanViet string
	}{
		{canon.StarVanXuong, canon.StarBenefic, canon.ElementMetal, "Văn xương"},
		{canon.StarKinhDuong, canon.StarMalefic, canon.ElementMetal, "Kình dương"},
		{canon.StarLinhTinh, canon.StarMalefic, canon.ElementFire, "Linh tinh"},
		{canon.StarLocTon, canon.StarBenefic, canon.ElementEarth, "Lộc tồn"},
		{canon.StarThaiTue, canon.StarAssist, canon.ElementEarth, "Thái tuế"},
	}
	for _, c := range cases {
		d, ok := r.Star(c.id)
		require.Truef(t, ok, "missing %s", c.hanViet)
		require.Equalf(t, c.kind, d.Kind, "kind of %s", c.hanViet)
		require.Equalf(t, c.element, d.Element, "element of %s", c.hanViet)
		require.Equalf(t, c.hanViet, d.HanViet, "hanviet of %s", c.hanViet)
	}
}

func TestLucSatAreMalefic(t *testing.T) {
	r := ClassicVN()
	for _, name := range []string{"Kình dương", "Đà la", "Địa không", "Địa kiếp", "Hỏa tinh", "Linh tinh"} {
		id, ok := r.ByHanViet(name)
		require.Truef(t, ok, "missing %s", name)
		d, _ := r.Star(id)
		require.Equalf(t, canon.StarMalefic, d.Kind, "%s should be malefic", name)
	}
}

func TestExcludedConceptsAbsent(t *testing.T) {
	r := ClassicVN()
	// these are modeled elsewhere (Transform / LifeStage / Marker) — never stars
	for _, name := range []string{"Hóa lộc", "Hóa kỵ", "Trường sinh", "Đế vượng", "Tuần", "Triệt", "Vô chính diệu"} {
		_, ok := r.ByHanViet(name)
		require.Falsef(t, ok, "%s must not be a star", name)
	}
}
