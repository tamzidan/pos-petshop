package models

import (
	"time"
)

// Tenant represents a pet shop business
type Tenant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Branch represents a store location
type Branch struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Phone     string    `json:"phone"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Permission represents a system permission
type Permission struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Module      string `json:"module"`
	Description string `json:"description"`
}

// Role represents a user role within a tenant
type Role struct {
	ID          string           `json:"id"`
	TenantID    string           `json:"tenant_id"`
	Name        string           `json:"name"`
	IsDefault   bool             `json:"is_default"`
	Permissions []RolePermission `json:"permissions,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

// RolePermission maps a role to a permission, optionally scoped to a branch
type RolePermission struct {
	ID             string  `json:"id"`
	RoleID         string  `json:"role_id"`
	PermissionID   string  `json:"permission_id"`
	PermissionCode string  `json:"permission_code,omitempty"`
	BranchID       *string `json:"branch_id"` // nil = all branches
}

// User represents a system user
type User struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	BranchID     string    `json:"branch_id"`
	RoleID       string    `json:"role_id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	IsOwner      bool      `json:"is_owner"`
	IsActive     bool      `json:"is_active"`
	BranchName   string    `json:"branch_name,omitempty"`
	RoleName     string    `json:"role_name,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Product represents a product in the catalog
type Product struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Category    string    `json:"category"`
	Unit        string    `json:"unit"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Inventory represents stock of a product at a branch
type Inventory struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	ProductID    string    `json:"product_id"`
	BranchID     string    `json:"branch_id"`
	Stock        int       `json:"stock"`
	MinStock     int       `json:"min_stock"`
	ProductName  string    `json:"product_name,omitempty"`
	ProductSKU   string    `json:"product_sku,omitempty"`
	ProductPrice float64   `json:"product_price,omitempty"`
	BranchName   string    `json:"branch_name,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// InventoryTransfer represents a transfer request between branches
type InventoryTransfer struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	FromBranchID   string    `json:"from_branch_id"`
	ToBranchID     string    `json:"to_branch_id"`
	ProductID      string    `json:"product_id"`
	Quantity       int       `json:"quantity"`
	Status         string    `json:"status"`
	RequestedBy    string    `json:"requested_by"`
	ApprovedBy     *string   `json:"approved_by"`
	Notes          string    `json:"notes"`
	FromBranchName string    `json:"from_branch_name,omitempty"`
	ToBranchName   string    `json:"to_branch_name,omitempty"`
	ProductName    string    `json:"product_name,omitempty"`
	RequestedName  string    `json:"requested_by_name,omitempty"`
	ApprovedName   string    `json:"approved_by_name,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Transaction represents a POS transaction
type Transaction struct {
	ID            string            `json:"id"`
	TenantID      string            `json:"tenant_id"`
	BranchID      string            `json:"branch_id"`
	CashierID     string            `json:"cashier_id"`
	InvoiceNumber string            `json:"invoice_number"`
	Subtotal      float64           `json:"subtotal"`
	Tax           float64           `json:"tax"`
	Discount      float64           `json:"discount"`
	Total         float64           `json:"total"`
	AmountPaid    float64           `json:"amount_paid"`
	ChangeAmount  float64           `json:"change_amount"`
	PaymentMethod string            `json:"payment_method"`
	Status        string            `json:"status"`
	Notes         string            `json:"notes"`
	IsSynced      bool              `json:"is_synced"`
	OfflineID     string            `json:"offline_id,omitempty"`
	Items         []TransactionItem `json:"items,omitempty"`
	CashierName   string            `json:"cashier_name,omitempty"`
	BranchName    string            `json:"branch_name,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
}

// TransactionItem represents a line item in a transaction
type TransactionItem struct {
	ID            string  `json:"id"`
	TransactionID string  `json:"transaction_id"`
	ProductID     string  `json:"product_id"`
	ProductName   string  `json:"product_name"`
	ProductPrice  float64 `json:"product_price"`
	Quantity      int     `json:"quantity"`
	Subtotal      float64 `json:"subtotal"`
}

// SyncLog represents a sync event for offline operations
type SyncLog struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenant_id"`
	BranchID   string     `json:"branch_id"`
	EntityType string     `json:"entity_type"`
	EntityID   string     `json:"entity_id"`
	Action     string     `json:"action"`
	Payload    string     `json:"payload"`
	Status     string     `json:"status"`
	Resolution string     `json:"resolution"`
	CreatedAt  time.Time  `json:"created_at"`
	SyncedAt   *time.Time `json:"synced_at"`
}
