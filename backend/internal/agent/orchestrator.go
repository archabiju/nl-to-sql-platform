package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"nl-to-sql-platform/backend/internal/charts"
	"nl-to-sql-platform/backend/internal/llm"
	"nl-to-sql-platform/backend/internal/models"
	"nl-to-sql-platform/backend/internal/observability"
	"nl-to-sql-platform/backend/internal/rag"
	"nl-to-sql-platform/backend/internal/sqlengine"

	"github.com/google/uuid"
)

const maxAgentIterations = 8

type Orchestrator struct {
	retriever *rag.Retriever
	llm       llm.Client
	validator *sqlengine.Validator
	executor  *sqlengine.Executor
	sessions  *SessionStore
}

func NewOrchestrator(
	retriever *rag.Retriever,
	llmClient llm.Client,
	validator *sqlengine.Validator,
	executor *sqlengine.Executor,
	sessions *SessionStore,
) *Orchestrator {
	return &Orchestrator{
		retriever: retriever,
		llm:       llmClient,
		validator: validator,
		executor:  executor,
		sessions:  sessions,
	}
}

func (o *Orchestrator) Chat(ctx context.Context, req models.AgentChatRequest) (models.AgentChatResponse, error) {
	start := time.Now()
	tracer := observability.GetTracer("agent-orchestrator")
	ctx, span := tracer.Start(ctx, "AgentChat")
	defer span.End()

	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = uuid.New().String()
	}
	sess := o.sessions.GetOrCreate(sessionID)

	o.sessions.AppendMessage(sessionID, models.AgentMessage{
		Role:      "user",
		Content:   req.Message,
		Timestamp: time.Now(),
	})

	var steps []models.AgentStep
	stepNum := len(sess.Steps) + 1
	addStep := func(stepType, tool, input, output string, meta map[string]interface{}) {
		steps = append(steps, models.AgentStep{
			Step:      stepNum,
			Type:      stepType,
			Tool:      tool,
			Input:     input,
			Output:    output,
			Metadata:  meta,
			Timestamp: time.Now(),
		})
		stepNum++
	}

	// --- Agent Step 1: PLAN ---
	plan := PlanSteps(req.Message)
	addStep("plan", "planner", req.Message, plan, nil)

	// Build context from conversation history
	contextMsg := buildConversationContext(o.sessions.RecentContext(sessionID, 6))
	enrichedQuestion := req.Message
	if contextMsg != "" {
		enrichedQuestion = contextMsg + "\nCurrent question: " + req.Message
	}

	// --- Agent Step 2: TOOL search_knowledge ---
	addStep("think", "", "", "Searching schema, glossary, and golden SQL examples...", nil)
	chunks, err := o.retriever.Retrieve(ctx, req.Message, 5)
	if err != nil {
		addStep("error", "search_knowledge", req.Message, err.Error(), nil)
		return o.failResponse(sessionID, steps, err, start)
	}
	ragContext := rag.BuildContext(chunks)
	addStep("tool", "search_knowledge", req.Message,
		fmt.Sprintf("Retrieved %d relevant chunks (schema, glossary, examples)", len(chunks)),
		map[string]interface{}{"chunks": len(chunks)},
	)

	// --- Agent Step 3: TOOL generate_sql ---
	addStep("think", "", "", "Generating SQL using LLM with retrieved context...", nil)
	generatedSQL, explanation, tokens, err := o.llm.GenerateSQL(ctx, enrichedQuestion, ragContext)
	if err != nil {
		addStep("error", "generate_sql", enrichedQuestion, err.Error(), nil)
		return o.failResponse(sessionID, steps, err, start)
	}
	addStep("tool", "generate_sql", enrichedQuestion, generatedSQL,
		map[string]interface{}{"explanation": explanation, "tokens": tokens},
	)

	// --- Agent Step 4: TOOL validate_sql (with self-correction loop) ---
	selfCorrected := false
	currentSQL := generatedSQL
	var columns []string
	var rows []map[string]interface{}

	for attempt := 0; attempt < maxAgentIterations; attempt++ {
		addStep("tool", "validate_sql", currentSQL, "Checking SELECT-only, no destructive operations...", nil)
		if err := o.validator.Validate(currentSQL); err != nil {
			addStep("error", "validate_sql", currentSQL, err.Error(), nil)
			if ShouldRetry(err.Error(), attempt) {
				currentSQL = FixSQL(currentSQL, err.Error())
				selfCorrected = true
				addStep("think", "", "", "Validation failed — self-correcting SQL and retrying...", nil)
				continue
			}
			return o.failResponse(sessionID, steps, err, start)
		}

		// --- Agent Step 5: TOOL execute_sql ---
		addStep("tool", "execute_sql", currentSQL, "Running query against database...", nil)
		cols, data, execErr := o.executor.Execute(ctx, currentSQL)
		if execErr != nil {
			addStep("error", "execute_sql", currentSQL, execErr.Error(), nil)
			if ShouldRetry(execErr.Error(), attempt) {
				currentSQL = FixSQL(currentSQL, execErr.Error())
				selfCorrected = true
				addStep("think", "", "", "Query failed — agent is self-correcting and retrying...", nil)
				continue
			}
			return o.failResponse(sessionID, steps, execErr, start)
		}
		columns, rows = cols, data
		addStep("tool", "execute_sql", currentSQL,
			fmt.Sprintf("Success — %d rows returned", len(rows)),
			map[string]interface{}{"row_count": len(rows)},
		)
		break
	}

	// --- Agent Step 6: TOOL analyze_results ---
	addStep("think", "", "", "Analyzing data patterns and generating insights...", nil)
	insights := GenerateInsights(req.Message, columns, rows)
	chart := charts.Analyze(req.Message, columns, rows)
	followUps := SuggestFollowUps(req.Message, columns, rows)

	for _, insight := range insights {
		addStep("tool", "analyze_results", req.Message, insight, nil)
	}

	answer := BuildAnswer(req.Message, insights, len(rows), selfCorrected)

	// --- Agent Step 7: RESPOND ---
	addStep("respond", "agent", req.Message, answer, map[string]interface{}{
		"insights":   len(insights),
		"follow_ups": len(followUps),
	})

	o.sessions.AppendSteps(sessionID, steps)
	o.sessions.AppendMessage(sessionID, models.AgentMessage{
		Role:      "agent",
		Content:   answer,
		Timestamp: time.Now(),
	})

	observability.QueriesTotal.WithLabelValues("agent_success").Inc()

	return models.AgentChatResponse{
		SessionID:   sessionID,
		Answer:      answer,
		Steps:       steps,
		SQL:         currentSQL,
		Columns:     columns,
		Rows:        rows,
		Chart:       chart,
		Insights:    insights,
		FollowUps:   followUps,
		LatencyMS:   time.Since(start).Milliseconds(),
		Iterations:  len(steps),
		SelfCorrect: selfCorrected,
	}, nil
}

func (o *Orchestrator) GetSession(sessionID string) (models.AgentSession, error) {
	sess, ok := o.sessions.Get(sessionID)
	if !ok {
		return models.AgentSession{}, fmt.Errorf("session not found")
	}
	return *sess, nil
}

func (o *Orchestrator) failResponse(sessionID string, steps []models.AgentStep, err error, start time.Time) (models.AgentChatResponse, error) {
	o.sessions.AppendSteps(sessionID, steps)
	observability.QueriesTotal.WithLabelValues("agent_error").Inc()
	return models.AgentChatResponse{
		SessionID:  sessionID,
		Answer:     "I encountered an error while processing your request: " + err.Error(),
		Steps:      steps,
		LatencyMS:  time.Since(start).Milliseconds(),
		Iterations: len(steps),
	}, fmt.Errorf("%w", err)
}

func buildConversationContext(msgs []models.AgentMessage) string {
	if len(msgs) <= 1 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Previous conversation:\n")
	for _, m := range msgs[:len(msgs)-1] {
		b.WriteString(fmt.Sprintf("- %s: %s\n", m.Role, truncate(m.Content, 100)))
	}
	return b.String()
}
