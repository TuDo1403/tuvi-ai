package pattern

import (
	"strconv"
	"strings"
	"tuvi/internal/core/canon"
)

func definitionRelations(def Definition) []RelationMode {
	if len(def.Relations) > 0 {
		return def.Relations
	}
	return []RelationMode{def.Relation}
}

func definitionRequirements(def Definition) []Requirement {
	if len(def.Requirements) > 0 {
		return def.Requirements
	}
	out := make([]Requirement, 0, len(def.Required))
	for _, star := range def.Required {
		out = append(out, StarRequirement(star))
	}
	return out
}

func focusExcludedRequirements(def Definition) []Requirement {
	if len(def.FocusExcluded) > 0 {
		return def.FocusExcluded
	}
	out := make([]Requirement, 0, len(def.Excluded))
	for _, star := range def.Excluded {
		out = append(out, FocusStarRequirement(star))
	}
	return out
}

func matchKey(match Match) string {
	var b strings.Builder
	b.WriteString(string(match.ID))
	b.WriteByte(':')
	appendBranchKey(&b, match.Branches)
	b.WriteByte(':')
	appendIntKey(&b, match.Placements)
	return b.String()
}

func focusMatchKey(focus canon.Branch, match Match) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(int(focus)))
	b.WriteByte(':')
	b.WriteString(matchKey(match))
	return b.String()
}

// occurrenceKey identifies a pattern occurrence by its definition and the exact
// placements it binds, independent of the relation used to detect it. Placements
// are already sorted by matchCollector.placements(), so the key is stable.
func occurrenceKey(match Match) string {
	var b strings.Builder
	b.WriteString(string(match.ID))
	b.WriteByte(':')
	appendIntKey(&b, match.Placements)
	return b.String()
}

// relationRank orders relations from most to least specific by the size of the
// palace pool they span (conjunction = 1 palace, opposition = 2, triad = 3,
// viewing set = 4). When one occurrence satisfies several relations, the tightest
// best describes it. Note this differs from the RelationMode iota order.
func relationRank(r RelationMode) int {
	switch r {
	case RelationConjunction:
		return 1
	case RelationOpposition:
		return 2
	case RelationTriad:
		return 3
	case RelationViewingSet:
		return 4
	default:
		return 5
	}
}

func containsBranch(branches []canon.Branch, branch canon.Branch) bool {
	for _, b := range branches {
		if b == branch {
			return true
		}
	}
	return false
}

func sortBranches(branches []canon.Branch) {
	for i := 1; i < len(branches); i++ {
		value := branches[i]
		j := i - 1
		for j >= 0 && branches[j] > value {
			branches[j+1] = branches[j]
			j--
		}
		branches[j+1] = value
	}
}

func appendBranchKey(b *strings.Builder, branches []canon.Branch) {
	b.WriteByte('[')
	for i, branch := range branches {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strconv.Itoa(int(branch)))
	}
	b.WriteByte(']')
}

func appendIntKey(b *strings.Builder, values []int) {
	b.WriteByte('[')
	for i, value := range values {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strconv.Itoa(value))
	}
	b.WriteByte(']')
}

func cloneDefinition(def Definition) Definition {
	def.Required = append([]canon.StarID(nil), def.Required...)
	def.Excluded = append([]canon.StarID(nil), def.Excluded...)
	def.Relations = append([]RelationMode(nil), def.Relations...)
	def.Requirements = cloneRequirements(def.Requirements)
	def.Focus = cloneRequirements(def.Focus)
	def.FocusExcluded = cloneRequirements(def.FocusExcluded)
	def.SpecialTags = append([]string(nil), def.SpecialTags...)
	def.KnowledgeQueries = append([]string(nil), def.KnowledgeQueries...)
	def.KnowledgeProfile = cloneKnowledgeProfile(def.KnowledgeProfile)
	return def
}

func cloneKnowledgeProfile(profile KnowledgeProfile) KnowledgeProfile {
	return KnowledgeProfile{
		PositiveTerms:       append([]string(nil), profile.PositiveTerms...),
		BreakerTerms:        append([]string(nil), profile.BreakerTerms...),
		ReverseTerms:        append([]string(nil), profile.ReverseTerms...),
		RequiredAnswers:     append([]string(nil), profile.RequiredAnswers...),
		ReconciliationStyle: profile.ReconciliationStyle,
	}
}

func cloneRequirements(reqs []Requirement) []Requirement {
	out := make([]Requirement, len(reqs))
	for i, req := range reqs {
		out[i] = req
		out[i].Stars = append([]canon.StarID(nil), req.Stars...)
		out[i].Branches = append([]canon.Branch(nil), req.Branches...)
	}
	return out
}
