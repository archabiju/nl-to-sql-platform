package middleware

import (
	"context"
	"net/http"
	"strings"

	"nl-to-sql-platform/backend/internal/auth"
	"nl-to-sql-platform/backend/internal/config"
	"nl-to-sql-platform/backend/internal/models"
)

type ctxKeyAuth struct{}

func RequireAuth(cfg config.Config) func(http.Handler) http.Handler {
	secret := auth.JWTSecret(cfg)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
				return
			}
			token := strings.TrimPrefix(header, "Bearer ")
			claims, err := auth.ParseToken(token, secret)
			if err != nil {
				http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
				return
			}
			user := auth.ClaimsToAuthUser(claims)
			ctx := context.WithValue(r.Context(), ctxKeyAuth{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequirePermission(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
				return
			}
			perms := models.PermissionsForRole(user.Role)
			allowed := false
			switch perm {
			case "view":
				allowed = perms.CanView
			case "add":
				allowed = perms.CanAdd
			case "delete":
				allowed = perms.CanDelete
			case "query":
				allowed = perms.CanQuery
			}
			if !allowed {
				http.Error(w, `{"error":"permission denied"}`, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func UserFromContext(ctx context.Context) (models.AuthUser, bool) {
	user, ok := ctx.Value(ctxKeyAuth{}).(models.AuthUser)
	return user, ok
}
