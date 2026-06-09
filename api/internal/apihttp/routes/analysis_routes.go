package routes

import (
	"encoding/json"
	"net/http"
	"strings"
	"tuvi/internal/analysis"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func (s *Server) handleChartAnalysis(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	scope, entity, t, err := parseAnalysisQuery(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	sections, err := s.analysisRepo.GetAnalysis(r.Context(), store.AnalysisQuery{
		ChartID:    record.ID,
		EntityAddr: entity,
		Scope:      scope,
		Time:       t,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "analysis_store_failed", err.Error())
		return
	}
	s.writeCacheableJSON(w, r, cacheKey("analysis", record, t, scope+"|"+entity), AnalysisResponse{ID: record.ID, Sections: sections})
}

func (s *Server) handleChartAnalyze(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	if s.analyzer == nil {
		writeError(w, http.StatusServiceUnavailable, "analysis_unavailable", "analysis analyzer is not configured")
		return
	}
	req, err := parseAnalyzeQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	signature := analysisSignature(record, req.Scope, req.Entity, req.Time, "", req.Question)
	setSSEHeaders(w)
	run, err := s.createOrReuseAnalysisRun(r.Context(), record, req, signature)
	if err != nil {
		writeSSE(w, string(analysis.EventError), map[string]string{"error": err.Error()})
		return
	}
	s.streamAnalysisRunEvents(w, r, run.ID, 0)
}

func (s *Server) handleChartAnalysisRuns(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	switch r.Method {
	case http.MethodPost:
		s.handleCreateAnalysisRun(w, r, record)
	case http.MethodGet:
		runs, err := s.runRepo.ListAnalysisRuns(r.Context(), store.AnalysisRunsQuery{
			ChartID: record.ID,
			Status:  strings.TrimSpace(r.URL.Query().Get("status")),
			Limit:   50,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "analysis_run_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (s *Server) handleChartAnalysisConversations(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	userID := userIDFromRequest(r)
	switch r.Method {
	case http.MethodGet:
		conversations, err := s.conversationRepo.ListConversations(r.Context(), store.AnalysisConversationsQuery{
			UserID:  userID,
			ChartID: record.ID,
			Status:  strings.TrimSpace(r.URL.Query().Get("status")),
			Limit:   limitFromRequest(r, 50, 100),
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, analysisConversationsResponse{Conversations: conversations})
	case http.MethodPost:
		var body analysisConversationRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
			return
		}
		id := strings.TrimSpace(body.ID)
		if id == "" {
			id = newAnalysisConversationID()
		}
		conversation, err := s.conversationRepo.CreateConversation(r.Context(), store.AnalysisConversationInput{
			ID:         id,
			UserID:     userID,
			ChartID:    record.ID,
			EntityAddr: body.EntityAddr,
			Target:     body.Target,
			Title:      body.Title,
			Subtitle:   body.Subtitle,
			Status:     body.Status,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_create_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, analysisConversationResponse{Conversation: conversation})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (s *Server) handleAnalysisConversations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	conversations, err := s.conversationRepo.ListConversations(r.Context(), store.AnalysisConversationsQuery{
		UserID:  userIDFromRequest(r),
		ChartID: strings.TrimSpace(r.URL.Query().Get("chart_id")),
		Status:  strings.TrimSpace(r.URL.Query().Get("status")),
		Limit:   limitFromRequest(r, 50, 100),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, analysisConversationsResponse{Conversations: conversations})
}

func (s *Server) handleCreateAnalysisRun(w http.ResponseWriter, r *http.Request, record store.ChartRecord) {
	if s.analyzer == nil {
		writeError(w, http.StatusServiceUnavailable, "analysis_unavailable", "analysis analyzer is not configured")
		return
	}
	var body analysisRunRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req := analyzeQueryFromRunRequest(body)
	signature := analysisSignature(record, req.Scope, req.Entity, req.Time, "", req.Question)
	run, err := s.createOrReuseAnalysisRun(r.Context(), record, req, signature)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "analysis_run_create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, analysisRunResponse{Run: run, Queue: s.analysisRunQueueDepth(r.Context())})
}

func (s *Server) handleAnalysisConversationByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/analysis-conversations/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	conversationID := parts[0]
	conversation, ok, err := s.conversationRepo.GetConversation(r.Context(), conversationID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	if !requestCanAccessUser(r, conversation.UserID) {
		writeError(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		messages, err := s.conversationRepo.ListMessages(r.Context(), store.AnalysisMessagesQuery{ConversationID: conversationID, Limit: limitFromRequest(r, 200, 500)})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, analysisConversationResponse{Conversation: conversation, Messages: messages})
		return
	}
	if parts[1] != "messages" {
		writeError(w, http.StatusNotFound, "not_found", "conversation route not found")
		return
	}
	if len(parts) == 2 {
		s.handleAnalysisConversationMessages(w, r, conversationID)
		return
	}
	if len(parts) == 3 {
		s.handleAnalysisConversationMessage(w, r, parts[2])
		return
	}
	writeError(w, http.StatusNotFound, "not_found", "conversation route not found")
}

func (s *Server) handleAnalysisConversationMessages(w http.ResponseWriter, r *http.Request, conversationID string) {
	switch r.Method {
	case http.MethodGet:
		messages, err := s.conversationRepo.ListMessages(r.Context(), store.AnalysisMessagesQuery{ConversationID: conversationID, Limit: limitFromRequest(r, 200, 500)})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "conversation_store_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, analysisMessagesResponse{Messages: messages})
	case http.MethodPost:
		var body analysisMessageRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
			return
		}
		id := strings.TrimSpace(body.ID)
		if id == "" {
			id = newAnalysisMessageID()
		}
		message, err := s.conversationRepo.CreateMessage(r.Context(), store.AnalysisMessageInput{
			ID:             id,
			ConversationID: conversationID,
			RunID:          body.RunID,
			Role:           body.Role,
			Title:          body.Title,
			Markdown:       body.Markdown,
			Status:         body.Status,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "message_create_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, analysisMessageResponse{Message: message})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

func (s *Server) handleAnalysisConversationMessage(w http.ResponseWriter, r *http.Request, messageID string) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var body analysisMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	message, err := s.conversationRepo.UpdateMessage(r.Context(), store.AnalysisMessageUpdateInput{
		ID:       messageID,
		RunID:    body.RunID,
		Title:    body.Title,
		Markdown: body.Markdown,
		Status:   body.Status,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "message_update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, analysisMessageResponse{Message: message})
}

func (s *Server) handleAnalysisRunByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/analysis-runs/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not_found", "analysis run not found")
		return
	}
	runID := parts[0]
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		run, ok, err := s.runRepo.GetAnalysisRun(r.Context(), runID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "analysis_run_store_failed", err.Error())
			return
		}
		if !ok {
			writeError(w, http.StatusNotFound, "not_found", "analysis run not found")
			return
		}
		writeJSON(w, http.StatusOK, analysisRunResponse{Run: run, Queue: s.analysisRunQueueDepth(r.Context())})
		return
	}
	if len(parts) == 2 && parts[1] == "stream" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		s.streamAnalysisRunEvents(w, r, runID, afterSeqFromRequest(r))
		return
	}
	writeError(w, http.StatusNotFound, "not_found", "analysis run route not found")
}

func AnalyzeQueryFromRunRequest(body analysisRunRequest) analyzeQuery {
	scope := strings.TrimSpace(body.Scope)
	question := stripClientEvidenceContext(body.Question)
	routingQuestion := analysisRoutingQuestion(question)
	if scope == "" {
		if question != "" {
			scope = "reading"
		} else {
			scope = "overview"
		}
	}
	entity := strings.TrimSpace(body.Entity)
	if entity == "" {
		entity = "chart"
	}
	topic := strings.TrimSpace(body.Topic)
	if topic == "" {
		topic = inferTopic(routingQuestion, entity)
	}
	t := project.TimeCoord{}
	if body.Time.Year > 0 {
		t.Year = body.Time.Year
	}
	if body.Time.Month > 0 && body.Time.Month <= 12 {
		t.Month = uint8(body.Time.Month)
	}
	if body.Time.Day > 0 && body.Time.Day <= 31 {
		t.Day = uint8(body.Time.Day)
	}
	if body.Time.Hour >= 0 && body.Time.Hour <= 23 {
		t.Hour = uint8(body.Time.Hour)
	}
	if question != "" && topic != "timing" && !questionRequestsTime(strings.ToLower(routingQuestion)) {
		t = project.TimeCoord{}
	}
	return analyzeQuery{
		Scope:              scope,
		Entity:             entity,
		Question:           question,
		Topic:              topic,
		ConversationID:     strings.TrimSpace(body.ConversationID),
		AssistantMessageID: strings.TrimSpace(body.AssistantMessageID),
		Time:               t,
		HasQuestion:        question != "",
	}
}

func analyzeQueryFromRunRequest(body analysisRunRequest) analyzeQuery {
	return AnalyzeQueryFromRunRequest(body)
}

func stripClientEvidenceContext(question string) string {
	clean := strings.TrimSpace(question)
	if clean == "" {
		return ""
	}
	markers := []string{
		"Bối cảnh deterministic từ giao diện:",
		"Boi canh deterministic tu giao dien:",
		"Bằng chứng rút gọn:",
		"Bang chung rut gon:",
	}
	for {
		index := -1
		for _, marker := range markers {
			if found := strings.Index(strings.ToLower(clean), strings.ToLower(marker)); found >= 0 && (index < 0 || found < index) {
				index = found
			}
		}
		if index < 0 {
			return strings.TrimSpace(clean)
		}
		preservedTail := preservedFollowUpTail(clean[index:])
		if preservedTail == "" {
			return strings.TrimSpace(clean[:index])
		}
		clean = strings.TrimSpace(clean[:index]) + "\n\n" + preservedTail
	}
}

func preservedFollowUpTail(value string) string {
	markers := []string{"Câu hỏi mới của người dùng:", "Cau hoi moi cua nguoi dung:", "User question:"}
	index := -1
	for _, marker := range markers {
		if found := strings.Index(strings.ToLower(value), strings.ToLower(marker)); found >= 0 && (index < 0 || found < index) {
			index = found
		}
	}
	if index < 0 {
		return ""
	}
	return strings.TrimSpace(value[index:])
}

func AnalysisRoutingQuestion(question string) string {
	clean := strings.TrimSpace(question)
	if !questionRequestsFollowUp(strings.ToLower(clean)) {
		return clean
	}
	for _, marker := range []string{"Câu hỏi mới của người dùng:", "Cau hoi moi cua nguoi dung:", "User question:"} {
		if index := strings.LastIndex(clean, marker); index >= 0 {
			return strings.TrimSpace(clean[index+len(marker):])
		}
	}
	return clean
}

func analysisRoutingQuestion(question string) string {
	return AnalysisRoutingQuestion(question)
}
