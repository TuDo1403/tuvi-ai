package tools

import (
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/project"
	"tuvi/internal/core/vocab"
)

func RoleID(role canon.PalaceRole) string {
	return vocab.Roles.ID(role)
}

func BranchID(branch canon.Branch) string {
	return vocab.Branches.ID(branch)
}

func roleID(role canon.PalaceRole) string {
	return RoleID(role)
}

func branchID(branch canon.Branch) string {
	return BranchID(branch)
}

func stemID(stem canon.Stem) string {
	return vocab.Stems.ID(stem)
}

func palaceRefFromCell(cell board.CellDTO, branch canon.Branch) PalaceRefDTO {
	return PalaceRefDTO{
		RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
		Role:     cell.Role,
		BranchID: branchID(branch),
		Branch:   cell.Branch,
	}
}

func palaceRefForRole(nc *chart.NatalChart, dto board.DTO, role canon.PalaceRole) PalaceRefDTO {
	branch := nc.RoleAt[role]
	return palaceRefFromCell(dto.Cells[branch], branch)
}

func viewingMemberFromCell(relation string, cell board.CellDTO, branch canon.Branch) ViewingMemberDTO {
	return ViewingMemberDTO{
		Relation: relation,
		RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
		Role:     cell.Role,
		BranchID: branchID(branch),
		Branch:   cell.Branch,
		Cell:     cell,
	}
}

func viewingSetMembers(dto board.DTO, set [4]canon.Branch) []ViewingMemberDTO {
	relations := []string{"focus", "triad_forward", "triad_backward", "opposition"}
	members := make([]ViewingMemberDTO, 0, len(set))
	for i, branch := range set {
		members = append(members, viewingMemberFromCell(relations[i], dto.Cells[branch], branch))
	}
	return members
}

func cyclePalaceDTO(kind string, dto board.DTO, cycle project.CycleOverlay) CyclePalaceDTO {
	cell := dto.Cells[cycle.Palace]
	start := int(cell.MajorAge)
	out := CyclePalaceDTO{
		Kind:     kind,
		RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
		Role:     cell.Role,
		BranchID: branchID(cycle.Palace),
		Branch:   cell.Branch,
		StemID:   stemID(cycle.Stem),
		Stem:     lexicon.Vietnamese.Stem(cycle.Stem),
		Cell:     cell,
	}
	if kind == "dai_van" && start > 0 {
		out.AgeRange = AgeRangeDTO{From: start, To: start + 9}
	}
	return out
}

func sourceLayerID(layer canon.SourceLayer) string {
	id := vocab.SourceLayers.ID(layer)
	if id == "" {
		return "unknown"
	}
	return id
}

func transformID(transform canon.Transform) string {
	id := vocab.Transforms.ID(transform)
	if id == "" {
		return "unknown"
	}
	return id
}

func transformOrder(id string) int {
	switch id {
	case "loc":
		return 0
	case "quyen":
		return 1
	case "khoa":
		return 2
	case "ky":
		return 3
	default:
		return 99
	}
}

func transformEffectClass(transform canon.Transform) string {
	switch transform {
	case canon.TransformLoc:
		return "opportunity"
	case canon.TransformQuyen:
		return "authority"
	case canon.TransformKhoa:
		return "reputation"
	case canon.TransformKy:
		return "blockage"
	default:
		return "mixed"
	}
}

func relationToTopic(target canon.Branch, topic canon.Branch) string {
	if target == topic {
		return "focus"
	}
	triad := chart.Triad(topic)
	if target == triad[1] || target == triad[2] {
		return "triad"
	}
	if target == chart.Opposition(topic) {
		return "opposition"
	}
	left, right := chart.Flanking(topic)
	if target == left || target == right {
		return "flanking"
	}
	if target == chart.Harmony(topic) {
		return "harmony"
	}
	return "unrelated"
}

func starDTOForID(dto board.DTO, starID canon.StarID) (board.StarDTO, canon.Branch, bool) {
	for i, cell := range dto.Cells {
		for _, star := range cell.Stars {
			if canon.StarID(star.StarID) == starID {
				return star, canon.Branch(i), true
			}
		}
	}
	return board.StarDTO{}, 0, false
}
