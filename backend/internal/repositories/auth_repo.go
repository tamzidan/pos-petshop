package repositories

import (
	"database/sql"
	"fmt"

	"pos-petshop-multitenant/internal/models"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateTenant(tenant *models.Tenant) error {
	return r.db.QueryRow(
		`INSERT INTO tenants (name, email, phone) VALUES ($1, $2, $3) RETURNING id, created_at, updated_at`,
		tenant.Name, tenant.Email, tenant.Phone,
	).Scan(&tenant.ID, &tenant.CreatedAt, &tenant.UpdatedAt)
}

func (r *AuthRepository) CreateBranch(branch *models.Branch) error {
	return r.db.QueryRow(
		`INSERT INTO branches (tenant_id, name, address, phone) VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		branch.TenantID, branch.Name, branch.Address, branch.Phone,
	).Scan(&branch.ID, &branch.CreatedAt)
}

func (r *AuthRepository) CreateRole(role *models.Role) error {
	return r.db.QueryRow(
		`INSERT INTO roles (tenant_id, name, is_default) VALUES ($1, $2, $3) RETURNING id, created_at`,
		role.TenantID, role.Name, role.IsDefault,
	).Scan(&role.ID, &role.CreatedAt)
}

func (r *AuthRepository) AssignAllPermissionsToRole(roleID string) error {
	_, err := r.db.Exec(`
		INSERT INTO role_permissions (role_id, permission_id, branch_id)
		SELECT $1, id, NULL FROM permissions
	`, roleID)
	return err
}

func (r *AuthRepository) AssignDefaultCashierPermissions(roleID string) error {
	cashierPermissions := []string{
		"transaction.create", "transaction.view",
		"product.view", "inventory.view",
		"report.sales",
	}
	for _, code := range cashierPermissions {
		_, err := r.db.Exec(`
			INSERT INTO role_permissions (role_id, permission_id, branch_id)
			SELECT $1, id, NULL FROM permissions WHERE code = $2
		`, roleID, code)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *AuthRepository) CreateUser(user *models.User) error {
	return r.db.QueryRow(
		`INSERT INTO users (tenant_id, branch_id, role_id, username, email, password_hash, full_name, is_owner)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`,
		user.TenantID, user.BranchID, user.RoleID, user.Username, user.Email, user.PasswordHash, user.FullName, user.IsOwner,
	).Scan(&user.ID, &user.CreatedAt)
}

func (r *AuthRepository) GetUserByUsername(username string) (*models.User, error) {
	user := &models.User{}
	err := r.db.QueryRow(`
		SELECT u.id, u.tenant_id, u.branch_id, u.role_id, u.username, u.email,
			   u.password_hash, u.full_name, u.is_owner, u.is_active, u.created_at,
			   b.name as branch_name, r.name as role_name
		FROM users u
		JOIN branches b ON b.id = u.branch_id
		JOIN roles r ON r.id = u.role_id
		WHERE u.username = $1 AND u.is_active = true
	`, username).Scan(
		&user.ID, &user.TenantID, &user.BranchID, &user.RoleID,
		&user.Username, &user.Email, &user.PasswordHash, &user.FullName,
		&user.IsOwner, &user.IsActive, &user.CreatedAt,
		&user.BranchName, &user.RoleName,
	)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	return user, nil
}

func (r *AuthRepository) GetUserPermissions(roleID string) ([]models.RolePermission, error) {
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

func (r *AuthRepository) GetUserByID(id string) (*models.User, error) {
	user := &models.User{}
	err := r.db.QueryRow(`
		SELECT u.id, u.tenant_id, u.branch_id, u.role_id, u.username, u.email,
			   u.password_hash, u.full_name, u.is_owner, u.is_active, u.created_at,
			   b.name as branch_name, r.name as role_name
		FROM users u
		JOIN branches b ON b.id = u.branch_id
		JOIN roles r ON r.id = u.role_id
		WHERE u.id = $1
	`, id).Scan(
		&user.ID, &user.TenantID, &user.BranchID, &user.RoleID,
		&user.Username, &user.Email, &user.PasswordHash, &user.FullName,
		&user.IsOwner, &user.IsActive, &user.CreatedAt,
		&user.BranchName, &user.RoleName,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *AuthRepository) EmailExists(email string) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM tenants WHERE email = $1", email).Scan(&count)
	return count > 0, err
}

func (r *AuthRepository) UsernameExists(username string) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = $1", username).Scan(&count)
	return count > 0, err
}
