package pattern

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/project"
	"tuvi/internal/core/resolve"
)

type sourcePatternCase struct {
	ID                  string            `json:"id"`
	Relation            string            `json:"relation"`
	SelfElement         string            `json:"self_element"`
	Main                []string          `json:"main"`
	Supporting          []string          `json:"supporting"`
	Opposing            []string          `json:"opposing"`
	Status              map[string]string `json:"status"`
	ExpectedSourceNames []string          `json:"expected_source_names"`
	ExpectedPatternIDs  []string          `json:"expected_pattern_ids"`
	AcceptedDiff        string            `json:"accepted_diff"`
}

func TestSourcePatternCasesMatchTypedDetector(t *testing.T) {
	cases := loadTypedSourcePatternCases(t)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			view := typedViewFromSourceCase(t, tc)
			matches := Detect(view)
			got := matchIDs(matches)

			for _, id := range tc.ExpectedPatternIDs {
				require.Contains(t, got, ID(id))
			}
		})
	}
}

func loadTypedSourcePatternCases(t *testing.T) []sourcePatternCase {
	t.Helper()
	path := filepath.Join("..", "..", "..", "test", "fixtures", "pattern", "source_cases.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)

	var cases []sourcePatternCase
	require.NoError(t, json.Unmarshal(raw, &cases))
	return cases
}

func typedViewFromSourceCase(t *testing.T, tc sourcePatternCase) project.ChartView {
	t.Helper()

	nc := &chart.NatalChart{}
	nc.RoleAt[canon.RoleSelf] = canon.BranchTy
	for i := 0; i < canon.BranchCount; i++ {
		nc.Seats[i] = chart.Seat{Branch: canon.Branch(i)}
	}
	nc.Seats[canon.BranchTy].Element = typedElement(tc.SelfElement)
	nc.Subject.YearStem, nc.Subject.YearBranch = typedBirthYearForElement(typedElement(tc.SelfElement))

	var placements []resolve.ResolvedPlacement
	var markers []chart.MarkerSpan

	addTokens := func(tokens []string, branch canon.Branch) {
		for _, token := range tokens {
			switch token {
			case "HoaLoc":
				placements = append(placements, typedPlacement(canon.StarLocTon, branch, canon.StarAssist, canon.BrightnessNone, canon.TransformBits(0).Set(canon.LayerNatal, canon.TransformLoc)))
			case "HoaQuyen":
				placements = append(placements, typedPlacement(canon.StarKinhDuong, branch, canon.StarMalefic, canon.BrightnessNone, canon.TransformBits(0).Set(canon.LayerNatal, canon.TransformQuyen)))
			case "HoaKhoa":
				placements = append(placements, typedPlacement(canon.StarVanXuong, branch, canon.StarAssist, canon.BrightnessNone, canon.TransformBits(0).Set(canon.LayerNatal, canon.TransformKhoa)))
			case "HoaKy":
				placements = append(placements, typedPlacement(canon.StarVanXuong, branch, canon.StarAssist, canon.BrightnessNone, canon.TransformBits(0).Set(canon.LayerNatal, canon.TransformKy)))
			case "Tuan":
				markers = append(markers, chart.MarkerSpan{Kind: canon.MarkerTuan, Seats: [2]canon.Branch{branch, branch.Add(1)}, Source: chart.SourceRef{Layer: canon.LayerNatal}})
			case "Triet":
				markers = append(markers, chart.MarkerSpan{Kind: canon.MarkerTriet, Seats: [2]canon.Branch{branch, branch.Add(1)}, Source: chart.SourceRef{Layer: canon.LayerNatal}})
			case "Vcd":
				// VCD is represented by absence of major stars at the focus branch.
			case "LamQuan":
				nc.Seats[branch].LifeStage = canon.LifeOffice
			case "TruongSinh":
				nc.Seats[branch].LifeStage = canon.LifeBirth
			default:
				star, class := typedStarFromToken(t, token)
				brightness := typedBrightness(tc.Status[token])
				placements = append(placements, typedPlacement(star, branch, class, brightness, 0))
			}
		}
	}

	addTokens(tc.Main, canon.BranchTy)
	addTokens(tc.Supporting, canon.BranchThin)
	addTokens(tc.Opposing, canon.BranchNgo)

	return project.ChartView{
		Natal:     nc,
		Effective: placements,
		Markers:   markers,
	}
}

func typedPlacement(star canon.StarID, branch canon.Branch, class canon.StarKind, brightness canon.Brightness, transforms canon.TransformBits) resolve.ResolvedPlacement {
	return resolve.ResolvedPlacement{
		Placement: chart.Placement{
			ID:     star,
			At:     branch,
			Source: chart.SourceRef{Layer: canon.LayerNatal},
		},
		Class:      class,
		Brightness: brightness,
		Transforms: transforms,
	}
}

func typedStarFromToken(t *testing.T, token string) (canon.StarID, canon.StarKind) {
	t.Helper()
	switch token {
	case "ThatSat":
		return canon.StarThatSat, canon.StarMajor
	case "PhaQuan":
		return canon.StarPhaQuan, canon.StarMajor
	case "ThamLang":
		return canon.StarThamLang, canon.StarMajor
	case "LocTon":
		return canon.StarLocTon, canon.StarAssist
	case "TuVi":
		return canon.StarTuVi, canon.StarMajor
	case "DiaKhong":
		return canon.StarDiaKhong, canon.StarMalefic
	case "DiaKiep":
		return canon.StarDiaKiep, canon.StarMalefic
	case "ThienMa":
		return canon.StarThienMa, canon.StarAssist
	case "ThienTuong":
		return canon.StarThienTuong, canon.StarMajor
	default:
		require.Failf(t, "unknown typed star token", "%s", token)
		return canon.StarNone, canon.StarKindUnknown
	}
}

func typedElement(token string) canon.Element {
	switch token {
	case "Water":
		return canon.ElementWater
	case "Wood":
		return canon.ElementWood
	case "Metal":
		return canon.ElementMetal
	case "Earth":
		return canon.ElementEarth
	case "Fire":
		return canon.ElementFire
	default:
		return canon.ElementUnknown
	}
}

func typedBirthYearForElement(element canon.Element) (canon.Stem, canon.Branch) {
	switch element {
	case canon.ElementWater:
		return canon.StemBinh, canon.BranchTy
	case canon.ElementWood:
		return canon.StemMau, canon.BranchThin
	case canon.ElementMetal:
		return canon.StemGiap, canon.BranchTy
	case canon.ElementEarth:
		return canon.StemBinh, canon.BranchTuat
	case canon.ElementFire:
		return canon.StemBinh, canon.BranchDan
	default:
		return canon.StemGiap, canon.BranchTy
	}
}

func typedBrightness(token string) canon.Brightness {
	switch token {
	case "M":
		return canon.BrightnessMieu
	case "V":
		return canon.BrightnessVuong
	case "Đ":
		return canon.BrightnessDac
	case "B":
		return canon.BrightnessBinh
	case "H":
		return canon.BrightnessHam
	default:
		return canon.BrightnessNone
	}
}

func matchIDs(matches []Match) []ID {
	out := make([]ID, 0, len(matches))
	for _, match := range matches {
		out = append(out, match.ID)
	}
	return out
}
