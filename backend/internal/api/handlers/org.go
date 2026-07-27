package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"nl-to-sql-platform/backend/internal/api/middleware"
	"nl-to-sql-platform/backend/internal/auth"
	"nl-to-sql-platform/backend/internal/config"
	"nl-to-sql-platform/backend/internal/models"
	"nl-to-sql-platform/backend/internal/repository"

	"github.com/go-chi/chi/v5"
)

type OrgHandler struct {
	repo *repository.Repository
	cfg  config.Config
}

func NewOrgHandler(repo *repository.Repository, cfg config.Config) *OrgHandler {
	return &OrgHandler{repo: repo, cfg: cfg}
}

func (h *OrgHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	user, hash, err := h.repo.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err := auth.CheckPassword(hash, req.Password); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	orgName, _ := h.repo.GetOrgName(r.Context(), user.OrgID)
	authUser := models.AuthUser{
		ID:             user.ID,
		OrgID:          user.OrgID,
		DepartmentID:   user.DepartmentID,
		DepartmentName: user.DepartmentName,
		Email:          user.Email,
		FullName:       user.FullName,
		Role:           user.Role,
		OrgName:        orgName,
	}
	token, err := auth.IssueToken(authUser, auth.JWTSecret(h.cfg), 24*time.Hour)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}
	writeJSON(w, http.StatusOK, models.LoginResponse{Token: token, User: authUser})
}

func (h *OrgHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user":        user,
		"permissions": models.PermissionsForRole(user.Role),
	})
}

func (h *OrgHandler) ListDepartments(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	depts, err := h.repo.ListDepartments(r.Context(), user.OrgID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"departments": depts})
}

func (h *OrgHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var deptFilter *int
	if user.Role != models.RoleAdmin && user.DepartmentID != nil {
		deptFilter = user.DepartmentID
	}
	if v := r.URL.Query().Get("department_id"); v != "" && user.Role == models.RoleAdmin {
		if id, err := strconv.Atoi(v); err == nil {
			deptFilter = &id
		}
	}
	users, err := h.repo.ListUsers(r.Context(), user.OrgID, deptFilter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"users": users})
}

func (h *OrgHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	perms := models.PermissionsForRole(actor.Role)
	if !perms.CanAdd {
		writeError(w, http.StatusForbidden, "you do not have permission to add users")
		return
	}
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Email == "" || req.FullName == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email, full_name, and password are required")
		return
	}
	if req.Role == "" {
		req.Role = models.RoleViewer
	}
	if req.Role == models.RoleAdmin && actor.Role != models.RoleAdmin {
		writeError(w, http.StatusForbidden, "only admins can create admin users")
		return
	}
	if actor.Role == models.RoleEditor {
		if actor.DepartmentID == nil || req.DepartmentID != *actor.DepartmentID {
			writeError(w, http.StatusForbidden, "editors can only add users to their own department")
			return
		}
		if req.Role != models.RoleViewer {
			writeError(w, http.StatusForbidden, "editors can only add viewer users")
			return
		}
	}
	deptID := req.DepartmentID
	if actor.Role != models.RoleAdmin && !auth.CanManageUser(actor, &deptID) {
		writeError(w, http.StatusForbidden, "permission denied for this department")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	created, err := h.repo.CreateUser(r.Context(), req, actor.OrgID, hash)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *OrgHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "userID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	target, err := h.repo.GetUserByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if target.OrgID != actor.OrgID {
		writeError(w, http.StatusForbidden, "user not in your organization")
		return
	}
	if !auth.CanDeleteUser(actor, target) {
		writeError(w, http.StatusForbidden, "you cannot delete this user")
		return
	}
	if err := h.repo.DeleteUser(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
