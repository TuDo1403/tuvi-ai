package mcpserver

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"tuvi/internal/tracelog"
)

func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (CallResult, error) {
	return s.tools.CallTool(ctx, name, args)
}

// Handle processes one JSON-RPC request.
func (s *Server) Handle(ctx context.Context, req Request) Response {
	res := Response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		protocolVersion := "2024-11-05"
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 && json.Unmarshal(req.Params, &params) == nil && strings.TrimSpace(params.ProtocolVersion) != "" {
			protocolVersion = strings.TrimSpace(params.ProtocolVersion)
		}
		res.Result = map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "tuvi-ai", "version": "m1"},
		}
	case "tools/list":
		res.Result = map[string]any{"tools": s.Tools()}
	case "tools/call":
		var params toolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			logMCPTrace("tool_call_invalid", req.ID, "", map[string]any{"error": err.Error()})
			res.Error = &RPCError{Code: -32602, Message: "invalid tools/call params"}
			return res
		}
		started := time.Now()
		logMCPTrace("tool_call", req.ID, params.Name, map[string]any{"args": params.Arguments})
		result, err := s.CallTool(ctx, params.Name, params.Arguments)
		if err != nil {
			logMCPTrace("tool_result", req.ID, params.Name, map[string]any{"duration_ms": durationMillis(started), "error": err.Error()})
			res.Error = &RPCError{Code: -32603, Message: err.Error()}
			return res
		}
		logMCPTrace("tool_result", req.ID, params.Name, mcpResultLogFields(result, started))
		res.Result = result
	default:
		res.Error = &RPCError{Code: -32601, Message: "method not found"}
	}
	return res
}

func logMCPTrace(event string, id json.RawMessage, tool string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	if len(id) > 0 {
		fields["rpc_id"] = strings.TrimSpace(string(id))
	}
	if tool != "" {
		fields["tool"] = tool
	}
	tracelog.JSON("mcp", event, fields)
}

func mcpResultLogFields(result CallResult, started time.Time) map[string]any {
	fields := map[string]any{
		"duration_ms":   durationMillis(started),
		"is_error":      result.IsError,
		"content_count": len(result.Content),
	}
	if len(result.Content) == 0 {
		return fields
	}
	first := result.Content[0]
	fields["content_type"] = first.Type
	fields["content_bytes"] = len([]byte(first.Text))
	fields["content_preview"] = first.Text
	return fields
}

func durationMillis(started time.Time) int64 {
	return time.Since(started).Milliseconds()
}
