package tools

import (
	"fmt"
	"strings"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/vocab"
)

func parseRole(value string) (canon.PalaceRole, error) {
	if strings.TrimSpace(value) == "" {
		return canon.RoleSelf, nil
	}
	role, ok := vocab.Roles.Parse(value)
	if !ok {
		return 0, fmt.Errorf("unknown role %q", value)
	}
	return role, nil
}

func parseRoleStrict(value string) (canon.PalaceRole, error) {
	if strings.TrimSpace(value) == "" {
		return 0, fmt.Errorf("role is required")
	}
	return parseRole(value)
}

func selectedBranch(nc *chart.NatalChart, args chartArgs) (canon.Branch, bool, error) {
	if strings.TrimSpace(args.Branch) != "" {
		branch, err := parseBranch(args.Branch)
		return branch, true, err
	}
	if strings.TrimSpace(args.Role) != "" {
		role, err := parseRoleStrict(args.Role)
		if err != nil {
			return 0, true, err
		}
		return nc.RoleAt[role], true, nil
	}
	return 0, false, nil
}

func roleForTopic(topic string) (canon.PalaceRole, bool) {
	return vocab.RoleForTopic(topic)
}

func branchFromArgs(nc *chart.NatalChart, args chartArgs) (canon.Branch, error) {
	branch, ok, err := selectedBranch(nc, args)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fmt.Errorf("role or branch is required")
	}
	return branch, nil
}

func parseBranch(value string) (canon.Branch, error) {
	branch, ok := vocab.Branches.Parse(value)
	if !ok {
		return 0, fmt.Errorf("unknown branch %q", value)
	}
	return branch, nil
}
