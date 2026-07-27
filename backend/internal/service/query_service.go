package service

import (
	"context"
	"fmt"
	"time"

	"nl-to-sql-platform/backend/internal/charts"
	"nl-to-sql-platform/backend/internal/jobs"
	"nl-to-sql-platform/backend/internal/llm"
	"nl-to-sql-platform/backend/internal/models"
	"nl-to-sql-platform/backend/internal/observability"
	"nl-to-sql-platform/backend/internal/rag"
	"nl-to-sql-platform/backend/internal/repository"
	"nl-to-sql-platform/backend/internal/sqlengine"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
)

type QueryService struct {
	repo      *repository.Repository
	retriever *rag.Retriever
	llm       llm.Client
	validator *sqlengine.Validator
	executor  *sqlengine.Executor
	jobs      *jobs.Store
}

func NewQueryService(
	repo *repository.Repository,
	retriever *rag.Retriever,
	llmClient llm.Client,
	validator *sqlengine.Validator,
	executor *sqlengine.Executor,
	jobStore *jobs.Store,
) *QueryService {
	return &QueryService{
		repo:      repo,
		retriever: retriever,
		llm:       llmClient,
		validator: validator,
		executor:  executor,
		jobs:      jobStore,
	}
}

func (s *QueryService) StartQuery(ctx context.Context, req models.QueryRequest) (string, error) {
	if req.Question == "" {
		return "", fmt.Errorf("question is required")
	}
	jobID := uuid.New().String()
	s.jobs.Create(jobID, req)
	go s.runJob(context.Background(), jobID, req)
	return jobID, nil
}

func (s *QueryService) GetJob(jobID string) (models.QueryJobResponse, error) {
	job, ok := s.jobs.Get(jobID)
	if !ok {
		return models.QueryJobResponse{}, fmt.Errorf("job not found")
	}
	return s.jobs.ToResponse(job), nil
}

func (s *QueryService) ProcessQuery(ctx context.Context, req models.QueryRequest) (models.QueryResponse, int, error) {
	return s.executeQuery(ctx, req, func(stage string) {})
}

func (s *QueryService) runJob(ctx context.Context, jobID string, req models.QueryRequest) {
	setStage := func(stage string) { s.jobs.SetStage(jobID, stage) }

	resp, logID, err := s.executeQuery(ctx, req, setStage)
	if err != nil {
		s.jobs.Fail(jobID, err.Error())
		return
	}
	s.jobs.Complete(jobID, &resp, logID)
}

func (s *QueryService) executeQuery(ctx context.Context, req models.QueryRequest, onStage func(string)) (models.QueryResponse, int, error) {
	start := time.Now()
	requestID := uuid.New().String()
	tracer := observability.GetTracer("query-service")
	ctx, span := tracer.Start(ctx, "ProcessQuery")
	defer span.End()

	userID := req.UserID
	if userID == "" {
		userID = "demo-user"
	}
	orgID := req.OrgID
	if orgID == "" {
		orgID = "demo-org"
	}

	span.SetAttributes(
		attribute.String("request.id", requestID),
		attribute.String("user.id", userID),
	)

	onStage("understanding")
	time.Sleep(300 * time.Millisecond)

	onStage("retrieving_context")
	ragStart := time.Now()
	ctx, ragSpan := tracer.Start(ctx, "rag.retrieve")
	chunks, err := s.retriever.Retrieve(ctx, req.Question, 5)
	ragSpan.End()
	observability.QueryDuration.WithLabelValues("rag").Observe(time.Since(ragStart).Seconds())
	if err != nil {
		s.logFailure(ctx, requestID, req, "", err, time.Since(start), 0)
		return models.QueryResponse{}, 0, fmt.Errorf("rag retrieval: %w", err)
	}
	ragContext := rag.BuildContext(chunks)

	onStage("generating_sql")
	llmStart := time.Now()
	ctx, llmSpan := tracer.Start(ctx, "llm.generate")
	generatedSQL, explanation, tokens, err := s.llm.GenerateSQL(ctx, req.Question, ragContext)
	llmSpan.End()
	observability.QueryDuration.WithLabelValues("llm").Observe(time.Since(llmStart).Seconds())
	observability.LLMTokensTotal.Add(float64(tokens))
	if err != nil {
		s.logFailure(ctx, requestID, req, generatedSQL, err, time.Since(start), len(chunks))
		return models.QueryResponse{}, 0, fmt.Errorf("llm generation: %w", err)
	}

	onStage("validating")
	if err := s.validator.Validate(generatedSQL); err != nil {
		s.logFailure(ctx, requestID, req, generatedSQL, err, time.Since(start), len(chunks))
		return models.QueryResponse{}, 0, fmt.Errorf("sql validation: %w", err)
	}

	resp := models.QueryResponse{
		RequestID:   requestID,
		SQL:         generatedSQL,
		Explanation: explanation,
		LatencyMS:   time.Since(start).Milliseconds(),
		Confidence:  confidenceScore(len(chunks)),
		RAGChunks:   len(chunks),
	}

	if req.Explain {
		logID, _ := s.logSuccess(ctx, requestID, req, generatedSQL, resp, tokens, len(chunks))
		onStage("done")
		return resp, logID, nil
	}

	onStage("executing")
	sqlStart := time.Now()
	ctx, sqlSpan := tracer.Start(ctx, "sql.execute")
	columns, rows, err := s.executor.Execute(ctx, generatedSQL)
	sqlSpan.End()
	observability.QueryDuration.WithLabelValues("sql").Observe(time.Since(sqlStart).Seconds())
	if err != nil {
		s.logFailure(ctx, requestID, req, generatedSQL, err, time.Since(start), len(chunks))
		return models.QueryResponse{}, 0, fmt.Errorf("sql execution: %w", err)
	}

	onStage("building_chart")
	resp.Columns = columns
	resp.Rows = rows
	resp.RowCount = len(rows)
	resp.LatencyMS = time.Since(start).Milliseconds()
	resp.Chart = charts.Analyze(req.Question, columns, rows)

	logID, _ := s.logSuccess(ctx, requestID, req, generatedSQL, resp, tokens, len(chunks))
	observability.QueriesTotal.WithLabelValues("success").Inc()
	onStage("done")
	return resp, logID, nil
}

func (s *QueryService) ListHistory(ctx context.Context, limit int, user models.AuthUser) ([]models.QueryLog, error) {
	var deptFilter *int
	if user.Role != models.RoleAdmin {
		deptFilter = user.DepartmentID
	}
	orgID := fmt.Sprintf("%d", user.OrgID)
	return s.repo.ListQueryLogs(ctx, limit, deptFilter, orgID)
}

func (s *QueryService) SubmitFeedback(ctx context.Context, queryLogID, score int) error {
	return s.repo.UpdateFeedback(ctx, queryLogID, score)
}

func (s *QueryService) MetricsSummary(ctx context.Context) (map[string]interface{}, error) {
	return s.repo.GetMetricsSummary(ctx)
}

func (s *QueryService) logSuccess(ctx context.Context, requestID string, req models.QueryRequest, sql string, resp models.QueryResponse, tokens, ragChunks int) (int, error) {
	userID, orgID, deptID := authDefaults(req)
	return s.repo.InsertQueryLog(ctx, models.QueryLog{
		RequestID:     requestID,
		UserID:        userID,
		OrgID:         orgID,
		Question:      req.Question,
		GeneratedSQL:  sql,
		Status:        "success",
		RowCount:      resp.RowCount,
		LatencyMS:     int(resp.LatencyMS),
		LLMTokens:     tokens,
		RAGChunksUsed: ragChunks,
	}, deptID)
}

func (s *QueryService) logFailure(ctx context.Context, requestID string, req models.QueryRequest, sql string, err error, elapsed time.Duration, ragChunks int) {
	userID, orgID, deptID := authDefaults(req)
	observability.QueriesTotal.WithLabelValues("error").Inc()
	_, _ = s.repo.InsertQueryLog(ctx, models.QueryLog{
		RequestID:     requestID,
		UserID:        userID,
		OrgID:         orgID,
		Question:      req.Question,
		GeneratedSQL:  sql,
		Status:        "error",
		LatencyMS:     int(elapsed.Milliseconds()),
		RAGChunksUsed: ragChunks,
		ErrorMessage:  err.Error(),
	}, deptID)
}

func authDefaults(req models.QueryRequest) (userID, orgID string, deptID *int) {
	if req.Auth != nil {
		return fmt.Sprintf("%d", req.Auth.ID), fmt.Sprintf("%d", req.Auth.OrgID), req.Auth.DepartmentID
	}
	userID = req.UserID
	if userID == "" {
		userID = "demo-user"
	}
	orgID = req.OrgID
	if orgID == "" {
		orgID = "demo-org"
	}
	return userID, orgID, nil
}

func defaults(req models.QueryRequest) (string, string) {
	u, o, _ := authDefaults(req)
	return u, o
}

func confidenceScore(chunks int) float64 {
	if chunks >= 4 {
		return 0.92
	}
	if chunks >= 2 {
		return 0.78
	}
	return 0.55
}
