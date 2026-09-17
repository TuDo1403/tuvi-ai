package mcpserver

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/mcpserver/tools"
)

func roleID(role canon.PalaceRole) string {
	return tools.RoleID(role)
}

func branchID(branch canon.Branch) string {
	return tools.BranchID(branch)
}
