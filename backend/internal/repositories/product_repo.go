package repositories

import (
	"database/sql"
	"fmt"

	"pos-petshop-multitenant/internal/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetAll(tenantID, search, category string) ([]models.Product, error) {
	query := `SELECT id, tenant_id, sku, name, description, price, category, unit, is_active, created_at, updated_at
		FROM products WHERE tenant_id = $1 AND is_active = true`
	args := []interface{}{tenantID}
	argIdx := 2

	if search != "" {
		query += fmt.Sprintf(` AND (LOWER(name) LIKE LOWER($%d) OR LOWER(sku) LIKE LOWER($%d))`, argIdx, argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}
	if category != "" {
		query += fmt.Sprintf(` AND category = $%d`, argIdx)
		args = append(args, category)
	}
	query += " ORDER BY name"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.TenantID, &p.SKU, &p.Name, &p.Description, &p.Price,
			&p.Category, &p.Unit, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) GetByID(id, tenantID string) (*models.Product, error) {
	p := &models.Product{}
	err := r.db.QueryRow(`
		SELECT id, tenant_id, sku, name, description, price, category, unit, is_active, created_at, updated_at
		FROM products WHERE id = $1 AND tenant_id = $2
	`, id, tenantID).Scan(&p.ID, &p.TenantID, &p.SKU, &p.Name, &p.Description, &p.Price,
		&p.Category, &p.Unit, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ProductRepository) Create(p *models.Product) error {
	return r.db.QueryRow(`
		INSERT INTO products (tenant_id, sku, name, description, price, category, unit)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at, updated_at
	`, p.TenantID, p.SKU, p.Name, p.Description, p.Price, p.Category, p.Unit,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *ProductRepository) Update(p *models.Product) error {
	_, err := r.db.Exec(`
		UPDATE products SET sku = $1, name = $2, description = $3, price = $4,
		category = $5, unit = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7 AND tenant_id = $8
	`, p.SKU, p.Name, p.Description, p.Price, p.Category, p.Unit, p.ID, p.TenantID)
	return err
}

func (r *ProductRepository) Delete(id, tenantID string) error {
	_, err := r.db.Exec(`
		UPDATE products SET is_active = false, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND tenant_id = $2
	`, id, tenantID)
	return err
}

func (r *ProductRepository) GetCategories(tenantID string) ([]string, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT category FROM products WHERE tenant_id = $1 AND is_active = true AND category != '' ORDER BY category
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}
