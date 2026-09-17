package mcpserver

import (
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/mcpserver/tools"
)

func patternTouchesBranch(match pattern.Match, focus canon.Branch) bool {
	return tools.PatternTouchesBranch(match, focus)
}

func (s *Server) patternMatchDTO(dto board.DTO, view project.ChartView, match pattern.Match, topic string, layer string) PatternMatchDTO {
	return s.tools.PatternMatchDTO(dto, view, match, topic, layer)
}
