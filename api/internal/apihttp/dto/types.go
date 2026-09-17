package dto

import (
	"tuvi/internal/board"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

// ChartRequest is the POST /v1/charts request body. calendar is "solar" or
// "lunar"; birth_date_solar is accepted for compatibility with the old API.
type ChartRequest struct {
	Calendar         string `json:"calendar"`
	Day              int    `json:"day"`
	Month            int    `json:"month"`
	Year             int    `json:"year"`
	Hour             int    `json:"hour"`
	Minute           int    `json:"minute"`
	Male             bool   `json:"male"`
	LeapMonth        bool   `json:"leap_month"`
	BirthDateIsSolar *bool  `json:"birth_date_solar,omitempty"`
}

// ChartResponse returns the stable chart id plus the board payload.
type ChartResponse struct {
	ID    string    `json:"id"`
	Board board.DTO `json:"board"`
}

// ChartSummary is used by GET /v1/charts.
type ChartSummary struct {
	ID     string          `json:"id"`
	Center board.CenterDTO `json:"center"`
}

// ListChartsResponse is the GET /v1/charts response.
type ListChartsResponse struct {
	Charts     []ChartSummary `json:"charts"`
	NextCursor string         `json:"next_cursor,omitempty"`
}

// PalaceResponse is the GET /v1/charts/{id}/palace/{role} response.
type PalaceResponse struct {
	ID     string        `json:"id"`
	Palace board.CellDTO `json:"palace"`
}

// GraphResponse is the GET /v1/charts/{id}/graph response.
type GraphResponse struct {
	ID    string         `json:"id"`
	Graph board.GraphDTO `json:"graph"`
}

// AnalysisResponse is the GET /v1/charts/{id}/analysis response.
type AnalysisResponse struct {
	ID       string                  `json:"id"`
	Sections []store.AnalysisSection `json:"sections"`
}

type AnalyzeQuery struct {
	Scope              string
	Entity             string
	Question           string
	Topic              string
	ConversationID     string
	AssistantMessageID string
	Time               project.TimeCoord
	HasQuestion        bool
}

type AnalysisRunRequest struct {
	Scope              string `json:"scope"`
	Entity             string `json:"entity"`
	Question           string `json:"question"`
	Topic              string `json:"topic"`
	ConversationID     string `json:"conversation_id"`
	AssistantMessageID string `json:"assistant_message_id"`
	Time               struct {
		Year  int `json:"year"`
		Month int `json:"month"`
		Day   int `json:"day"`
		Hour  int `json:"hour"`
	} `json:"time"`
}

type AnalysisRunResponse struct {
	Run   store.AnalysisRun            `json:"run"`
	Queue *store.AnalysisRunQueueDepth `json:"queue,omitempty"`
}

type AnalysisRunEventsResponse struct {
	Run     store.AnalysisRun            `json:"run"`
	Events  []store.AnalysisRunEvent     `json:"events"`
	NextSeq int64                        `json:"next_seq"`
	HasMore bool                         `json:"has_more"`
	Queue   *store.AnalysisRunQueueDepth `json:"queue,omitempty"`
}

type AnalysisConversationsResponse struct {
	Conversations []store.AnalysisConversation `json:"conversations"`
}

type AnalysisConversationResponse struct {
	Conversation store.AnalysisConversation `json:"conversation"`
	Messages     []store.AnalysisMessage    `json:"messages,omitempty"`
}

type AnalysisConversationRequest struct {
	ID         string `json:"id"`
	EntityAddr string `json:"entity_addr"`
	Target     string `json:"target"`
	Title      string `json:"title"`
	Subtitle   string `json:"subtitle"`
	Status     string `json:"status"`
}

type AnalysisMessagesResponse struct {
	Messages []store.AnalysisMessage `json:"messages"`
}

type AnalysisMessageResponse struct {
	Message store.AnalysisMessage `json:"message"`
}

type AnalysisMessageRequest struct {
	ID       string `json:"id"`
	RunID    string `json:"run_id"`
	Role     string `json:"role"`
	Title    string `json:"title"`
	Markdown string `json:"markdown"`
	Status   string `json:"status"`
}

// ErrorResponse is the stable error envelope for API clients.
type ErrorResponse struct {
	Error APIError `json:"error"`
}

// APIError describes a JSON API error.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
