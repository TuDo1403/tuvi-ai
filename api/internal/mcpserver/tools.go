package mcpserver

import "tuvi/internal/mcpserver/tools"

type Tool = tools.Tool

func (s *Server) Tools() []Tool {
	return s.tools.Tools()
}
