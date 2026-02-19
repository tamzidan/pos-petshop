package repositories

import (
	"database/sql"

	"pos-petshop-multitenant/internal/models"
)

type BranchRepository struct {
	db *sql.DB
}

func NewBranchRepository(db *sql.DB) *BranchRepository {
	return &BranchRepository{db: db}
}

func (r *BranchRepository) GetAll(tenantID string) ([]models.Branch, error) {
	rows, err := r.db.Query(`
		SELECT id, tenant_id, name, address, phone, is_active, created_at, updated_at
		FROM branches WHERE tenant_id = $1 ORDER BY created_at
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var branches []models.Branch
	for rows.Next() {
		var b models.Branch
		if err := rows.Scan(&b.ID, &b.TenantID, &b.Name, &b.Address, &b.Phone, &b.IsActive, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		branches = append(branches, b)
	}
	return branches, nil
}

func (r *BranchRepository) GetByID(id, tenantID string) (*models.Branch, error) {
	b := &models.Branch{}
	err := r.db.QueryRow(`
		SELECT id, tenant_id, name, address, phone, is_active, created_at, updated_at
		FROM branches WHERE id = $1 AND tenant_id = $2
	`, id, tenantID).Scan(&b.ID, &b.TenantID, &b.Name, &b.Address, &b.Phone, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (r *BranchRepository) Create(b *models.Branch) error {
	return r.db.QueryRow(`
		INSERT INTO branches (tenant_id, name, address, phone)
		VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at
	`, b.TenantID, b.Name, b.Address, b.Phone).Scan(&b.ID, &b.CreatedAt, &b.UpdatedAt)
}

func (r *BranchRepository) Update(b *models.Branch) error {
	_, err := r.db.Exec(`
		UPDATE branches SET name = $1, address = $2, phone = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4 AND tenant_id = $5
	`, b.Name, b.Address, b.Phone, b.ID, b.TenantID)
	return err
}

func (r *BranchRepository) Delete(id, tenantID string) error {
	_, err := r.db.Exec(`
		UPDATE branches SET is_active = false, updated_at = CURRENT_TIMESTAMP 
		WHERE id = $1 AND tenant_id = $2
	`, id, tenantID)
	return err
}
