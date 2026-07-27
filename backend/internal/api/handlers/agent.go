package handlers

import (
	"encoding/json"
	"net/http"

	"nl-to-sql-platform/backend/internal/agent"
	"nl-to-sql-platform/backend/internal/models"

	"github.com/go-chi/chi/v5"
)

type AgentHandler struct {
	agent *agent.Orchestrator
}

func NewAgentHandler(a *agent.Orchestrator) *AgentHandler {
	return &AgentHandler{agent: a}
}

func (h *AgentHandler) Chat(w http.ResponseWriter, r *http.Request) {
	var req models.AgentChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}

	resp, err := h.agent.Chat(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, resp)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *AgentHandler) Session(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	sess, err := h.agent.GetSession(sessionID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sess)
}
