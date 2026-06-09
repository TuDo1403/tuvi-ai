package pattern

import "tuvi/internal/core/canon"

func StarRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementStar, Target: TargetPool, Star: star}
}

func FocusStarRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementStar, Target: TargetFocus, Star: star}
}

func AnyStarRequirement(stars ...canon.StarID) Requirement {
	return Requirement{Kind: RequirementAnyStar, Target: TargetPool, Stars: append([]canon.StarID(nil), stars...)}
}

func FocusAnyStarRequirement(stars ...canon.StarID) Requirement {
	return Requirement{Kind: RequirementAnyStar, Target: TargetFocus, Stars: append([]canon.StarID(nil), stars...)}
}

func TransformRequirement(transform canon.Transform) Requirement {
	return Requirement{Kind: RequirementTransform, Target: TargetPool, Transform: transform}
}

func StarTransformRequirement(star canon.StarID, transform canon.Transform) Requirement {
	return Requirement{Kind: RequirementStarTransform, Target: TargetPool, Star: star, Transform: transform}
}

func MarkerRequirement(marker canon.MarkerKind) Requirement {
	return Requirement{Kind: RequirementMarker, Target: TargetPool, Marker: marker}
}

func EmptyMajorPalaceRequirement() Requirement {
	return Requirement{Kind: RequirementEmptyMajorPalace, Target: TargetFocus}
}

func NonEmptyMajorPalaceRequirement() Requirement {
	return Requirement{Kind: RequirementNonEmptyMajorPalace, Target: TargetFocus}
}

func LifeStageRequirement(stage canon.LifeStage) Requirement {
	return Requirement{Kind: RequirementLifeStage, Target: TargetPool, LifeStage: stage}
}

func ExaltedSelfElementRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementExaltedSelfElement, Target: TargetFocus, Star: star}
}

func FocusBranchRequirement(branches ...canon.Branch) Requirement {
	return Requirement{Kind: RequirementFocusBranch, Target: TargetFocus, Branches: append([]canon.Branch(nil), branches...)}
}

func FocusRoleRequirement(role canon.PalaceRole) Requirement {
	return Requirement{Kind: RequirementFocusRole, Target: TargetFocus, Role: role}
}

func RoleStarRequirement(role canon.PalaceRole, star canon.StarID) Requirement {
	return Requirement{Kind: RequirementRoleStar, Target: TargetPool, Role: role, Star: star}
}

func BodySeatStarRequirement(star canon.StarID) Requirement {
	return Requirement{Kind: RequirementBodySeatStar, Target: TargetPool, Star: star}
}
