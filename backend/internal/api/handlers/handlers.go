package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"nl-to-sql-platform/backend/internal/api/middleware"
	"nl-to-sql-platform/backend/internal/models"
	"nl-to-sql-platform/backend/internal/repository"
	"nl-to-sql-platform/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc  *service.QueryService
	repo *repository.Repository
}

func New(svc *service.QueryService, repo *repository.Repository) *Handler {
	return &Handler{svc: svc, repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, models.ErrorResponse{Error: msg})
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	if err := h.repo.Ping(r.Context()); err != nil {
		dbStatus = "down"
	}
	status := "ok"
	code := http.StatusOK
	if dbStatus != "ok" {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, models.HealthResponse{
		Status:  status,
		Service: "nl2sql-backend",
		DB:      dbStatus,
	})
}

func (h *Handler) Query(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())

	var req models.QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Auth = &user

	if req.Async || !req.Explain {
		jobID, err := h.svc.StartQuery(r.Context(), req)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, models.QueryJobResponse{
			JobID:  jobID,
			Status: "processing",
			Stage:  "starting",
		})
		return
	}

	resp, logID, err := h.svc.ProcessQuery(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	type queryResult struct {
		models.QueryResponse
		QueryLogID int `json:"query_log_id,omitempty"`
	}
	writeJSON(w, http.StatusOK, queryResult{QueryResponse: resp, QueryLogID: logID})
}

func (h *Handler) QueryJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	resp, err := h.svc.GetJob(jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	status := http.StatusOK
	if resp.Status == "processing" {
		status = http.StatusAccepted
	}
	writeJSON(w, status, resp)
}

func (h *Handler) History(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	logs, err := h.svc.ListHistory(r.Context(), limit, user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"history": logs})
}

func (h *Handler) Feedback(w http.ResponseWriter, r *http.Request) {
	var req models.FeedbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.QueryLogID == 0 {
		writeError(w, http.StatusBadRequest, "query_log_id is required")
		return
	}
	if err := h.svc.SubmitFeedback(r.Context(), req.QueryLogID, req.Score); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Metrics(w http.ResponseWriter, r *http.Request) {
	summary, err := h.svc.MetricsSummary(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
