package repositories

import (
	"database/sql"

	"pos-petshop-multitenant/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetAll(tenantID string) ([]models.User, error) {
	rows, err := r.db.Query(`
		SELECT u.id, u.tenant_id, u.branch_id, u.role_id, u.username, u.email,
			   u.full_name, u.is_owner, u.is_active, u.created_at, u.updated_at,
			   b.name as branch_name, r.name as role_name
		FROM users u
		JOIN branches b ON b.id = u.branch_id
		JOIN roles r ON r.id = u.role_id
		WHERE u.tenant_id = $1
		ORDER BY u.created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.TenantID, &u.BranchID, &u.RoleID, &u.Username, &u.Email,
			&u.FullName, &u.IsOwner, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
			&u.BranchName, &u.RoleName); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) GetByID(id, tenantID string) (*models.User, error) {
	u := &models.User{}
	err := r.db.QueryRow(`
		SELECT u.id, u.tenant_id, u.branch_id, u.role_id, u.username, u.email,
			   u.full_name, u.is_owner, u.is_active, u.created_at, u.updated_at,
			   b.name as branch_name, r.name as role_name
		FROM users u
		JOIN branches b ON b.id = u.branch_id
		JOIN roles r ON r.id = u.role_id
		WHERE u.id = $1 AND u.tenant_id = $2
	`, id, tenantID).Scan(&u.ID, &u.TenantID, &u.BranchID, &u.RoleID, &u.Username, &u.Email,
		&u.FullName, &u.IsOwner, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		&u.BranchName, &u.RoleName)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) Create(u *models.User) error {
	return r.db.QueryRow(`
		INSERT INTO users (tenant_id, branch_id, role_id, username, email, password_hash, full_name, is_owner)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at, updated_at
	`, u.TenantID, u.BranchID, u.RoleID, u.Username, u.Email, u.PasswordHash, u.FullName, u.IsOwner,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
}

func (r *UserRepository) Update(u *models.User) error {
	if u.PasswordHash != "" {
		_, err := r.db.Exec(`
			UPDATE users SET branch_id = $1, role_id = $2, email = $3, full_name = $4,
			password_hash = $5, updated_at = CURRENT_TIMESTAMP
			WHERE id = $6 AND tenant_id = $7
		`, u.BranchID, u.RoleID, u.Email, u.FullName, u.PasswordHash, u.ID, u.TenantID)
		return err
	}
	_, err := r.db.Exec(`
		UPDATE users SET branch_id = $1, role_id = $2, email = $3, full_name = $4,
		updated_at = CURRENT_TIMESTAMP
		WHERE id = $5 AND tenant_id = $6
	`, u.BranchID, u.RoleID, u.Email, u.FullName, u.ID, u.TenantID)
	return err
}

func (r *UserRepository) Delete(id, tenantID string) error {
	_, err := r.db.Exec(`
		UPDATE users SET is_active = false, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND tenant_id = $2
	`, id, tenantID)
	return err
}
