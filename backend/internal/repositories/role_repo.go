package repositories

import (
	"database/sql"

	"pos-petshop-multitenant/internal/models"
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) GetAll(tenantID string) ([]models.Role, error) {
	rows, err := r.db.Query(`
		SELECT id, tenant_id, name, is_default, created_at, updated_at
		FROM roles WHERE tenant_id = $1 ORDER BY created_at
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.TenantID, &role.Name, &role.IsDefault, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *RoleRepository) GetByID(id, tenantID string) (*models.Role, error) {
	role := &models.Role{}
	err := r.db.QueryRow(`
		SELECT id, tenant_id, name, is_default, created_at, updated_at
		FROM roles WHERE id = $1 AND tenant_id = $2
	`, id, tenantID).Scan(&role.ID, &role.TenantID, &role.Name, &role.IsDefault, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Load permissions
	perms, err := r.GetPermissions(id)
	if err != nil {
		return nil, err
	}
	role.Permissions = perms
	return role, nil
}

func (r *RoleRepository) Create(role *models.Role) error {
	return r.db.QueryRow(`
		INSERT INTO roles (tenant_id, name, is_default) VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`, role.TenantID, role.Name, role.IsDefault).Scan(&role.ID, &role.CreatedAt, &role.UpdatedAt)
}

func (r *RoleRepository) Update(role *models.Role) error {
	_, err := r.db.Exec(`
		UPDATE roles SET name = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 AND tenant_id = $3
	`, role.Name, role.ID, role.TenantID)
	return err
}

func (r *RoleRepository) Delete(id, tenantID string) error {
	// Check if any users are assigned to this role
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users WHERE role_id = $1 AND is_active = true", id).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return sql.ErrNoRows // Use as indicator
	}

	_, err = r.db.Exec("DELETE FROM roles WHERE id = $1 AND tenant_id = $2", id, tenantID)
	return err
}

func (r *RoleRepository) GetPermissions(roleID string) ([]models.RolePermission, error) {
	rows, err := r.db.Query(`
		SELECT rp.id, rp.role_id, rp.permission_id, p.code, rp.branch_id
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = $1
	`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []models.RolePermission
	for rows.Next() {
		var rp models.RolePermission
		if err := rows.Scan(&rp.ID, &rp.RoleID, &rp.PermissionID, &rp.PermissionCode, &rp.BranchID); err != nil {
			return nil, err
		}
		perms = append(perms, rp)
	}
	return perms, nil
}

func (r *RoleRepository) UpdatePermissions(roleID string, perms []models.PermissionAssignment) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	// Remove existing permissions
	_, err = tx.Exec("DELETE FROM role_permissions WHERE role_id = $1", roleID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Insert new permissions
	for _, p := range perms {
		if p.BranchID != nil && *p.BranchID == "" {
			p.BranchID = nil
		}
		_, err = tx.Exec(`
			INSERT INTO role_permissions (role_id, permission_id, branch_id)
			VALUES ($1, $2, $3)
		`, roleID, p.PermissionID, p.BranchID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *RoleRepository) GetAllPermissions() ([]models.Permission, error) {
	rows, err := r.db.Query(`
		SELECT id, code, name, module, description
		FROM permissions ORDER BY module, code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []models.Permission
	for rows.Next() {
		var p models.Permission
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Module, &p.Description); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, nil
}
