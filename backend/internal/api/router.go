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

func NewRouter(cfg config.Config, h *handlers.Handler, ah *handlers.AgentHandler, oh *handlers.OrgHandler, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.StructuredLogger(logger))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.CORSOrigin, "http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		AllowCredentials: true,
	}))

	r.Get("/health", h.Health)
	r.Handle("/metrics", promhttp.Handler())

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", oh.Login)

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(cfg))

			r.Get("/auth/me", oh.Me)
			r.Get("/departments", oh.ListDepartments)
			r.Get("/users", oh.ListUsers)
			r.With(middleware.RequirePermission("add")).Post("/users", oh.CreateUser)
			r.With(middleware.RequirePermission("delete")).Delete("/users/{userID}", oh.DeleteUser)

			r.With(middleware.RequirePermission("query")).Post("/query", h.Query)
			r.With(middleware.RequirePermission("query")).Get("/query/jobs/{jobID}", h.QueryJob)
			r.With(middleware.RequirePermission("view")).Get("/history", h.History)
			r.With(middleware.RequirePermission("query")).Post("/feedback", h.Feedback)
			r.With(middleware.RequirePermission("view")).Get("/metrics/summary", h.Metrics)

			r.Route("/agent", func(r chi.Router) {
				r.With(middleware.RequirePermission("query")).Post("/chat", ah.Chat)
				r.With(middleware.RequirePermission("view")).Get("/sessions/{sessionID}", ah.Session)
			})
		})
	})

	return otelhttp.NewHandler(r, "nl2sql-http")
}
