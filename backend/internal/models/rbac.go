package models

import "time"

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleEditor Role = "editor"
	RoleViewer Role = "viewer"
)

type Organization struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Department struct {
	ID          int       `json:"id"`
	OrgID       int       `json:"org_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	UserCount   int       `json:"user_count,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type OrgUser struct {
	ID             int        `json:"id"`
	OrgID          int        `json:"org_id"`
	DepartmentID   *int       `json:"department_id,omitempty"`
	DepartmentName string     `json:"department_name,omitempty"`
	Email          string     `json:"email"`
	FullName       string     `json:"full_name"`
	Role           Role       `json:"role"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
}

type AuthUser struct {
	ID             int    `json:"id"`
	OrgID          int    `json:"org_id"`
	DepartmentID   *int   `json:"department_id,omitempty"`
	DepartmentName string `json:"department_name,omitempty"`
	Email          string `json:"email"`
	FullName       string `json:"full_name"`
	Role           Role   `json:"role"`
	OrgName        string `json:"org_name,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string   `json:"token"`
	User  AuthUser `json:"user"`
}

type CreateUserRequest struct {
	Email        string `json:"email"`
	FullName     string `json:"full_name"`
	Password     string `json:"password"`
	Role         Role   `json:"role"`
	DepartmentID int    `json:"department_id"`
}

type Permissions struct {
	CanView   bool `json:"can_view"`
	CanAdd    bool `json:"can_add"`
	CanDelete bool `json:"can_delete"`
	CanQuery  bool `json:"can_query"`
}

func PermissionsForRole(role Role) Permissions {
	switch role {
	case RoleAdmin:
		return Permissions{CanView: true, CanAdd: true, CanDelete: true, CanQuery: true}
	case RoleEditor:
		return Permissions{CanView: true, CanAdd: true, CanDelete: false, CanQuery: true}
	case RoleViewer:
		return Permissions{CanView: true, CanAdd: false, CanDelete: false, CanQuery: false}
	default:
		return Permissions{}
	}
}
