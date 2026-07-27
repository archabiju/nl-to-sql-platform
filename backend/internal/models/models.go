package models

import "time"

type QueryRequest struct {
	Question string `json:"question"`
	Explain  bool   `json:"explain_only"`
	UserID   string `json:"user_id,omitempty"`
	OrgID    string `json:"org_id,omitempty"`
	Async    bool   `json:"async,omitempty"`
	Auth     *AuthUser `json:"-"`
}

type ChartConfig struct {
	Type    string `json:"type"`     // line, bar, table
	Title   string `json:"title"`
	XAxis   string `json:"x_axis,omitempty"`
	YAxis   string `json:"y_axis,omitempty"`
	Summary string `json:"summary,omitempty"`
}

type QueryResponse struct {
	RequestID   string                   `json:"request_id"`
	SQL         string                   `json:"sql"`
	Explanation string                   `json:"explanation,omitempty"`
	Columns     []string                 `json:"columns,omitempty"`
	Rows        []map[string]interface{} `json:"rows,omitempty"`
	RowCount    int                      `json:"row_count"`
	LatencyMS   int64                    `json:"latency_ms"`
	Confidence  float64                  `json:"confidence"`
	RAGChunks   int                      `json:"rag_chunks_used"`
	Chart       *ChartConfig             `json:"chart,omitempty"`
}

type QueryJobResponse struct {
	JobID      string         `json:"job_id"`
	Status     string         `json:"status"` // processing, completed, failed
	Stage      string         `json:"stage,omitempty"`
	Result     *QueryResponse `json:"result,omitempty"`
	Error      string         `json:"error,omitempty"`
	QueryLogID int            `json:"query_log_id,omitempty"`
}

type FeedbackRequest struct {
	QueryLogID int `json:"query_log_id"`
	Score      int `json:"score"`
}

type QueryLog struct {
	ID            int       `json:"id"`
	RequestID     string    `json:"request_id"`
	UserID        string    `json:"user_id"`
	OrgID         string    `json:"org_id"`
	Question      string    `json:"question"`
	GeneratedSQL  string    `json:"generated_sql"`
	Status        string    `json:"status"`
	RowCount      int       `json:"row_count"`
	LatencyMS     int       `json:"latency_ms"`
	LLMTokens     int       `json:"llm_tokens"`
	RAGChunksUsed int       `json:"rag_chunks_used"`
	ErrorMessage  string    `json:"error_message,omitempty"`
	Feedback      *int      `json:"feedback,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type SchemaChunk struct {
	ID         int
	Content    string
	SourceType string
	Metadata   map[string]interface{}
}

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	DB      string `json:"db"`
}

type ErrorResponse struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}
