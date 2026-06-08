package apihttp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"tuvi/internal/analysis"
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func TestCreateAndGetChart(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	body := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	res, err := http.Post(ts.URL+"/v1/charts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	require.Equal(t, "*", res.Header.Get("Access-Control-Allow-Origin"))

	var created ChartResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&created))
	require.NotEmpty(t, created.ID)
	require.Equal(t, created.ID, created.Board.Center.BuildHash)
	require.Equal(t, "Canh", created.Board.Center.YearStem)
	require.Equal(t, "Ngọ", created.Board.Center.YearBranch)

	self := findRole(t, created.Board.Cells[:], "Mệnh")
	require.Equal(t, "Sửu", self.Branch)
	require.NotEmpty(t, self.Stars)

	get, err := http.Get(ts.URL + "/v1/charts/" + created.ID)
	require.NoError(t, err)
	defer get.Body.Close()
	require.Equal(t, http.StatusOK, get.StatusCode)

	var fetched ChartResponse
	require.NoError(t, json.NewDecoder(get.Body).Decode(&fetched))
	require.Equal(t, created.ID, fetched.ID)
	require.Equal(t, created.Board.Center.BuildHash, fetched.Board.Center.BuildHash)
}

func TestOptionsAllowsFrontendNoCacheHeaders(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	req, err := http.NewRequest(http.MethodOptions, ts.URL+"/v1/charts", nil)
	require.NoError(t, err)
	req.Header.Set("Origin", "http://localhost:3939")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "content-type,cache-control,pragma")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	require.Equal(t, http.StatusNoContent, res.StatusCode)
	allowed := strings.ToLower(res.Header.Get("Access-Control-Allow-Headers"))
	require.Contains(t, allowed, "content-type")
	require.Contains(t, allowed, "cache-control")
	require.Contains(t, allowed, "pragma")
}

func TestAnalysisConversationMessageEndpoints(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	chartBody := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	chartRes, err := http.Post(ts.URL+"/v1/charts", "application/json", bytes.NewReader(chartBody))
	require.NoError(t, err)
	defer chartRes.Body.Close()
	require.Equal(t, http.StatusCreated, chartRes.StatusCode)
	var chart ChartResponse
	require.NoError(t, json.NewDecoder(chartRes.Body).Decode(&chart))

	conversationBody := []byte(`{"title":"Thread Mệnh","entity_addr":"palace:self","target":"palace"}`)
	conversationRes, err := http.Post(ts.URL+"/v1/charts/"+chart.ID+"/analysis-conversations", "application/json", bytes.NewReader(conversationBody))
	require.NoError(t, err)
	defer conversationRes.Body.Close()
	require.Equal(t, http.StatusCreated, conversationRes.StatusCode)
	var conversationPayload analysisConversationResponse
	require.NoError(t, json.NewDecoder(conversationRes.Body).Decode(&conversationPayload))
	require.NotEmpty(t, conversationPayload.Conversation.ID)
	require.Equal(t, "palace:self", conversationPayload.Conversation.EntityAddr)

	userBody := []byte(`{"role":"user","markdown":"Nói kỹ hơn","status":"final"}`)
	userRes, err := http.Post(ts.URL+"/v1/analysis-conversations/"+conversationPayload.Conversation.ID+"/messages", "application/json", bytes.NewReader(userBody))
	require.NoError(t, err)
	defer userRes.Body.Close()
	require.Equal(t, http.StatusCreated, userRes.StatusCode)

	assistantBody := []byte(`{"role":"assistant","title":"Nói kỹ hơn","status":"pending"}`)
	assistantRes, err := http.Post(ts.URL+"/v1/analysis-conversations/"+conversationPayload.Conversation.ID+"/messages", "application/json", bytes.NewReader(assistantBody))
	require.NoError(t, err)
	defer assistantRes.Body.Close()
	require.Equal(t, http.StatusCreated, assistantRes.StatusCode)
	var assistantPayload analysisMessageResponse
	require.NoError(t, json.NewDecoder(assistantRes.Body).Decode(&assistantPayload))
	require.Equal(t, int64(2), assistantPayload.Message.Seq)

	patchBody := []byte(`{"run_id":"run-a","markdown":"Đã trả lời","status":"final"}`)
	patchReq, err := http.NewRequest(http.MethodPatch, ts.URL+"/v1/analysis-conversations/"+conversationPayload.Conversation.ID+"/messages/"+assistantPayload.Message.ID, bytes.NewReader(patchBody))
	require.NoError(t, err)
	patchReq.Header.Set("Content-Type", "application/json")
	patchRes, err := http.DefaultClient.Do(patchReq)
	require.NoError(t, err)
	defer patchRes.Body.Close()
	require.Equal(t, http.StatusOK, patchRes.StatusCode)

	messagesRes, err := http.Get(ts.URL + "/v1/analysis-conversations/" + conversationPayload.Conversation.ID + "/messages")
	require.NoError(t, err)
	defer messagesRes.Body.Close()
	require.Equal(t, http.StatusOK, messagesRes.StatusCode)
	var messagesPayload analysisMessagesResponse
	require.NoError(t, json.NewDecoder(messagesRes.Body).Decode(&messagesPayload))
	require.Len(t, messagesPayload.Messages, 2)
	require.Equal(t, "user", messagesPayload.Messages[0].Role)
	require.Equal(t, "assistant", messagesPayload.Messages[1].Role)
	require.Equal(t, "Đã trả lời", messagesPayload.Messages[1].Markdown)
}

func TestHandlerRequiresInternalTokenWhenConfigured(t *testing.T) {
	t.Setenv("TUVI_INTERNAL_API_TOKEN", "secret-token")
	srv := NewServer(convention.CohocVNReference())

	unauthorized := httptest.NewRecorder()
	srv.Handler().ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/v1/charts", nil))
	require.Equal(t, http.StatusUnauthorized, unauthorized.Code)

	health := httptest.NewRecorder()
	srv.Handler().ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	require.Equal(t, http.StatusOK, health.Code)

	authorized := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/charts", nil)
	req.Header.Set(internalAPITokenHeader, "secret-token")
	srv.Handler().ServeHTTP(authorized, req)
	require.Equal(t, http.StatusOK, authorized.Code)
}

func TestAfterSeqPrefersLastEventIDHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/analysis-runs/run/stream?after=5", nil)
	req.Header.Set("Last-Event-ID", "9")
	require.Equal(t, int64(9), afterSeqFromRequest(req))
}

func TestPalaceButtonPromptDoesNotForceTimedMode(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:    "reading",
		Entity:   "palace:spouse",
		Question: "Luận giải cung Phu Thê tổng quát theo nguyên cục. Không luận Đại vận, Tiểu hạn, Lưu niên hoặc lưu tinh nếu câu hỏi không nêu thời gian.",
		Topic:    "relationship",
		Time: struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
			Hour  int `json:"hour"`
		}{Year: 2026, Month: 4},
	})

	require.Equal(t, project.TimeCoord{}, req.Time)
	require.Equal(t, "palace_reading", analysisMode(req))
	require.False(t, questionRequestsTime(req.Question))
}

func TestExplicitPalaceTimingStillUsesTimedMode(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:    "reading",
		Entity:   "palace:spouse",
		Question: "Luận cung Phu Thê trong năm 2026 và tháng 4 âm lịch.",
		Topic:    "relationship",
		Time: struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
			Hour  int `json:"hour"`
		}{Year: 2026, Month: 4},
	})

	require.Equal(t, project.TimeCoord{Year: 2026, Month: 4}, req.Time)
	require.Equal(t, "timed_reading", analysisMode(req))
	require.True(t, questionRequestsTime(req.Question))
}

func TestFollowUpTranscriptDoesNotForceTimedMode(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:  "reading",
		Entity: "palace:health",
		Question: "[follow_up]\n\nHội thoại gần nhất:\nAssistant: Trong năm 2026, Lưu niên kích hoạt cung Tật Ách.\n\n" +
			"Câu hỏi mới của người dùng: nói kỹ hơn ý này",
		Topic: "health",
		Time: struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
			Hour  int `json:"hour"`
		}{Year: 2026, Month: 4},
	})

	require.Equal(t, project.TimeCoord{}, req.Time)
	require.Equal(t, "nói kỹ hơn ý này", analysisRoutingQuestion(req.Question))
	require.Equal(t, "follow_up", analysisMode(req))
}

func TestRunRequestStripsLegacyClientEvidenceContext(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:  "reading",
		Entity: "pattern:test",
		Question: "Luận giải cách cục này theo nguyên cục.\n\n" +
			"Bối cảnh deterministic từ giao diện:\n" +
			"- Cung Tử Tức tại Thìn có Tử vi, L. Đà la và marker Triệt.\n\n" +
			"Bằng chứng rút gọn: Tử vi · Thìn; Triệt · Thìn.",
		Topic: "custom",
	})

	require.Equal(t, "Luận giải cách cục này theo nguyên cục.", req.Question)
	require.NotContains(t, req.Question, "Tử Tức")
	require.NotContains(t, req.Question, "Bối cảnh deterministic")
}

func TestRunRequestStripsLegacyClientEvidenceWithoutLosingFollowUpQuestion(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:  "reading",
		Entity: "palace:children",
		Question: "[follow_up]\n\nHội thoại gần nhất:\nUser: Luận cung Tử Tức.\n\n" +
			"Bối cảnh deterministic từ giao diện:\n" +
			"- FE nói Tử Tức Thìn bị Triệt.\n\n" +
			"Câu hỏi mới của người dùng: vậy core engine xác nhận điều gì?",
		Topic: "children",
	})

	require.NotContains(t, req.Question, "FE nói")
	require.Equal(t, "vậy core engine xác nhận điều gì?", analysisRoutingQuestion(req.Question))
	require.Equal(t, "follow_up", analysisMode(req))
}

func TestPatternMarkdownUsesPrintableRelationKey(t *testing.T) {
	var dto board.DTO
	dto.Cells[canon.BranchTy] = board.CellDTO{Role: "Mệnh", Branch: "Tý"}
	text := patternMarkdown(pattern.Match{
		ID:       pattern.ID("test_pattern"),
		Name:     "Test Pattern",
		Relation: pattern.RelationConjunction,
		Branches: []canon.Branch{canon.BranchTy},
	}, dto, convention.CohocVNReference())

	require.NotContains(t, text, "\x00")
	require.Contains(t, text, "Relation: same_palace")
}

func TestCreateChartPersistsInputsAndDedupes(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	cache := store.NewNatalCache(2)
	srv := NewServerWithStore(convention.CohocVNReference(), repo, cache)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	body := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	created, status := postChart(t, ts.URL, body)
	require.Equal(t, http.StatusCreated, status)
	duplicate, status := postChart(t, ts.URL, body)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, created.ID, duplicate.ID)

	record, ok, err := repo.GetChart(context.Background(), created.ID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, created.ID, record.BuildHash)
	require.Equal(t, 1990, record.Subject.Year)
	require.Equal(t, uint8(6), record.Subject.LunarMonth)
	require.Equal(t, "cohoc_vn_reference", string(record.Convention))

	cached, ok := cache.Get(created.ID)
	require.True(t, ok)
	require.Equal(t, record.Subject, cached.Subject)
}

func TestGetAndListRecomputeFromStoredInputsAfterServerRestart(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	first := NewServerWithStore(convention.CohocVNReference(), repo, store.NewNatalCache(2))
	firstTS := httptest.NewServer(first.Handler())
	body := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	created, status := postChart(t, firstTS.URL, body)
	require.Equal(t, http.StatusCreated, status)
	firstTS.Close()

	second := NewServerWithStore(convention.CohocVNReference(), repo, store.NewNatalCache(2))
	secondTS := httptest.NewServer(second.Handler())
	t.Cleanup(secondTS.Close)

	get, err := http.Get(secondTS.URL + "/v1/charts/" + created.ID)
	require.NoError(t, err)
	defer get.Body.Close()
	require.Equal(t, http.StatusOK, get.StatusCode)
	var fetched ChartResponse
	require.NoError(t, json.NewDecoder(get.Body).Decode(&fetched))
	require.Equal(t, created.ID, fetched.ID)
	require.Equal(t, created.Board.Center.BuildHash, fetched.Board.Center.BuildHash)

	list, err := http.Get(secondTS.URL + "/v1/charts")
	require.NoError(t, err)
	defer list.Body.Close()
	require.Equal(t, http.StatusOK, list.StatusCode)
	var listed ListChartsResponse
	require.NoError(t, json.NewDecoder(list.Body).Decode(&listed))
	require.Len(t, listed.Charts, 1)
	require.Equal(t, created.ID, listed.Charts[0].ID)
	require.Equal(t, "Canh", listed.Charts[0].Center.YearStem)
}

func TestProjectedViewRouteReturnsBoardWithCacheHeaders(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	first, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/view?year=2026&month=4")
	require.NoError(t, err)
	defer first.Body.Close()
	require.Equal(t, http.StatusOK, first.StatusCode)
	require.NotEmpty(t, first.Header.Get("ETag"))
	require.Contains(t, first.Header.Get("Cache-Control"), "max-age")
	var projected ChartResponse
	require.NoError(t, json.NewDecoder(first.Body).Decode(&projected))
	require.Equal(t, created.ID, projected.ID)
	require.True(t, containsCycleLabel(projected.Board, "Lưu niên"))
	require.True(t, containsCycleLabel(projected.Board, "Nguyệt hạn"))

	second, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/view?year=2026&month=4")
	require.NoError(t, err)
	defer second.Body.Close()
	require.Equal(t, http.StatusOK, second.StatusCode)
	require.Equal(t, first.Header.Get("ETag"), second.Header.Get("ETag"))
}

func TestPalaceRouteReturnsRoleFocusedCell(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/palace/self?year=2026")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.NotEmpty(t, res.Header.Get("ETag"))
	var payload struct {
		ID     string        `json:"id"`
		Palace board.CellDTO `json:"palace"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
	require.Equal(t, created.ID, payload.ID)
	require.Equal(t, "Mệnh", payload.Palace.Role)
	require.NotEmpty(t, payload.Palace.Stars)

	bad, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/palace/not-a-role")
	require.NoError(t, err)
	defer bad.Body.Close()
	require.Equal(t, http.StatusBadRequest, bad.StatusCode)
}

func TestGraphRouteReturnsLocalizedGraphWithCacheHeaders(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/graph?year=2026&month=4")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.NotEmpty(t, res.Header.Get("ETag"))
	var payload struct {
		ID    string         `json:"id"`
		Graph board.GraphDTO `json:"graph"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
	require.Equal(t, created.ID, payload.ID)
	require.NotEmpty(t, payload.Graph.Nodes)
	require.NotEmpty(t, payload.Graph.Edges)
	require.True(t, graphHasNodeLabel(payload.Graph, "Lá số"))
	require.True(t, graphHasEdgeLabel(payload.Graph, "xung chiếu"))
}

func TestGraphRouteReturnsPatternContract(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	graphURL := ts.URL + "/v1/charts/" + created.ID + "/graph?year=2026&month=4"
	first, err := http.Get(graphURL)
	require.NoError(t, err)
	defer first.Body.Close()
	require.Equal(t, http.StatusOK, first.StatusCode)
	firstETag := first.Header.Get("ETag")
	require.NotEmpty(t, firstETag)
	firstBody, err := io.ReadAll(first.Body)
	require.NoError(t, err)
	var payload GraphResponse
	require.NoError(t, json.Unmarshal(firstBody, &payload))
	require.Equal(t, created.ID, payload.ID)

	patternNode := findPatternNode(t, payload.Graph)
	require.NotEmpty(t, patternNode.PatternID)
	require.NotEmpty(t, patternNode.PatternMatchID)
	require.NotEqual(t, patternNode.PatternID, patternNode.PatternMatchID)
	require.Equal(t, patternNode.PatternMatchID, patternNode.ID)
	require.NotEmpty(t, patternNode.Pattern)
	require.NotEmpty(t, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternFocus)
	require.NotEmpty(t, patternNode.PatternNarrative)
	require.Contains(t, patternNode.PatternNarrative, patternNode.Pattern)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternRelation)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternFocus)
	require.NotEmpty(t, patternNode.PatternExplanation)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Kind)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Text)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Kind)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Branches)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Branches[0].Name)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Branches[0].Name)

	second, err := http.Get(graphURL)
	require.NoError(t, err)
	defer second.Body.Close()
	require.Equal(t, http.StatusOK, second.StatusCode)
	require.Equal(t, firstETag, second.Header.Get("ETag"))
	secondBody, err := io.ReadAll(second.Body)
	require.NoError(t, err)
	require.Equal(t, firstBody, secondBody)
	var repeated GraphResponse
	require.NoError(t, json.Unmarshal(secondBody, &repeated))
	repeatedPatternNode := findPatternNode(t, repeated.Graph)
	require.Equal(t, patternNode.PatternMatchID, repeatedPatternNode.PatternMatchID)
	require.Equal(t, patternNode.PatternNarrative, repeatedPatternNode.PatternNarrative)
}

func TestAnalysisRouteReturnsPersistedSections(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	_, err := analysisRepo.UpsertAnalysis(context.Background(), store.AnalysisInput{
		Signature:  "sig-a",
		ChartID:    created.ID,
		EntityAddr: "palace:self",
		Scope:      "palace",
		Time:       project.TimeCoord{Year: 2026},
		Title:      "Cung Mệnh",
		Markdown:   "Persisted analysis.",
		Status:     store.AnalysisStatusFinal,
	})
	require.NoError(t, err)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analysis?scope=palace&entity=palace:self&year=2026")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var payload AnalysisResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
	require.Equal(t, created.ID, payload.ID)
	require.Len(t, payload.Sections, 1)
	require.Equal(t, "Cung Mệnh", payload.Sections[0].Title)
	require.Equal(t, "Persisted analysis.", payload.Sections[0].Markdown)
}

func TestAnalyzeRouteStreamsPersistsAndReplaysCachedSection(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventThinking, Text: "checking graph"},
		{Type: analysis.EventDelta, Text: "drafting"},
		{Type: analysis.EventSection, Section: &store.AnalysisInput{
			Title:    "Cung Mệnh",
			Markdown: "Generated analysis.",
			Refs:     []store.AnalysisRef{{Kind: "palace", ID: "self"}},
			Status:   store.AnalysisStatusFinal,
		}},
	}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	url := ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=palace&entity=palace:self&year=2026"
	first, err := http.Get(url)
	require.NoError(t, err)
	defer first.Body.Close()
	require.Equal(t, http.StatusOK, first.StatusCode)
	require.Contains(t, first.Header.Get("Content-Type"), "text/event-stream")
	firstBody, err := io.ReadAll(first.Body)
	require.NoError(t, err)
	firstText := string(firstBody)
	require.Contains(t, firstText, "event: thinking")
	require.Contains(t, firstText, "event: section")
	require.Contains(t, firstText, "Generated analysis.")
	require.Equal(t, uint64(1), fake.calls.Load())

	sections, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{
		ChartID:    created.ID,
		EntityAddr: "palace:self",
		Scope:      "palace",
		Time:       project.TimeCoord{Year: 2026},
	})
	require.NoError(t, err)
	require.Len(t, sections, 1)
	require.Equal(t, "Generated analysis.", sections[0].Markdown)

	second, err := http.Get(url)
	require.NoError(t, err)
	defer second.Body.Close()
	require.Equal(t, http.StatusOK, second.StatusCode)
	secondBody, err := io.ReadAll(second.Body)
	require.NoError(t, err)
	require.Contains(t, string(secondBody), "event: section")
	require.Contains(t, string(secondBody), "Generated analysis.")
	require.Equal(t, uint64(1), fake.calls.Load(), "cached final section should not call analyzer again")
}

func TestParseAnalyzeQueryIgnoresIncidentalYearForCoreQuestion(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/charts/id/analyze?scope=reading&entity=chart&year=2026&question=Analyze%20full%20chart", nil)
	query, err := parseAnalyzeQuery(req)
	require.NoError(t, err)
	require.Equal(t, "general", query.Topic)
	require.Zero(t, query.Time.Year)
}

func TestParseAnalyzeQueryKeepsYearForTimedQuestion(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/charts/id/analyze?scope=reading&entity=chart&year=2026&question=career%20in%202026", nil)
	query, err := parseAnalyzeQuery(req)
	require.NoError(t, err)
	require.Equal(t, "career", query.Topic)
	require.Equal(t, 2026, query.Time.Year)
}

func TestAnalyzeRouteSingleFlightsIdenticalMisses(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	release := make(chan struct{})
	fake := &fakeAnalyzer{
		wait: release,
		events: []analysis.Event{{Type: analysis.EventSection, Section: &store.AnalysisInput{
			Title:    "Cung Mệnh",
			Markdown: "Single flight analysis.",
			Status:   store.AnalysisStatusFinal,
		}}},
	}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	url := ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=palace&entity=palace:self&year=2026"
	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := http.Get(url)
			require.NoError(t, err)
			defer res.Body.Close()
			_, err = io.ReadAll(res.Body)
			require.NoError(t, err)
			statuses <- res.StatusCode
		}()
	}
	for fake.calls.Load() == 0 {
	}
	close(release)
	wg.Wait()
	close(statuses)
	for status := range statuses {
		require.Equal(t, http.StatusOK, status)
	}
	require.Equal(t, uint64(1), fake.calls.Load())
}

func TestAnalyzeQuestionRunsBaselinePreflightBeforeAgent(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{{Type: analysis.EventDelta, Text: "Career answer."}}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&topic=career&year=2026&question=How%20is%20career%20in%202026")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "event: state")
	require.Contains(t, text, "event: memory_update")
	require.Contains(t, text, "baseline.overview")
	require.Contains(t, text, "palace.career.natal")
	require.Contains(t, text, "event: validation")
	require.Contains(t, text, "Career answer.")

	fake.mu.Lock()
	require.Len(t, fake.requests, 1)
	require.Equal(t, "How is career in 2026", fake.requests[0].Question)
	require.Equal(t, "career", fake.requests[0].Topic)
	require.Contains(t, fake.requests[0].Prompt, "reading_context.get")
	require.Contains(t, fake.requests[0].Prompt, "MCP chart birth arguments")
	require.Contains(t, fake.requests[0].Prompt, "calendar: lunar")
	require.Contains(t, fake.requests[0].Prompt, "birth_date_solar: false")
	require.Contains(t, fake.requests[0].Prompt, "tuvi_chart_reading_context_get")
	fake.mu.Unlock()

	baseline, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, Scope: "baseline.overview", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.NotEmpty(t, baseline)
	career, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, EntityAddr: "palace:career", Scope: "palace.career.natal", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.NotEmpty(t, career)
	history, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, EntityAddr: "chart", Scope: "history.reading", Time: project.TimeCoord{Year: 2026}, Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, "How is career in 2026", history[0].Title)
	require.Contains(t, history[0].Markdown, "Career answer.")
}

func TestAnalyzeQuestionPersistsSafeTrace(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventThinking, Text: "raw chain-of-thought should not be stored"},
		{Type: analysis.EventToolCall, Tool: &analysis.ToolEvent{
			Name:  "tuvi_chart_transforms_get",
			State: "running",
			Input: json.RawMessage(`{"source":"palace_stem","role":"self","question":"abc\u0000def"}`),
		}},
		{Type: analysis.EventToolResult, Tool: &analysis.ToolEvent{
			Name:   "tuvi_chart_transforms_get",
			State:  "completed",
			Output: json.RawMessage(`{"lines":[]}`),
		}},
		{Type: analysis.EventDelta, Text: "Trace answer."},
	}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&question=Trace%20test")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	_, err = io.ReadAll(res.Body)
	require.NoError(t, err)

	history, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, EntityAddr: "chart", Scope: "history.reading", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Contains(t, history[0].Markdown, "Trace answer.")
	require.NotContains(t, string(history[0].Trace), "chain-of-thought")
	require.NotContains(t, string(history[0].Trace), "\x00")

	var trace struct {
		Source           string                   `json:"source"`
		PromptVersion    string                   `json:"prompt_version"`
		Events           []map[string]interface{} `json:"events"`
		StreamDeltaChars int                      `json:"stream_delta_chars"`
		OutputChars      int                      `json:"output_chars"`
	}
	require.NoError(t, json.Unmarshal(history[0].Trace, &trace))
	require.Equal(t, "apihttp.durable_run", trace.Source)
	require.Equal(t, analysis.SystemPromptVersion, trace.PromptVersion)
	require.Equal(t, len([]rune("Trace answer.")), trace.StreamDeltaChars)
	require.Equal(t, len([]rune("Trace answer.")), trace.OutputChars)

	foundCall := false
	foundResult := false
	for _, event := range trace.Events {
		if event["tool"] != "tuvi_chart_transforms_get" {
			continue
		}
		switch event["type"] {
		case string(analysis.EventToolCall):
			foundCall = true
			input, ok := event["input"].(map[string]interface{})
			require.True(t, ok)
			require.Equal(t, "palace_stem", input["source"])
			require.Equal(t, "abcdef", input["question"])
		case string(analysis.EventToolResult):
			foundResult = true
			output, ok := event["output"].(map[string]interface{})
			require.True(t, ok)
			require.Contains(t, output, "lines")
		}
	}
	require.True(t, foundCall)
	require.True(t, foundResult)
}

func TestAnalyzeQuestionFailsWhenMCPToolIsNotConnected(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	runRepo := store.NewMemoryAnalysisRunRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventDelta, Text: "Partial answer should not persist."},
		{Type: analysis.EventToolResult, Tool: &analysis.ToolEvent{
			Name:   "tuvi_chart_analysis_get",
			State:  "error",
			Output: json.RawMessage(`"Not connected"`),
		}},
		{Type: analysis.EventDelta, Text: "More degraded answer."},
	}}
	srv := NewServerWithAnalysisRuns(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, runRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&question=Tool%20failure")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "event: tool_result")
	require.Contains(t, text, "event: error")
	require.Contains(t, strings.ToLower(text), "not connected")
	require.Contains(t, text, "event: done")
	require.NotContains(t, text, "More degraded answer.")

	runs, err := runRepo.ListAnalysisRuns(context.Background(), store.AnalysisRunsQuery{ChartID: created.ID})
	require.NoError(t, err)
	require.Len(t, runs, 1)
	require.Equal(t, store.AnalysisRunError, runs[0].Status)

	history, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{ChartID: created.ID, Scope: "history.reading", Status: store.AnalysisStatusFinal})
	require.NoError(t, err)
	require.Empty(t, history)
}

func TestAnalyzeQuestionFlushesBaselineBeforeAgentCompletes(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	release := make(chan struct{})
	fake := &fakeAnalyzer{
		wait:   release,
		events: []analysis.Event{{Type: analysis.EventDelta, Text: "Career answer."}},
	}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	url := ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=reading&entity=chart&topic=career&year=2026&question=How%20is%20career%20in%202026"
	responses := make(chan *http.Response, 1)
	errors := make(chan error, 1)
	go func() {
		res, err := http.Get(url)
		if err != nil {
			errors <- err
			return
		}
		responses <- res
	}()

	var res *http.Response
	select {
	case res = <-responses:
	case err := <-errors:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("question analysis did not flush baseline SSE before analyzer completed")
	}
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, res.Header.Get("Content-Type"), "text/event-stream")

	close(release)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "event: state")
	require.Contains(t, text, "event: memory_update")
}

func TestAnalysisRunReplaysAfterOriginalConnectionIsGone(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{{Type: analysis.EventDelta, Text: "Replay answer."}}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":3,"month":12,"year":2004,"hour":2,"minute":30,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	body := bytes.NewReader([]byte(`{"scope":"reading","entity":"chart","question":"Replay test","topic":"general"}`))
	res, err := http.Post(ts.URL+"/v1/charts/"+created.ID+"/analysis-runs", "application/json", body)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var createdRun analysisRunResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&createdRun))
	require.NotEmpty(t, createdRun.Run.ID)

	require.Eventually(t, func() bool {
		runRes, err := http.Get(ts.URL + "/v1/analysis-runs/" + createdRun.Run.ID)
		if err != nil {
			return false
		}
		defer runRes.Body.Close()
		var payload analysisRunResponse
		if json.NewDecoder(runRes.Body).Decode(&payload) != nil {
			return false
		}
		return payload.Run.Status == store.AnalysisRunDone
	}, 2*time.Second, 25*time.Millisecond)

	stream, err := http.Get(ts.URL + "/v1/analysis-runs/" + createdRun.Run.ID + "/stream?after=0")
	require.NoError(t, err)
	defer stream.Body.Close()
	require.Equal(t, http.StatusOK, stream.StatusCode)
	streamBody, err := io.ReadAll(stream.Body)
	require.NoError(t, err)
	text := string(streamBody)
	require.Contains(t, text, "id: ")
	require.Contains(t, text, `"seq"`)
	require.Contains(t, text, "Replay answer.")
	require.Contains(t, text, "event: done")

	replayed, err := http.Get(ts.URL + "/v1/analysis-runs/" + createdRun.Run.ID + "/stream?after=47")
	require.NoError(t, err)
	defer replayed.Body.Close()
	replayedBody, err := io.ReadAll(replayed.Body)
	require.NoError(t, err)
	require.NotContains(t, string(replayedBody), `"seq":1`)
}

func TestMetricsRouteExposesCounters(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)
	_, _ = http.Get(ts.URL + "/v1/charts/" + created.ID)
	_, _ = http.Get(ts.URL + "/v1/charts/" + created.ID + "/view?year=2026")

	res, err := http.Get(ts.URL + "/metrics")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, res.Header.Get("Content-Type"), "text/plain")
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "tuvi_chart_create_total")
	require.Contains(t, text, "tuvi_chart_read_total")
	require.Contains(t, text, "tuvi_chart_view_total")
}

type fakeAnalyzer struct {
	calls    atomic.Uint64
	wait     <-chan struct{}
	events   []analysis.Event
	mu       sync.Mutex
	requests []analysis.Request
}

func (a *fakeAnalyzer) Analyze(ctx context.Context, req analysis.Request) (<-chan analysis.Event, error) {
	a.calls.Add(1)
	a.mu.Lock()
	a.requests = append(a.requests, req)
	a.mu.Unlock()
	out := make(chan analysis.Event)
	go func() {
		defer close(out)
		if a.wait != nil {
			select {
			case <-a.wait:
			case <-ctx.Done():
				out <- analysis.Event{Type: analysis.EventError, Text: ctx.Err().Error()}
				return
			}
		}
		for _, event := range a.events {
			out <- event
		}
	}()
	return out, nil
}

func TestCreateChartRejectsInvalidInput(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/charts", bytes.NewReader([]byte(`{"calendar":"lunar","day":31,"month":6,"year":1990,"hour":12,"male":true}`)))

	srv.Handler().ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	var got ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, "bad_request", got.Error.Code)
	require.Contains(t, got.Error.Message, "lunar day")
}

func TestCORSPreflight(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/v1/charts", nil)

	srv.Handler().ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	require.Contains(t, rec.Header().Get("Access-Control-Allow-Methods"), "POST")
}

func postChart(t *testing.T, baseURL string, body []byte) (ChartResponse, int) {
	t.Helper()
	res, err := http.Post(baseURL+"/v1/charts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer res.Body.Close()
	var created ChartResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&created))
	return created, res.StatusCode
}

func containsCycleLabel(dto board.DTO, label string) bool {
	for _, cell := range dto.Cells {
		for _, cycle := range cell.Cycles {
			if cycle.Label == label {
				return true
			}
		}
	}
	return false
}

func graphHasNodeLabel(graph board.GraphDTO, label string) bool {
	for _, node := range graph.Nodes {
		if node.Label == label {
			return true
		}
	}
	return false
}

func findPatternNode(t *testing.T, graph board.GraphDTO) board.GraphNodeDTO {
	t.Helper()
	for _, node := range graph.Nodes {
		if node.Kind == "pattern" {
			return node
		}
	}
	t.Fatal("pattern node not found")
	return board.GraphNodeDTO{}
}

func graphHasEdgeLabel(graph board.GraphDTO, label string) bool {
	for _, edge := range graph.Edges {
		if strings.Contains(edge.Label, label) {
			return true
		}
	}
	return false
}

func findRole(t *testing.T, cells []board.CellDTO, role string) board.CellDTO {
	t.Helper()
	for _, cell := range cells {
		if cell.Role == role {
			return cell
		}
	}
	t.Fatalf("role %q not found", role)
	return board.CellDTO{}
}
