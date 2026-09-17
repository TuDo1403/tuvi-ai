package store

import "time"

const (
	AnalysisConversationActive   = "active"
	AnalysisConversationArchived = "archived"

	AnalysisMessageRoleUser      = "user"
	AnalysisMessageRoleAssistant = "assistant"

	AnalysisMessagePending = "pending"
	AnalysisMessageFinal   = "final"
	AnalysisMessageError   = "error"
)

// AnalysisConversation is one persisted workspace thread for a chart.
type AnalysisConversation struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	ChartID    string    `json:"chart_id"`
	EntityAddr string    `json:"entity_addr"`
	Target     string    `json:"target"`
	Title      string    `json:"title"`
	Subtitle   string    `json:"subtitle"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// AnalysisConversationInput is the write shape for a persisted conversation.
type AnalysisConversationInput struct {
	ID         string
	UserID     string
	ChartID    string
	EntityAddr string
	Target     string
	Title      string
	Subtitle   string
	Status     string
}

// AnalysisConversationsQuery returns recent conversations for a user and, optionally, a chart.
type AnalysisConversationsQuery struct {
	UserID  string
	ChartID string
	Status  string
	Limit   int
}

// AnalysisMessage is one ordered turn in a persisted conversation.
type AnalysisMessage struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	RunID          string    `json:"run_id"`
	Role           string    `json:"role"`
	Title          string    `json:"title"`
	Markdown       string    `json:"markdown"`
	Status         string    `json:"status"`
	Seq            int64     `json:"seq"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AnalysisMessageInput is the write shape for a new conversation message.
type AnalysisMessageInput struct {
	ID             string
	ConversationID string
	RunID          string
	Role           string
	Title          string
	Markdown       string
	Status         string
}

// AnalysisMessageUpdateInput updates mutable fields for one message.
type AnalysisMessageUpdateInput struct {
	ID       string
	RunID    string
	Title    string
	Markdown string
	Status   string
}

// AnalysisMessagesQuery returns ordered messages for a conversation.
type AnalysisMessagesQuery struct {
	ConversationID string
	Limit          int
}
