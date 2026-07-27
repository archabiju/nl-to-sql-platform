package models

import "time"

type AgentChatRequest struct {
	Message   string `json:"message"`
	SessionID string `json:"session_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
}

type AgentStep struct {
	Step      int                    `json:"step"`
	Type      string                 `json:"type"` // plan, tool, think, respond, error
	Tool      string                 `json:"tool,omitempty"`
	Input     string                 `json:"input,omitempty"`
	Output    string                 `json:"output,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

type AgentMessage struct {
	Role      string    `json:"role"` // user, agent
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

type AgentChatResponse struct {
	SessionID   string                   `json:"session_id"`
	Answer      string                   `json:"answer"`
	Steps       []AgentStep              `json:"steps"`
	SQL         string                   `json:"sql,omitempty"`
	Columns     []string                 `json:"columns,omitempty"`
	Rows        []map[string]interface{} `json:"rows,omitempty"`
	Chart       *ChartConfig             `json:"chart,omitempty"`
	Insights    []string                 `json:"insights,omitempty"`
	FollowUps   []string                 `json:"follow_ups,omitempty"`
	LatencyMS   int64                    `json:"latency_ms"`
	Iterations  int                      `json:"iterations"`
	SelfCorrect bool                     `json:"self_corrected"`
}

type AgentSession struct {
	ID        string
	Messages  []AgentMessage
	Steps     []AgentStep
	CreatedAt time.Time
	UpdatedAt time.Time
}
