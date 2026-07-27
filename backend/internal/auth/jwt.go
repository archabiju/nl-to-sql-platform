package auth

import (
	"errors"
	"fmt"
	"time"

	"nl-to-sql-platform/backend/internal/config"
	"nl-to-sql-platform/backend/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID         int          `json:"user_id"`
	OrgID          int          `json:"org_id"`
	DepartmentID   *int         `json:"department_id,omitempty"`
	DepartmentName string       `json:"department_name,omitempty"`
	Email          string       `json:"email"`
	FullName       string       `json:"full_name"`
	Role           models.Role  `json:"role"`
	jwt.RegisteredClaims
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func IssueToken(user models.AuthUser, secret string, ttl time.Duration) (string, error) {
	claims := Claims{
		UserID:         user.ID,
		OrgID:          user.OrgID,
		DepartmentID:   user.DepartmentID,
		DepartmentName: user.DepartmentName,
		Email:          user.Email,
		FullName:       user.FullName,
		Role:           user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   fmt.Sprintf("%d", user.ID),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParseToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func ClaimsToAuthUser(c *Claims) models.AuthUser {
	return models.AuthUser{
		ID:             c.UserID,
		OrgID:          c.OrgID,
		DepartmentID:   c.DepartmentID,
		DepartmentName: c.DepartmentName,
		Email:          c.Email,
		FullName:       c.FullName,
		Role:           c.Role,
	}
}

func JWTSecret(cfg config.Config) string {
	if cfg.JWTSecret != "" {
		return cfg.JWTSecret
	}
	return "insight-sql-dev-secret-change-in-production"
}

func CanManageUser(actor models.AuthUser, targetDeptID *int) bool {
	perms := models.PermissionsForRole(actor.Role)
	if actor.Role == models.RoleAdmin {
		return perms.CanAdd || perms.CanDelete
	}
	if actor.Role == models.RoleEditor {
		if actor.DepartmentID == nil || targetDeptID == nil {
			return false
		}
		return *actor.DepartmentID == *targetDeptID
	}
	return false
}

func CanDeleteUser(actor models.AuthUser, target models.OrgUser) bool {
	if actor.ID == target.ID {
		return false
	}
	if actor.Role != models.RoleAdmin {
		return false
	}
	return actor.OrgID == target.OrgID
}
