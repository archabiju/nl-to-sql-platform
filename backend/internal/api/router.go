package api

import (
	"log/slog"
	"net/http"

	"nl-to-sql-platform/backend/internal/api/handlers"
	"nl-to-sql-platform/backend/internal/api/middleware"
	"nl-to-sql-platform/backend/internal/config"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func NewRouter(cfg config.Config, h *handlers.Handler, ah *handlers.AgentHandler, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.StructuredLogger(logger))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.CORSOrigin, "http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		AllowCredentials: true,
	}))

	r.Get("/health", h.Health)
	r.Handle("/metrics", promhttp.Handler())

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/query", h.Query)
		r.Get("/query/jobs/{jobID}", h.QueryJob)
		r.Get("/history", h.History)
		r.Post("/feedback", h.Feedback)
		r.Get("/metrics/summary", h.Metrics)

		r.Route("/agent", func(r chi.Router) {
			r.Post("/chat", ah.Chat)
			r.Get("/sessions/{sessionID}", ah.Session)
		})
	})

	return otelhttp.NewHandler(r, "nl2sql-http")
}
