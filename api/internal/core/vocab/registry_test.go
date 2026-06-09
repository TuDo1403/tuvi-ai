package vocab

import (
	"testing"
	"tuvi/internal/core/canon"
)

func TestCanonicalRegistriesRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		check func(*testing.T)
	}{
		{"roles", func(t *testing.T) {
			for role := canon.RoleSelf; role < canon.RoleCount; role++ {
				got, ok := Roles.Parse(Roles.ID(role))
				if !ok || got != role {
					t.Fatalf("role %v did not round-trip", role)
				}
			}
		}},
		{"branches", func(t *testing.T) {
			for branch := canon.BranchTy; branch < canon.BranchCount; branch++ {
				got, ok := Branches.Parse(Branches.ID(branch))
				if !ok || got != branch {
					t.Fatalf("branch %v did not round-trip", branch)
				}
			}
		}},
		{"stems", func(t *testing.T) {
			for stem := canon.StemGiap; stem < canon.StemCount; stem++ {
				got, ok := Stems.Parse(Stems.ID(stem))
				if !ok || got != stem {
					t.Fatalf("stem %v did not round-trip", stem)
				}
			}
		}},
		{"source_layers", func(t *testing.T) {
			for _, layer := range []canon.SourceLayer{canon.LayerNatal, canon.LayerMajorCycle, canon.LayerAnnual, canon.LayerMonthly, canon.LayerDaily, canon.LayerHourly, canon.LayerMinorCycle} {
				got, ok := SourceLayers.Parse(SourceLayers.ID(layer))
				if !ok || got != layer {
					t.Fatalf("source layer %v did not round-trip", layer)
				}
			}
		}},
		{"transforms", func(t *testing.T) {
			for transform := canon.TransformLoc; transform < canon.TransformCount; transform++ {
				got, ok := Transforms.Parse(Transforms.ID(transform))
				if !ok || got != transform {
					t.Fatalf("transform %v did not round-trip", transform)
				}
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestRegistriesParseVietnameseAliases(t *testing.T) {
	if got, ok := Roles.Parse("Phúc Đức"); !ok || got != canon.RoleFortune {
		t.Fatalf("Roles.Parse(Phuc Duc) = %v, %v", got, ok)
	}
	if got, ok := Branches.Parse("Tỵ"); !ok || got != canon.BranchTi {
		t.Fatalf("Branches.Parse(Ty snake branch) = %v, %v", got, ok)
	}
	if got, ok := Transforms.Parse("Hóa Kỵ"); !ok || got != canon.TransformKy {
		t.Fatalf("Transforms.Parse(Hoa Ky) = %v, %v", got, ok)
	}
}

func TestRoleForTopic(t *testing.T) {
	if got, ok := RoleForTopic("self"); !ok || got != canon.RoleSelf {
		t.Fatalf("RoleForTopic(self) = %v, %v", got, ok)
	}
	if got, ok := RoleForTopic("education"); !ok || got != canon.RoleCareer {
		t.Fatalf("RoleForTopic(education) = %v, %v", got, ok)
	}
	if _, ok := RoleForTopic("custom"); ok {
		t.Fatalf("RoleForTopic(custom) should not map to a canonical role")
	}
}
