// HTTP/JSON API exposing the core business logic living in the Tool struct.
// The service is intentionally dependency‑injected and completely stateless
// so that the “real” Tool implementation (which depends on your domain code
// and data stores) can be swapped in unit tests or wired up by a DI container.
//
// ─────────────────────────────────────────────────────────────────────────────
// # Building & Running
//
//	go run ./server.go
//
// The server listens on :8080 by default (configurable via the PORT environment
// variable).
//
// ─────────────────────────────────────────────────────────────────────────────
// # Endpoints
//
// | Method | Path                 | Description                                                                 |
// |--------|----------------------|-----------------------------------------------------------------------------|
// | POST   | /shift-time          | Shift a reference time by the given offsets. Returns the formatted string.  |
// | POST   | /lookup-tuvi         | Batch lookup Tử Vi knowledge questions.                                     |
// | POST   | /generate-tuvi-chart | Generate a Vietnamese Tử Vi natal chart (and optional per‑date insights).    |
//
// ## JSON Schemas
//
// ### POST /shift-time
// Request:
//
//	{
//	  "years"  : int,
//	  "months" : int,
//	  "weeks"  : int,
//	  "days"   : int,
//	  "hours"  : int,
//	  "ref"    : "<RFC‑3339 timestamp>",   // optional (defaults to now)
//	  "layout" : "<Go time layout>"        // optional (defaults to RFC‑3339)
//	}
//
// Response:
//
//	{
//	  "result": "<formatted time>"
//	}
//
// ─────────────────────────────────────────────────────────────────────────────
// ### POST /lookup-tuvi
// Request:
//
//	{
//	  "questions": ["string", "…"]
//	}
//
// Response:
//
//	{
//	  "responses": ["string", "…"]
//	}
//
// ─────────────────────────────────────────────────────────────────────────────
// ### POST /generate-tuvi-chart
// Request (all ints unless noted):
//
//	{
//	  "mm"               : minuteOfBirth,
//	  "hh"               : hourOfBirth,
//	  "DD"               : dayOfBirth,
//	  "MM"               : monthOfBirth,
//	  "YY"               : yearOfBirth,
//	  "isBirthDateSolar" : bool,
//	  "isMale"           : bool,
//	  "ddAsking"         : dayQuestion,      // 0 means not supplied
//	  "mmAsking"         : monthQuestion,    // 0 means not supplied
//	  "yyAsking"         : yearQuestion,     // 0 means current year
//	  "isAskingDateSolar": bool
//	}
//
// Response:
//
//	{
//	  "chart": "string"   // multi‑line – preserve newlines on client
//	}
//
// ─────────────────────────────────────────────────────────────────────────────
// Example curl:
//
//	curl -X POST http://localhost:8080/shift-time \
//	     -H "Content-Type: application/json" \
//	     -d '{"years":1,"ref":"2025-04-23T12:00:00Z","layout":"02-01-2006"}'
//
// The server returns:
//
//	{"result":"23-04-2026"}
//
// ─────────────────────────────────────────────────────────────────────────────
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
	"tuvi/internal/agent"
	"tuvi/internal/tool"

	"github.com/ethereum/go-ethereum/log"
	"github.com/joho/godotenv"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

// ToolInterface defines the subset of methods from your domain Tool that the
// HTTP layer requires. Implementations generated elsewhere in your code‑base
// will fulfil this interface.
//
// If you already have a concrete *Tool struct (from the snippet you sent), just
// make sure it implements these methods and pass a pointer into NewServer().
// No changes inside the tool package are required.
type ToolInterface interface {
	ShiftTime(years, months, weeks, days, hours int, ref time.Time, layout string) string
	LookUpTuViKnowledge(questions []string) ([]string, error)
	GenerateTuViChart(mm, hh, DD, MM, YY int, isBirthDateSolar, isMale bool,
		ddAsking, mmAsking, yyAsking int, isAskingDateSolar bool) (string, error)
}

// NewTool is a placeholder. Replace with real factory / DI wiring.
func NewTool() ToolInterface {
	/* ───── logging ───── */
	logger := log.NewLogger(log.NewTerminalHandlerWithLevel(os.Stdout, log.LevelDebug, true))
	log.SetDefault(logger)

	/* ───── env + OpenAI client ───── */
	cwd, _ := os.Getwd()
	fmt.Println("Current working directory:", cwd)

	if err := godotenv.Load(); err != nil {
		fmt.Println("Failed to load .env file:", err)
	}

	apiKey, ok := os.LookupEnv("OPENAI_API_KEY")
	if !ok {
		fmt.Println("OPENAI_API_KEY not set in environment variables")
		return nil
	}
	client := openai.NewClient(option.WithAPIKey(apiKey))
	ctx := context.Background()
	
	/* ───── agents + tool registry ───── */
	t := tool.NewTool()
	knlAgent := agent.NewTuviKnowledgeAgent(&client, ctx, nil, "vs_6803b810c2ec8191a0f2ae8d5477657f", "gpt-4.1-nano", 50_000)
	mstAgent := agent.NewTuviMasterAgent(&client, ctx, t, "o4-mini", 50_000)

	t.RegisterAgent("tuvi_knowledge_agent", knlAgent)
	t.RegisterAgent("tuvi_master_agent", mstAgent)
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Server wiring
// ─────────────────────────────────────────────────────────────────────────────

// Server bundles the HTTP handlers and their shared dependencies.
type Server struct {
	tool ToolInterface
}

func NewServer(t ToolInterface) *Server {
	return &Server{tool: t}
}

// routes registers all endpoint patterns and returns an http.Handler.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/shift-time", s.shiftTimeHandler)
	mux.HandleFunc("/lookup-tuvi", s.lookupTuViHandler)
	mux.HandleFunc("/generate-tuvi-chart", s.generateChartHandler)
	return loggingMiddleware(mux)
}

// ─────────────────────────────────────────────────────────────────────────────
// Model definitions (request/response payloads)
// ─────────────────────────────────────────────────────────────────────────────

// ShiftTimeRequest mirrors the JSON schema documented above.
type ShiftTimeRequest struct {
	Years  int    `json:"years"`
	Months int    `json:"months"`
	Weeks  int    `json:"weeks"`
	Days   int    `json:"days"`
	Hours  int    `json:"hours"`
	Ref    string `json:"ref,omitempty"`    // RFC‑3339 timestamp
	Layout string `json:"layout,omitempty"` // Go time layout
}

type ShiftTimeResponse struct {
	Result string `json:"result"`
}

// LookupTuViRequest holds an array of free‑form questions.
type LookupTuViRequest struct {
	Questions []string `json:"questions"`
}

type LookupTuViResponse struct {
	Responses []string `json:"responses"`
}

// GenerateTuViRequest mirrors GenerateTuViChart() parameters.
type GenerateTuViRequest struct {
	MM                int  `json:"mm"` // minute
	HH                int  `json:"hh"` // hour
	DD                int  `json:"DD"` // day
	Month             int  `json:"MM"` // month (renamed to avoid clash)
	YY                int  `json:"YY"` // year
	IsBirthDateSolar  bool `json:"isBirthDateSolar"`
	IsMale            bool `json:"isMale"`
	DdAsking          int  `json:"ddAsking"`
	MmAsking          int  `json:"mmAsking"`
	YyAsking          int  `json:"yyAsking"`
	IsAskingDateSolar bool `json:"isAskingDateSolar"`
}

type GenerateTuViResponse struct {
	Chart string `json:"chart"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Handlers
// ─────────────────────────────────────────────────────────────────────────────

func (s *Server) shiftTimeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ShiftTimeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	var ref time.Time
	if req.Ref != "" {
		var err error
		ref, err = time.Parse(time.RFC3339, req.Ref)
		if err != nil {
			http.Error(w, "invalid ref timestamp: "+err.Error(), http.StatusBadRequest)
			return
		}
	}

	// Default to RFC‑3339 if caller omitted layout.
	layout := req.Layout
	if layout == "" {
		layout = time.RFC3339
	}

	if s.tool == nil {
		http.Error(w, "tool implementation not wired", http.StatusNotImplemented)
		return
	}

	result := s.tool.ShiftTime(req.Years, req.Months, req.Weeks, req.Days, req.Hours, ref, layout)
	writeJSON(w, ShiftTimeResponse{Result: result})
}

func (s *Server) lookupTuViHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LookupTuViRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Questions) == 0 {
		http.Error(w, "questions array cannot be empty", http.StatusBadRequest)
		return
	}

	if s.tool == nil {
		http.Error(w, "tool implementation not wired", http.StatusNotImplemented)
		return
	}

	resp, err := s.tool.LookUpTuViKnowledge(req.Questions)
	if err != nil {
		http.Error(w, "lookup error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, LookupTuViResponse{Responses: resp})
}

func (s *Server) generateChartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req GenerateTuViRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Basic validation.
	if req.DD == 0 || req.Month == 0 || req.YY == 0 {
		http.Error(w, "DD, MM and YY are required", http.StatusBadRequest)
		return
	}

	if s.tool == nil {
		http.Error(w, "tool implementation not wired", http.StatusNotImplemented)
		return
	}

	chart, err := s.tool.GenerateTuViChart(req.MM, req.HH, req.DD, req.Month, req.YY,
		req.IsBirthDateSolar, req.IsMale, req.DdAsking, req.MmAsking, req.YyAsking, req.IsAskingDateSolar)
	if err != nil {
		http.Error(w, "chart generation failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, GenerateTuViResponse{Chart: chart})
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// writeJSON marshals v to JSON (indent for readability in dev) and writes it
// with the correct content‑type.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")

	// Pretty‑print only in development for easier inspection.
	if os.Getenv("ENV") == "prod" {
		json.NewEncoder(w).Encode(v)
	} else {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(v)
	}
}

// loggingMiddleware emits a minimal access log for every request.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"remote", r.RemoteAddr,
			"duration", time.Since(start),
			"status", http.StatusOK,
		)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// main()
// ─────────────────────────────────────────────────────────────────────────────
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	tool := NewTool() // TODO: wire your real implementation here.
	if tool == nil {
		log.Crit("Tool implementation not wired")
		return
	}

	srv := NewServer(tool)
	log.Info("Starting server", "port", port)
	if err := http.ListenAndServe(":"+strconv.Itoa(atoiOrDefault(port, 8080)), srv.routes()); err != nil {
		log.Crit("Failed to start server", "err", err)
	}
}

// atoiOrDefault is a small helper because ListenAndServe wants an int port in log.
func atoiOrDefault(s string, def int) int {
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	return def
}
