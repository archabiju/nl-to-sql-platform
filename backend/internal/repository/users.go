package repository

import (
	"context"
	"fmt"

	"nl-to-sql-platform/backend/internal/models"
)

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (models.OrgUser, string, error) {
	var u models.OrgUser
	var hash string
	var deptID *int
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.org_id, u.department_id, u.email, u.full_name, u.role, u.is_active, u.created_at,
		       u.password_hash, COALESCE(d.name, '')
		FROM org_users u
		LEFT JOIN departments d ON d.id = u.department_id
		WHERE u.email = $1 AND u.is_active = TRUE`, email).
		Scan(&u.ID, &u.OrgID, &deptID, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.CreatedAt, &hash, &u.DepartmentName)
	if err != nil {
		return u, "", fmt.Errorf("user not found")
	}
	u.DepartmentID = deptID
	return u, hash, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id int) (models.OrgUser, error) {
	var u models.OrgUser
	var deptID *int
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.org_id, u.department_id, u.email, u.full_name, u.role, u.is_active, u.created_at,
		       COALESCE(d.name, '')
		FROM org_users u
		LEFT JOIN departments d ON d.id = u.department_id
		WHERE u.id = $1`, id).
		Scan(&u.ID, &u.OrgID, &deptID, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.CreatedAt, &u.DepartmentName)
	if err != nil {
		return u, fmt.Errorf("user not found")
	}
	u.DepartmentID = deptID
	return u, nil
}

func (r *Repository) ListDepartments(ctx context.Context, orgID int) ([]models.Department, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT d.id, d.org_id, d.name, COALESCE(d.description,''), d.created_at,
		       (SELECT COUNT(*) FROM org_users u WHERE u.department_id = d.id AND u.is_active) AS user_count
		FROM departments d WHERE d.org_id = $1 ORDER BY d.name`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var depts []models.Department
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.ID, &d.OrgID, &d.Name, &d.Description, &d.CreatedAt, &d.UserCount); err != nil {
			return nil, err
		}
		depts = append(depts, d)
	}
	return depts, rows.Err()
}

func (r *Repository) ListUsers(ctx context.Context, orgID int, departmentID *int) ([]models.OrgUser, error) {
	query := `
		SELECT u.id, u.org_id, u.department_id, u.email, u.full_name, u.role, u.is_active, u.created_at,
		       COALESCE(d.name, '')
		FROM org_users u
		LEFT JOIN departments d ON d.id = u.department_id
		WHERE u.org_id = $1 AND u.is_active = TRUE`
	args := []interface{}{orgID}
	if departmentID != nil {
		query += ` AND u.department_id = $2`
		args = append(args, *departmentID)
	}
	query += ` ORDER BY d.name, u.full_name`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.OrgUser
	for rows.Next() {
		var u models.OrgUser
		var deptID *int
		if err := rows.Scan(&u.ID, &u.OrgID, &deptID, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.CreatedAt, &u.DepartmentName); err != nil {
			return nil, err
		}
		u.DepartmentID = deptID
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *Repository) CreateUser(ctx context.Context, req models.CreateUserRequest, orgID int, hash string) (models.OrgUser, error) {
	var u models.OrgUser
	var deptID *int
	if req.DepartmentID > 0 {
		deptID = &req.DepartmentID
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO org_users (org_id, department_id, email, full_name, role, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, org_id, department_id, email, full_name, role, is_active, created_at`,
		orgID, deptID, req.Email, req.FullName, req.Role, hash).
		Scan(&u.ID, &u.OrgID, &deptID, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		return u, fmt.Errorf("create user: %w", err)
	}
	u.DepartmentID = deptID
	return u, nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE org_users SET is_active = FALSE, updated_at = NOW() WHERE id = $1`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (r *Repository) GetOrgName(ctx context.Context, orgID int) (string, error) {
	var name string
	err := r.pool.QueryRow(ctx, `SELECT name FROM organizations WHERE id = $1`, orgID).Scan(&name)
	return name, err
}
