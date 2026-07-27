package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"nl-to-sql-platform/backend/internal/agent"
	"nl-to-sql-platform/backend/internal/api"
	"nl-to-sql-platform/backend/internal/api/handlers"
	"nl-to-sql-platform/backend/internal/config"
	"nl-to-sql-platform/backend/internal/jobs"
	"nl-to-sql-platform/backend/internal/llm"
	"nl-to-sql-platform/backend/internal/observability"
	"nl-to-sql-platform/backend/internal/rag"
	"nl-to-sql-platform/backend/internal/repository"
	"nl-to-sql-platform/backend/internal/service"
	"nl-to-sql-platform/backend/internal/sqlengine"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()
	logger := observability.NewLogger()
	slog.SetDefault(logger)

	ctx := context.Background()

	shutdownTracer, err := observability.InitTracer(ctx, cfg.ServiceName, cfg.OTelEndpoint)
	if err != nil {
		logger.Warn("otel tracer init failed, continuing without tracing", "error", err)
		shutdownTracer = func(context.Context) error { return nil }
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	for i := 0; i < 30; i++ {
		if err := pool.Ping(ctx); err == nil {
			break
		}
		logger.Info("waiting for database...", "attempt", i+1)
		time.Sleep(time.Second)
	}

	repo := repository.New(pool)
	retriever := rag.NewRetriever(repo)
	llmClient := llm.NewClient(cfg.OpenAIKey, cfg.OpenAIModel, cfg.OpenAIBase)
	validator := sqlengine.NewValidator()
	executor := sqlengine.NewExecutor(pool, cfg.MaxRows())
	jobStore := jobs.NewStore()
	agentSessions := agent.NewSessionStore()
	querySvc := service.NewQueryService(repo, retriever, llmClient, validator, executor, jobStore)
	agentOrch := agent.NewOrchestrator(retriever, llmClient, validator, executor, agentSessions)
	h := handlers.New(querySvc, repo)
	ah := handlers.NewAgentHandler(agentOrch)
	oh := handlers.NewOrgHandler(repo, cfg)

	router := api.NewRouter(cfg, h, ah, oh, logger)
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server starting",
			"port", cfg.Port,
			"llm_mode", llmMode(cfg.OpenAIKey),
		)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}
	if err := shutdownTracer(shutdownCtx); err != nil {
		logger.Error("tracer shutdown error", "error", err)
	}
	logger.Info("shutdown complete")
}

func llmMode(apiKey string) string {
	if apiKey == "" {
		return "mock (set OPENAI_API_KEY for real LLM)"
	}
	return "openai"
}
