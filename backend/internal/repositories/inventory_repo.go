package repositories

import (
	"database/sql"
	"fmt"

	"pos-petshop-multitenant/internal/models"
)

type InventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GetByBranch(tenantID, branchID, search string) ([]models.Inventory, error) {
	query := `
		SELECT i.id, i.tenant_id, i.product_id, i.branch_id, i.stock, i.min_stock, i.updated_at,
			   p.name as product_name, p.sku as product_sku, p.price as product_price, b.name as branch_name
		FROM inventory i
		JOIN products p ON p.id = i.product_id
		JOIN branches b ON b.id = i.branch_id
		WHERE i.tenant_id = $1 AND i.branch_id = $2 AND p.is_active = true`
	args := []interface{}{tenantID, branchID}

	if search != "" {
		query += fmt.Sprintf(` AND (LOWER(p.name) LIKE LOWER($3) OR LOWER(p.sku) LIKE LOWER($3))`)
		args = append(args, "%"+search+"%")
	}
	query += " ORDER BY p.name"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Inventory
	for rows.Next() {
		var inv models.Inventory
		if err := rows.Scan(&inv.ID, &inv.TenantID, &inv.ProductID, &inv.BranchID,
			&inv.Stock, &inv.MinStock, &inv.UpdatedAt,
			&inv.ProductName, &inv.ProductSKU, &inv.ProductPrice, &inv.BranchName); err != nil {
			return nil, err
		}
		items = append(items, inv)
	}
	return items, nil
}

func (r *InventoryRepository) GetAllBranches(tenantID, productID string) ([]models.Inventory, error) {
	rows, err := r.db.Query(`
		SELECT i.id, i.tenant_id, i.product_id, i.branch_id, i.stock, i.min_stock, i.updated_at,
			   p.name as product_name, p.sku as product_sku, p.price as product_price, b.name as branch_name
		FROM inventory i
		JOIN products p ON p.id = i.product_id
		JOIN branches b ON b.id = i.branch_id
		WHERE i.tenant_id = $1 AND i.product_id = $2
		ORDER BY b.name
	`, tenantID, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Inventory
	for rows.Next() {
		var inv models.Inventory
		if err := rows.Scan(&inv.ID, &inv.TenantID, &inv.ProductID, &inv.BranchID,
			&inv.Stock, &inv.MinStock, &inv.UpdatedAt,
			&inv.ProductName, &inv.ProductSKU, &inv.ProductPrice, &inv.BranchName); err != nil {
			return nil, err
		}
		items = append(items, inv)
	}
	return items, nil
}

func (r *InventoryRepository) UpdateStock(tenantID, productID, branchID string, stock, minStock int) error {
	// Upsert inventory
	_, err := r.db.Exec(`
		INSERT INTO inventory (tenant_id, product_id, branch_id, stock, min_stock)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (product_id, branch_id)
		DO UPDATE SET stock = $4, min_stock = $5, updated_at = CURRENT_TIMESTAMP
	`, tenantID, productID, branchID, stock, minStock)
	return err
}

func (r *InventoryRepository) GetStock(productID, branchID string) (int, error) {
	var stock int
	err := r.db.QueryRow(`
		SELECT COALESCE(stock, 0) FROM inventory WHERE product_id = $1 AND branch_id = $2
	`, productID, branchID).Scan(&stock)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return stock, err
}

func (r *InventoryRepository) ReduceStock(productID, branchID string, qty int) error {
	result, err := r.db.Exec(`
		UPDATE inventory SET stock = stock - $1, updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $2 AND branch_id = $3 AND stock >= $1
	`, qty, productID, branchID)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("insufficient stock")
	}
	return nil
}

func (r *InventoryRepository) RestoreStock(productID, branchID string, qty int) error {
	_, err := r.db.Exec(`
		UPDATE inventory SET stock = stock + $1, updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $2 AND branch_id = $3
	`, qty, productID, branchID)
	return err
}

// Transfer operations
func (r *InventoryRepository) CreateTransfer(t *models.InventoryTransfer) error {
	return r.db.QueryRow(`
		INSERT INTO inventory_transfers (tenant_id, from_branch_id, to_branch_id, product_id, quantity, requested_by, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at
	`, t.TenantID, t.FromBranchID, t.ToBranchID, t.ProductID, t.Quantity, t.RequestedBy, t.Notes,
	).Scan(&t.ID, &t.CreatedAt)
}

func (r *InventoryRepository) GetTransfers(tenantID, branchID, status string) ([]models.InventoryTransfer, error) {
	query := `
		SELECT it.id, it.tenant_id, it.from_branch_id, it.to_branch_id, it.product_id,
			   it.quantity, it.status, it.requested_by, it.approved_by, it.notes,
			   it.created_at, it.updated_at,
			   fb.name, tb.name, p.name,
			   ru.full_name,
			   COALESCE(au.full_name, '')
		FROM inventory_transfers it
		JOIN branches fb ON fb.id = it.from_branch_id
		JOIN branches tb ON tb.id = it.to_branch_id
		JOIN products p ON p.id = it.product_id
		JOIN users ru ON ru.id = it.requested_by
		LEFT JOIN users au ON au.id = it.approved_by
		WHERE it.tenant_id = $1`
	args := []interface{}{tenantID}
	argIdx := 2

	if branchID != "" {
		query += fmt.Sprintf(` AND (it.from_branch_id = $%d OR it.to_branch_id = $%d)`, argIdx, argIdx)
		args = append(args, branchID)
		argIdx++
	}
	if status != "" {
		query += fmt.Sprintf(` AND it.status = $%d`, argIdx)
		args = append(args, status)
	}
	query += " ORDER BY it.created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transfers []models.InventoryTransfer
	for rows.Next() {
		var t models.InventoryTransfer
		var approvedName string
		if err := rows.Scan(&t.ID, &t.TenantID, &t.FromBranchID, &t.ToBranchID, &t.ProductID,
			&t.Quantity, &t.Status, &t.RequestedBy, &t.ApprovedBy, &t.Notes,
			&t.CreatedAt, &t.UpdatedAt,
			&t.FromBranchName, &t.ToBranchName, &t.ProductName,
			&t.RequestedName, &approvedName); err != nil {
			return nil, err
		}
		t.ApprovedName = approvedName
		transfers = append(transfers, t)
	}
	return transfers, nil
}

func (r *InventoryRepository) ApproveTransfer(id, approvedBy, status string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	// Update transfer status
	_, err = tx.Exec(`
		UPDATE inventory_transfers SET status = $1, approved_by = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3 AND status = 'pending'
	`, status, approvedBy, id)
	if err != nil {
		tx.Rollback()
		return err
	}

	if status == "approved" {
		// Get transfer details
		var transfer models.InventoryTransfer
		err = tx.QueryRow(`SELECT tenant_id, from_branch_id, to_branch_id, product_id, quantity FROM inventory_transfers WHERE id = $1`, id).
			Scan(&transfer.TenantID, &transfer.FromBranchID, &transfer.ToBranchID, &transfer.ProductID, &transfer.Quantity)
		if err != nil {
			tx.Rollback()
			return err
		}

		// Reduce stock from source branch
		result, err := tx.Exec(`
			UPDATE inventory SET stock = stock - $1, updated_at = CURRENT_TIMESTAMP
			WHERE product_id = $2 AND branch_id = $3 AND stock >= $1
		`, transfer.Quantity, transfer.ProductID, transfer.FromBranchID)
		if err != nil {
			tx.Rollback()
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			tx.Rollback()
			return fmt.Errorf("insufficient stock in source branch")
		}

		// Add stock to destination branch
		_, err = tx.Exec(`
			INSERT INTO inventory (tenant_id, product_id, branch_id, stock, min_stock)
			VALUES ($1, $2, $3, $4, 0)
			ON CONFLICT (product_id, branch_id)
			DO UPDATE SET stock = inventory.stock + $4, updated_at = CURRENT_TIMESTAMP
		`, transfer.TenantID, transfer.ProductID, transfer.ToBranchID, transfer.Quantity)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}
