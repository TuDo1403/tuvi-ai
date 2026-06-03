// Package mcpserver exposes the chart engine as MCP-style JSON-RPC tools.
package mcpserver

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
)

// Server owns the convention used by all MCP tools.
type Server struct {
	conv convention.Convention
}

// Tool is the tools/list description shape used by MCP clients.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Content is one MCP content part.
type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// CallResult is a tools/call result.
type CallResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

// ChartPayload is returned by chart.get.
type ChartPayload struct {
	ID    string    `json:"id"`
	Board board.DTO `json:"board"`
}

// PalacePayload is returned by palace.get.
type PalacePayload struct {
	ID     string        `json:"id"`
	Role   string        `json:"role"`
	Branch string        `json:"branch"`
	Cell   board.CellDTO `json:"cell"`
}

// ViewingSetPayload is returned by viewing_set.get.
type ViewingSetPayload struct {
	ID       string          `json:"id"`
	Role     string          `json:"role"`
	Branch   string          `json:"branch"`
	Branches []string        `json:"branches"`
	Cells    []board.CellDTO `json:"cells"`
}

// RelationsPayload is returned by relations.get.
type RelationsPayload struct {
	ID         string   `json:"id"`
	Branch     string   `json:"branch"`
	Opposition string   `json:"opposition"`
	Triad      []string `json:"triad"`
	Harmony    string   `json:"harmony"`
	Flanking   []string `json:"flanking"`
}

// Request is a JSON-RPC request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response is a JSON-RPC response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError is a JSON-RPC error object.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type chartArgs struct {
	Calendar         string `json:"calendar"`
	Day              int    `json:"day"`
	Month            int    `json:"month"`
	Year             int    `json:"year"`
	Hour             int    `json:"hour"`
	Minute           int    `json:"minute"`
	Male             bool   `json:"male"`
	LeapMonth        bool   `json:"leap_month"`
	BirthDateIsSolar *bool  `json:"birth_date_solar,omitempty"`
	Role             string `json:"role"`
	Branch           string `json:"branch"`
	StarID           uint16 `json:"star_id"`
}

// New creates an MCP server.
func New(conv convention.Convention) *Server { return &Server{conv: conv} }

// Tools returns the chart tools exposed to MCP clients.
func (s *Server) Tools() []Tool {
	birthSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"calendar": map[string]any{"type": "string", "enum": []string{"solar", "lunar"}},
			"day":      map[string]any{"type": "integer"},
			"month":    map[string]any{"type": "integer"},
			"year":     map[string]any{"type": "integer"},
			"hour":     map[string]any{"type": "integer"},
			"minute":   map[string]any{"type": "integer"},
			"male":     map[string]any{"type": "boolean"},
		},
		"required": []string{"calendar", "day", "month", "year", "hour", "male"},
	}
	roleSchema := cloneSchema(birthSchema)
	roleSchema["properties"].(map[string]any)["role"] = map[string]any{"type": "string"}

	return []Tool{
		{Name: "chart.get", Description: "Build a natal Tử Vi board from birth data.", InputSchema: birthSchema},
		{Name: "palace.get", Description: "Build a chart and return one palace by role.", InputSchema: roleSchema},
		{Name: "viewing_set.get", Description: "Return tam phương tứ chính cells for a role.", InputSchema: roleSchema},
		{Name: "relations.get", Description: "Return opposition, triad, harmony, and flanking branches.", InputSchema: roleSchema},
	}
}

// CallTool executes one named tool.
func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (CallResult, error) {
	select {
	case <-ctx.Done():
		return CallResult{}, ctx.Err()
	default:
	}

	switch name {
	case "chart.get":
		_, dto, err := s.buildBoard(args)
		if err != nil {
			return errorResult(err), nil
		}
		return jsonResult(ChartPayload{ID: dto.Center.BuildHash, Board: dto})
	case "palace.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		role, err := parseRole(parsed.Role)
		if err != nil {
			return errorResult(err), nil
		}
		branch := nc.RoleAt[role]
		cell := dto.Cells[branch]
		return jsonResult(PalacePayload{ID: dto.Center.BuildHash, Role: cell.Role, Branch: cell.Branch, Cell: cell})
	case "viewing_set.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		role, err := parseRole(parsed.Role)
		if err != nil {
			return errorResult(err), nil
		}
		branch := nc.RoleAt[role]
		set := chart.ViewingSet(branch)
		cells := make([]board.CellDTO, 0, len(set))
		branches := make([]string, 0, len(set))
		lex := lexicon.Vietnamese
		for _, b := range set {
			branches = append(branches, lex.Branch(b))
			cells = append(cells, dto.Cells[b])
		}
		return jsonResult(ViewingSetPayload{ID: dto.Center.BuildHash, Role: lex.Role(role), Branch: lex.Branch(branch), Branches: branches, Cells: cells})
	case "relations.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		branch, err := branchFromArgs(nc, parsed)
		if err != nil {
			return errorResult(err), nil
		}
		triad := chart.Triad(branch)
		left, right := chart.Flanking(branch)
		lex := lexicon.Vietnamese
		return jsonResult(RelationsPayload{
			ID:         dto.Center.BuildHash,
			Branch:     lex.Branch(branch),
			Opposition: lex.Branch(chart.Opposition(branch)),
			Triad:      []string{lex.Branch(triad[0]), lex.Branch(triad[1]), lex.Branch(triad[2])},
			Harmony:    lex.Branch(chart.Harmony(branch)),
			Flanking:   []string{lex.Branch(left), lex.Branch(right)},
		})
	default:
		return CallResult{}, fmt.Errorf("unknown tool %q", name)
	}
}

// Handle processes one JSON-RPC request.
func (s *Server) Handle(ctx context.Context, req Request) Response {
	res := Response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		res.Result = map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "tuvi-ai", "version": "m1"},
		}
	case "tools/list":
		res.Result = map[string]any{"tools": s.Tools()}
	case "tools/call":
		var params toolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			res.Error = &RPCError{Code: -32602, Message: "invalid tools/call params"}
			return res
		}
		result, err := s.CallTool(ctx, params.Name, params.Arguments)
		if err != nil {
			res.Error = &RPCError{Code: -32603, Message: err.Error()}
			return res
		}
		res.Result = result
	default:
		res.Error = &RPCError{Code: -32601, Message: "method not found"}
	}
	return res
}

// Serve reads and writes Content-Length-framed JSON-RPC messages.
func (s *Server) Serve(ctx context.Context, r io.Reader, w io.Writer) error {
	br := bufio.NewReader(r)
	for {
		msg, err := readMessage(br)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		var req Request
		if err := json.Unmarshal(msg, &req); err != nil {
			return err
		}
		res := s.Handle(ctx, req)
		if len(req.ID) == 0 && res.Error == nil {
			continue
		}
		encoded, err := json.Marshal(res)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(encoded)); err != nil {
			return err
		}
		if _, err := w.Write(encoded); err != nil {
			return err
		}
	}
}

func (s *Server) buildBoard(args map[string]any) (*chart.NatalChart, board.DTO, error) {
	nc, dto, _, err := s.buildBoardWithArgs(args)
	return nc, dto, err
}

func (s *Server) buildBoardWithArgs(args map[string]any) (*chart.NatalChart, board.DTO, chartArgs, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	subject, err := subjectFromArgs(parsed)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	nc, err := ansao.Build(subject, s.conv)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	dto, err := board.Build(nc, s.conv)
	if err != nil {
		return nil, board.DTO{}, chartArgs{}, err
	}
	return nc, dto, parsed, nil
}

func decodeChartArgs(args map[string]any) (chartArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return chartArgs{}, err
	}
	var parsed chartArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return chartArgs{}, err
	}
	return parsed, nil
}

func subjectFromArgs(args chartArgs) (chart.Subject, error) {
	if args.Hour < 0 || args.Hour > 23 {
		return chart.Subject{}, fmt.Errorf("hour must be between 0 and 23")
	}
	if args.Minute < 0 || args.Minute > 59 {
		return chart.Subject{}, fmt.Errorf("minute must be between 0 and 59")
	}
	mode := strings.ToLower(strings.TrimSpace(args.Calendar))
	if mode == "" {
		mode = "solar"
		if args.BirthDateIsSolar != nil && !*args.BirthDateIsSolar {
			mode = "lunar"
		}
	}
	switch mode {
	case "solar":
		if !validSolarDate(args.Day, args.Month, args.Year) {
			return chart.Subject{}, fmt.Errorf("invalid solar date")
		}
		return ansao.SubjectFromSolar(args.Day, args.Month, args.Year, args.Hour, args.Minute, args.Male), nil
	case "lunar":
		if args.Year <= 0 {
			return chart.Subject{}, fmt.Errorf("lunar year must be positive")
		}
		if args.Month < 1 || args.Month > 12 {
			return chart.Subject{}, fmt.Errorf("lunar month must be between 1 and 12")
		}
		if args.Day < 1 || args.Day > 30 {
			return chart.Subject{}, fmt.Errorf("lunar day must be between 1 and 30")
		}
		return ansao.SubjectFromLunar(args.Day, args.Month, args.Year, args.LeapMonth, args.Hour, args.Male), nil
	default:
		return chart.Subject{}, fmt.Errorf("calendar must be solar or lunar")
	}
}

func validSolarDate(day, month, year int) bool {
	if year <= 0 || month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Year() == year && int(t.Month()) == month && t.Day() == day
}

func parseRole(value string) (canon.PalaceRole, error) {
	key := strings.ToLower(strings.TrimSpace(value))
	if key == "" {
		return canon.RoleSelf, nil
	}
	switch key {
	case "mệnh", "menh", "self":
		return canon.RoleSelf, nil
	case "huynh đệ", "huynhde", "siblings":
		return canon.RoleSiblings, nil
	case "phu thê", "phuthe", "spouse":
		return canon.RoleSpouse, nil
	case "tử tức", "tutuc", "children":
		return canon.RoleChildren, nil
	case "tài bạch", "taibach", "wealth":
		return canon.RoleWealth, nil
	case "tật ách", "tatach", "health":
		return canon.RoleHealth, nil
	case "thiên di", "thiendi", "travel":
		return canon.RoleTravel, nil
	case "nô bộc", "noboc", "friends":
		return canon.RoleFriends, nil
	case "quan lộc", "quanloc", "career":
		return canon.RoleCareer, nil
	case "điền trạch", "dientrach", "property":
		return canon.RoleProperty, nil
	case "phúc đức", "phucduc", "fortune":
		return canon.RoleFortune, nil
	case "phụ mẫu", "phumau", "parents":
		return canon.RoleParents, nil
	default:
		return 0, fmt.Errorf("unknown role %q", value)
	}
}

func branchFromArgs(nc *chart.NatalChart, args chartArgs) (canon.Branch, error) {
	if args.Branch != "" {
		return parseBranch(args.Branch)
	}
	role, err := parseRole(args.Role)
	if err != nil {
		return 0, err
	}
	return nc.RoleAt[role], nil
}

func parseBranch(value string) (canon.Branch, error) {
	key := strings.ToLower(strings.TrimSpace(value))
	switch key {
	case "tý", "ty":
		return canon.BranchTy, nil
	case "sửu", "suu":
		return canon.BranchSuu, nil
	case "dần", "dan":
		return canon.BranchDan, nil
	case "mão", "mao":
		return canon.BranchMao, nil
	case "thìn", "thin":
		return canon.BranchThin, nil
	case "tỵ", "ti":
		return canon.BranchTi, nil
	case "ngọ", "ngo":
		return canon.BranchNgo, nil
	case "mùi", "mui":
		return canon.BranchMui, nil
	case "thân", "than":
		return canon.BranchThan, nil
	case "dậu", "dau":
		return canon.BranchDau, nil
	case "tuất", "tuat":
		return canon.BranchTuat, nil
	case "hợi", "hoi":
		return canon.BranchHoi, nil
	default:
		return 0, fmt.Errorf("unknown branch %q", value)
	}
}

func jsonResult(v any) (CallResult, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return CallResult{}, err
	}
	return CallResult{Content: []Content{{Type: "text", Text: string(data)}}}, nil
}

func errorResult(err error) CallResult {
	return CallResult{IsError: true, Content: []Content{{Type: "text", Text: err.Error()}}}
}

func cloneSchema(src map[string]any) map[string]any {
	clone := map[string]any{}
	for k, v := range src {
		clone[k] = v
	}
	props := map[string]any{}
	for k, v := range src["properties"].(map[string]any) {
		props[k] = v
	}
	clone["properties"] = props
	return clone
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(line, []byte("Content-Length:")) {
		return bytes.TrimSpace(line), nil
	}
	lengthText := strings.TrimSpace(strings.TrimPrefix(string(line), "Content-Length:"))
	length, err := strconv.Atoi(lengthText)
	if err != nil {
		return nil, err
	}
	for {
		line, err = r.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		if string(line) == "\r\n" || string(line) == "\n" {
			break
		}
	}
	msg := make([]byte, length)
	_, err = io.ReadFull(r, msg)
	return msg, err
}
