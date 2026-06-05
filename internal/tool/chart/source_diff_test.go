package chart

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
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

func TestSourcePatternCasesMatchFindCombinations(t *testing.T) {
	cases := loadSourcePatternCases(t)
	for _, tc := range cases {
		if len(tc.ExpectedSourceNames) == 0 {
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			mainStars := oldStarsFromTokens(t, tc.Main, tc.Status)
			supportingStars := oldStarsFromTokens(t, tc.Supporting, tc.Status)
			opposingStars := oldStarsFromTokens(t, append(tc.Main, tc.Opposing...), tc.Status)

			got := FindCombinations([]any{oldElement(tc.SelfElement)}, mainStars, opposingStars, supportingStars)
			gotNames := sourceCombinationNames(got)

			for _, name := range tc.ExpectedSourceNames {
				require.Contains(t, gotNames, name)
			}
		})
	}
}

func loadSourcePatternCases(t *testing.T) []sourcePatternCase {
	t.Helper()
	path := filepath.Join("..", "..", "..", "api", "test", "fixtures", "pattern", "source_cases.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)

	var cases []sourcePatternCase
	require.NoError(t, json.Unmarshal(raw, &cases))
	return cases
}

func oldStarsFromTokens(t *testing.T, tokens []string, status map[string]string) []Star {
	t.Helper()
	out := make([]Star, 0, len(tokens))
	for _, token := range tokens {
		star := oldStarFromToken(t, token)
		if rawStatus, ok := status[token]; ok {
			st := StarStatus(rawStatus)
			star.Status = &st
		}
		out = append(out, star)
	}
	return out
}

func oldStarFromToken(t *testing.T, token string) Star {
	t.Helper()
	switch token {
	case "ThatSat":
		return ThatSat
	case "PhaQuan":
		return PhaQuan
	case "ThamLang":
		return ThamLang
	case "LocTon":
		return LocTon
	case "HoaLoc":
		return HoaLoc
	case "TuVi":
		return TuVi
	case "Triet":
		return Triet
	case "Vcd":
		return Vcd
	case "DiaKhong":
		return DiaKhong
	case "ThienMa":
		return ThienMa
	case "LamQuan":
		return LamQuan
	case "ThienTuong":
		return ThienTuong
	case "DiaKiep":
		return DiaKiep
	default:
		require.Failf(t, "unknown old star token", "%s", token)
		return Star{}
	}
}

func oldElement(token string) Element {
	switch token {
	case "Water":
		return Water
	case "Wood":
		return Wood
	case "Metal":
		return Metal
	case "Earth":
		return Earth
	case "Fire":
		return Fire
	default:
		return Unknown
	}
}

func sourceCombinationNames(combinations []StarCombination) []string {
	out := make([]string, 0, len(combinations))
	for _, combination := range combinations {
		out = append(out, combination.Name)
	}
	return out
}
