package routes

import (
	"fmt"
	"strings"
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/pattern"
	"tuvi/internal/store"
)

func baselineSections(record store.ChartRecord, nc *chart.NatalChart, dto board.DTO, matches []pattern.Match, conv convention.Convention) []store.AnalysisInput {
	chartEntity := "chart:" + record.ID
	sections := []store.AnalysisInput{
		{
			EntityAddr: chartEntity,
			Scope:      "baseline.overview",
			Title:      "Baseline overview",
			Markdown:   baselineOverviewMarkdown(nc, dto),
			Refs:       []store.AnalysisRef{{Kind: "overview", ID: dto.Center.BuildHash}},
		},
		{
			EntityAddr: chartEntity,
			Scope:      "baseline.menh_tai_quan_di",
			Title:      "Mệnh-Tài-Quan-Di baseline",
			Markdown:   baselineCoreSetMarkdown(nc, dto),
			Refs:       []store.AnalysisRef{{Kind: "viewing_set", ID: "self"}},
		},
		{
			EntityAddr: "palace:" + roleScopeID(canon.PalaceRole(dto.Cells[nc.BodyAt].RoleID)),
			Scope:      "baseline.than",
			Title:      "Cung Thân baseline",
			Markdown:   palaceMarkdown("Cung Thân", dto.Cells[nc.BodyAt]),
			Refs:       []store.AnalysisRef{{Kind: "palace", ID: "body"}},
		},
		{
			EntityAddr: "palace:fortune",
			Scope:      "baseline.phuc_duc",
			Title:      "Phúc Đức baseline",
			Markdown:   palaceMarkdown("Phúc Đức", dto.Cells[nc.RoleAt[canon.RoleFortune]]),
			Refs:       []store.AnalysisRef{{Kind: "palace", ID: "fortune"}},
		},
		{
			EntityAddr: chartEntity,
			Scope:      "baseline.patterns",
			Title:      "Major pattern baseline",
			Markdown:   patternsMarkdown(matches),
			Refs:       []store.AnalysisRef{{Kind: "pattern", ID: "baseline"}},
		},
	}

	baselineRoles := []canon.PalaceRole{canon.RoleSelf, canon.RoleWealth, canon.RoleCareer, canon.RoleTravel, canon.RoleFortune, canon.PalaceRole(dto.Cells[nc.BodyAt].RoleID)}
	seenRoles := map[canon.PalaceRole]bool{}
	for _, role := range baselineRoles {
		if seenRoles[role] {
			continue
		}
		seenRoles[role] = true
		cell := dto.Cells[nc.RoleAt[role]]
		roleID := roleScopeID(role)
		sections = append(sections, store.AnalysisInput{
			EntityAddr: "palace:" + roleID,
			Scope:      "palace." + roleID + ".natal",
			Title:      cell.Role + " natal baseline",
			Markdown:   palaceMarkdown(cell.Role, cell),
			Refs:       []store.AnalysisRef{{Kind: "palace", ID: roleID}},
		})
	}

	for _, match := range matches {
		patternID := string(match.ID)
		sections = append(sections, store.AnalysisInput{
			EntityAddr: "pattern:" + patternID,
			Scope:      "pattern." + patternID + ".natal",
			Title:      match.Name,
			Markdown:   patternMarkdown(match, dto, conv),
			Refs:       []store.AnalysisRef{{Kind: "pattern", ID: patternID}},
		})
	}
	return sections
}

func baselineOverviewMarkdown(nc *chart.NatalChart, dto board.DTO) string {
	self := dto.Cells[nc.RoleAt[canon.RoleSelf]]
	fortune := dto.Cells[nc.RoleAt[canon.RoleFortune]]
	body := dto.Cells[nc.BodyAt]
	return fmt.Sprintf("- Lá số %s %s, %s, %s.\n- Mệnh tại %s; Thân cư %s tại %s.\n- Phúc Đức tại %s.\n- Đây là baseline cấu trúc, không phải luận giải cuối.", dto.Center.YearStem, dto.Center.YearBranch, dto.Center.Polarity, dto.Center.Bureau, self.Branch, body.Role, body.Branch, fortune.Branch)
}

func baselineCoreSetMarkdown(nc *chart.NatalChart, dto board.DTO) string {
	roles := []canon.PalaceRole{canon.RoleSelf, canon.RoleWealth, canon.RoleCareer, canon.RoleTravel}
	lines := []string{"Mệnh-Tài-Quan-Di baseline:"}
	for _, role := range roles {
		cell := dto.Cells[nc.RoleAt[role]]
		lines = append(lines, "- "+palaceOneLine(cell))
	}
	return strings.Join(lines, "\n")
}

func palaceMarkdown(title string, cell board.CellDTO) string {
	return fmt.Sprintf("%s: %s tại %s (%s, %s). Chính tinh: %s. Tứ Hóa trong cung: %s. Marker: %s. Tràng Sinh: %s. This section is deterministic structural memory, not final synthesis.", title, cell.Role, cell.Branch, cell.Stem, cell.Element, strings.Join(majorStarNames(cell), ", "), strings.Join(transformLabels(cell), ", "), strings.Join(markerLabels(cell), ", "), cell.LifeStage)
}

func palaceOneLine(cell board.CellDTO) string {
	return fmt.Sprintf("%s/%s: chính tinh [%s], hóa [%s], marker [%s]", cell.Role, cell.Branch, strings.Join(majorStarNames(cell), ", "), strings.Join(transformLabels(cell), ", "), strings.Join(markerLabels(cell), ", "))
}

func patternsMarkdown(matches []pattern.Match) string {
	if len(matches) == 0 {
		return "No deterministic patterns matched in the natal baseline."
	}
	lines := []string{"Deterministic pattern baseline:"}
	for i, match := range matches {
		if i >= 24 {
			lines = append(lines, fmt.Sprintf("- ... %d more patterns omitted from summary", len(matches)-i))
			break
		}
		lines = append(lines, fmt.Sprintf("- %s (%s)", match.Name, match.ID))
	}
	return strings.Join(lines, "\n")
}

func PatternMarkdown(match pattern.Match, dto board.DTO, conv convention.Convention) string {
	branches := []string{}
	for _, branch := range match.Branches {
		cell := dto.Cells[branch]
		branches = append(branches, cell.Role+"/"+cell.Branch)
	}
	stars := []string{}
	for _, star := range match.Stars {
		stars = append(stars, lexicon.Vietnamese.Star(conv.Registry, star))
	}
	return fmt.Sprintf("Pattern %s (%s). Relation: %s. Focus branches/palaces: %s. Stars: %s. Use only with Mệnh/Tam phương/Phúc Đức context; this deterministic section is not final interpretation.", match.Name, match.ID, pattern.RelationKey(match.Relation), strings.Join(branches, ", "), strings.Join(stars, ", "))
}

func patternMarkdown(match pattern.Match, dto board.DTO, conv convention.Convention) string {
	return PatternMarkdown(match, dto, conv)
}

func majorStarNames(cell board.CellDTO) []string {
	out := []string{}
	for _, star := range cell.Stars {
		if star.Class == "major" {
			out = append(out, star.Name+brightnessSuffix(star.Brightness))
		}
	}
	if len(out) == 0 {
		return []string{"Vô chính diệu"}
	}
	return out
}

func transformLabels(cell board.CellDTO) []string {
	out := []string{}
	for _, star := range cell.Stars {
		for _, transform := range star.Transforms {
			out = append(out, star.Name+" "+transform)
		}
	}
	if len(out) == 0 {
		return []string{"none"}
	}
	return out
}

func markerLabels(cell board.CellDTO) []string {
	out := []string{}
	for _, marker := range cell.Markers {
		label := strings.TrimSpace(marker.Prefix + " " + marker.Kind)
		if label != "" {
			out = append(out, label)
		}
	}
	if len(out) == 0 {
		return []string{"none"}
	}
	return out
}

func brightnessSuffix(value string) string {
	if value == "" {
		return ""
	}
	return "(" + value + ")"
}
