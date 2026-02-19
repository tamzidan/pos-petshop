package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"pos-petshop-multitenant/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(tx *sql.Tx, t *models.Transaction) error {
	return tx.QueryRow(`
		INSERT INTO transactions (tenant_id, branch_id, cashier_id, invoice_number,
			subtotal, tax, discount, total, amount_paid, change_amount,
			payment_method, notes, is_synced, offline_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at
	`, t.TenantID, t.BranchID, t.CashierID, t.InvoiceNumber,
		t.Subtotal, t.Tax, t.Discount, t.Total, t.AmountPaid, t.ChangeAmount,
		t.PaymentMethod, t.Notes, t.IsSynced, t.OfflineID,
	).Scan(&t.ID, &t.CreatedAt)
}

func (r *TransactionRepository) CreateItem(tx *sql.Tx, item *models.TransactionItem) error {
	return tx.QueryRow(`
		INSERT INTO transaction_items (transaction_id, product_id, product_name, product_price, quantity, subtotal)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, item.TransactionID, item.ProductID, item.ProductName, item.ProductPrice, item.Quantity, item.Subtotal,
	).Scan(&item.ID)
}

func (r *TransactionRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *TransactionRepository) GetAll(tenantID string, filter models.ReportFilter) ([]models.Transaction, int, error) {
	countQuery := `SELECT COUNT(*) FROM transactions t WHERE t.tenant_id = $1`
	query := `
		SELECT t.id, t.tenant_id, t.branch_id, t.cashier_id, t.invoice_number,
			   t.subtotal, t.tax, t.discount, t.total, t.amount_paid, t.change_amount,
			   t.payment_method, t.status, t.notes, t.is_synced, t.created_at,
			   u.full_name as cashier_name, b.name as branch_name
		FROM transactions t
		JOIN users u ON u.id = t.cashier_id
		JOIN branches b ON b.id = t.branch_id
		WHERE t.tenant_id = $1`
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.BranchID != "" {
		clause := fmt.Sprintf(` AND t.branch_id = $%d`, argIdx)
		query += clause
		countQuery += fmt.Sprintf(` AND t.branch_id = $%d`, argIdx)
		args = append(args, filter.BranchID)
		argIdx++
	}
	if filter.StartDate != "" {
		clause := fmt.Sprintf(` AND t.created_at >= $%d`, argIdx)
		query += clause
		countQuery += fmt.Sprintf(` AND t.created_at >= $%d`, argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		clause := fmt.Sprintf(` AND t.created_at <= $%d`, argIdx)
		query += clause
		countQuery += fmt.Sprintf(` AND t.created_at <= $%d`, argIdx)
		args = append(args, filter.EndDate+"T23:59:59")
		argIdx++
	}
	if filter.Search != "" {
		clause := fmt.Sprintf(` AND (t.invoice_number ILIKE $%d)`, argIdx)
		query += clause
		countQuery += fmt.Sprintf(` AND (t.invoice_number ILIKE $%d)`, argIdx)
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query += " ORDER BY t.created_at DESC"
	if filter.Limit > 0 {
		query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
		args = append(args, filter.Limit, (filter.Page-1)*filter.Limit)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.TenantID, &t.BranchID, &t.CashierID, &t.InvoiceNumber,
			&t.Subtotal, &t.Tax, &t.Discount, &t.Total, &t.AmountPaid, &t.ChangeAmount,
			&t.PaymentMethod, &t.Status, &t.Notes, &t.IsSynced, &t.CreatedAt,
			&t.CashierName, &t.BranchName); err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, t)
	}
	return transactions, total, nil
}

func (r *TransactionRepository) GetByID(id, tenantID string) (*models.Transaction, error) {
	t := &models.Transaction{}
	err := r.db.QueryRow(`
		SELECT t.id, t.tenant_id, t.branch_id, t.cashier_id, t.invoice_number,
			   t.subtotal, t.tax, t.discount, t.total, t.amount_paid, t.change_amount,
			   t.payment_method, t.status, t.notes, t.is_synced, t.created_at,
			   u.full_name, b.name
		FROM transactions t
		JOIN users u ON u.id = t.cashier_id
		JOIN branches b ON b.id = t.branch_id
		WHERE t.id = $1 AND t.tenant_id = $2
	`, id, tenantID).Scan(&t.ID, &t.TenantID, &t.BranchID, &t.CashierID, &t.InvoiceNumber,
		&t.Subtotal, &t.Tax, &t.Discount, &t.Total, &t.AmountPaid, &t.ChangeAmount,
		&t.PaymentMethod, &t.Status, &t.Notes, &t.IsSynced, &t.CreatedAt,
		&t.CashierName, &t.BranchName)
	if err != nil {
		return nil, err
	}

	// Load items
	items, err := r.GetItems(id)
	if err != nil {
		return nil, err
	}
	t.Items = items
	return t, nil
}

func (r *TransactionRepository) GetItems(transactionID string) ([]models.TransactionItem, error) {
	rows, err := r.db.Query(`
		SELECT id, transaction_id, product_id, product_name, product_price, quantity, subtotal
		FROM transaction_items WHERE transaction_id = $1
	`, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.TransactionItem
	for rows.Next() {
		var item models.TransactionItem
		if err := rows.Scan(&item.ID, &item.TransactionID, &item.ProductID, &item.ProductName,
			&item.ProductPrice, &item.Quantity, &item.Subtotal); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *TransactionRepository) VoidTransaction(id, tenantID string) error {
	_, err := r.db.Exec(`
		UPDATE transactions SET status = 'voided' WHERE id = $1 AND tenant_id = $2 AND status = 'completed'
	`, id, tenantID)
	return err
}

func (r *TransactionRepository) GenerateInvoiceNumber(tenantID string) (string, error) {
	today := time.Now().Format("20060102")
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM transactions WHERE tenant_id = $1 AND invoice_number LIKE $2
	`, tenantID, "INV-"+today+"%").Scan(&count)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("INV-%s-%04d", today, count+1), nil
}

// Reports
func (r *TransactionRepository) GetDailySales(tenantID string, filter models.ReportFilter) ([]map[string]interface{}, error) {
	query := `
		SELECT DATE(t.created_at) as date,
			   COUNT(*) as total_transactions,
			   SUM(t.total) as total_sales,
			   SUM(t.discount) as total_discount,
			   SUM(t.tax) as total_tax
		FROM transactions t
		WHERE t.tenant_id = $1 AND t.status = 'completed'`
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.BranchID != "" {
		query += fmt.Sprintf(` AND t.branch_id = $%d`, argIdx)
		args = append(args, filter.BranchID)
		argIdx++
	}
	if filter.StartDate != "" {
		query += fmt.Sprintf(` AND t.created_at >= $%d`, argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		query += fmt.Sprintf(` AND t.created_at <= $%d`, argIdx)
		args = append(args, filter.EndDate+"T23:59:59")
	}
	query += " GROUP BY DATE(t.created_at) ORDER BY date DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var date time.Time
		var totalTx int
		var totalSales, totalDiscount, totalTax float64
		if err := rows.Scan(&date, &totalTx, &totalSales, &totalDiscount, &totalTax); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"date":               date.Format("2006-01-02"),
			"total_transactions": totalTx,
			"total_sales":        totalSales,
			"total_discount":     totalDiscount,
			"total_tax":          totalTax,
		})
	}
	return results, nil
}

func (r *TransactionRepository) GetTopProducts(tenantID string, filter models.ReportFilter) ([]map[string]interface{}, error) {
	query := `
		SELECT ti.product_id, ti.product_name,
			   SUM(ti.quantity) as total_qty,
			   SUM(ti.subtotal) as total_revenue
		FROM transaction_items ti
		JOIN transactions t ON t.id = ti.transaction_id
		WHERE t.tenant_id = $1 AND t.status = 'completed'`
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.BranchID != "" {
		query += fmt.Sprintf(` AND t.branch_id = $%d`, argIdx)
		args = append(args, filter.BranchID)
		argIdx++
	}
	if filter.StartDate != "" {
		query += fmt.Sprintf(` AND t.created_at >= $%d`, argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		query += fmt.Sprintf(` AND t.created_at <= $%d`, argIdx)
		args = append(args, filter.EndDate+"T23:59:59")
	}
	query += " GROUP BY ti.product_id, ti.product_name ORDER BY total_qty DESC LIMIT 20"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var productID, productName string
		var totalQty int
		var totalRevenue float64
		if err := rows.Scan(&productID, &productName, &totalQty, &totalRevenue); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"product_id":    productID,
			"product_name":  productName,
			"total_qty":     totalQty,
			"total_revenue": totalRevenue,
		})
	}
	return results, nil
}

func (r *TransactionRepository) GetRevenueByPeriod(tenantID string, filter models.ReportFilter) (map[string]interface{}, error) {
	query := `
		SELECT COUNT(*) as total_transactions,
			   COALESCE(SUM(total), 0) as total_revenue,
			   COALESCE(SUM(discount), 0) as total_discount,
			   COALESCE(SUM(tax), 0) as total_tax,
			   COALESCE(AVG(total), 0) as avg_transaction
		FROM transactions
		WHERE tenant_id = $1 AND status = 'completed'`
	args := []interface{}{tenantID}
	argIdx := 2

	if filter.BranchID != "" {
		query += fmt.Sprintf(` AND branch_id = $%d`, argIdx)
		args = append(args, filter.BranchID)
		argIdx++
	}
	if filter.StartDate != "" {
		query += fmt.Sprintf(` AND created_at >= $%d`, argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		query += fmt.Sprintf(` AND created_at <= $%d`, argIdx)
		args = append(args, filter.EndDate+"T23:59:59")
	}

	var totalTx int
	var totalRevenue, totalDiscount, totalTax, avgTx float64
	err := r.db.QueryRow(query, args...).Scan(&totalTx, &totalRevenue, &totalDiscount, &totalTax, &avgTx)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_transactions":  totalTx,
		"total_revenue":       totalRevenue,
		"total_discount":      totalDiscount,
		"total_tax":           totalTax,
		"average_transaction": avgTx,
	}, nil
}

func (r *TransactionRepository) CheckOfflineIDExists(offlineID, tenantID string) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE offline_id = $1 AND tenant_id = $2`, offlineID, tenantID).Scan(&count)
	return count > 0, err
}
