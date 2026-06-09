package apihttp

import (
	"net/http"
	"tuvi/internal/apihttp/routes"
	"tuvi/internal/board"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/pattern"
	"tuvi/internal/store"
)

func afterSeqFromRequest(r *http.Request) int64 {
	return routes.AfterSeqFromRequest(r)
}

func analyzeQueryFromRunRequest(body analysisRunRequest) analyzeQuery {
	return routes.AnalyzeQueryFromRunRequest(body)
}

func analysisMode(req analyzeQuery) string {
	return routes.AnalysisMode(req)
}

func analysisPrompt(record store.ChartRecord, req analyzeQuery) string {
	return routes.AnalysisPrompt(record, req)
}

func analysisRoutingQuestion(question string) string {
	return routes.AnalysisRoutingQuestion(question)
}

func questionRequestsTime(question string) bool {
	return routes.QuestionRequestsTime(question)
}

func parseAnalyzeQuery(r *http.Request) (analyzeQuery, error) {
	return routes.ParseAnalyzeQuery(r)
}

func patternMarkdown(match pattern.Match, dto board.DTO, conv convention.Convention) string {
	return routes.PatternMarkdown(match, dto, conv)
}
