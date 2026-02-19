package models

// RegisterRequest for tenant registration
type RegisterRequest struct {
	TenantName string `json:"tenant_name" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Phone      string `json:"phone"`
	FullName   string `json:"full_name" binding:"required"`
	Username   string `json:"username" binding:"required,min=3"`
	Password   string `json:"password" binding:"required,min=6"`
}

// LoginRequest for user login
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse returned after login/register
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

// BranchRequest for creating/updating branches
type BranchRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
}

// UserRequest for creating/updating users
type UserRequest struct {
	Username string `json:"username" binding:"required,min=3"`
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name" binding:"required"`
	BranchID string `json:"branch_id" binding:"required"`
	RoleID   string `json:"role_id" binding:"required"`
}

// RoleRequest for creating/updating roles
type RoleRequest struct {
	Name string `json:"name" binding:"required"`
}

// RolePermissionRequest for updating role permissions
type RolePermissionRequest struct {
	Permissions []PermissionAssignment `json:"permissions" binding:"required"`
}

// PermissionAssignment represents a single permission assignment
type PermissionAssignment struct {
	PermissionID string  `json:"permission_id" binding:"required"`
	BranchID     *string `json:"branch_id"`
}

// ProductRequest for creating/updating products
type ProductRequest struct {
	SKU         string  `json:"sku" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gte=0"`
	Category    string  `json:"category"`
	Unit        string  `json:"unit"`
}

// InventoryUpdateRequest for updating stock
type InventoryUpdateRequest struct {
	Stock    int `json:"stock" binding:"gte=0"`
	MinStock int `json:"min_stock" binding:"gte=0"`
}

// TransferRequest for requesting inventory transfer
type TransferRequest struct {
	FromBranchID string `json:"from_branch_id" binding:"required"`
	ToBranchID   string `json:"to_branch_id" binding:"required"`
	ProductID    string `json:"product_id" binding:"required"`
	Quantity     int    `json:"quantity" binding:"required,gt=0"`
	Notes        string `json:"notes"`
}

// TransferApprovalRequest for approving/rejecting transfers
type TransferApprovalRequest struct {
	Status string `json:"status" binding:"required,oneof=approved rejected"`
}

// TransactionRequest for creating a transaction
type TransactionRequest struct {
	BranchID      string                   `json:"branch_id"`
	Items         []TransactionItemRequest `json:"items" binding:"required,min=1"`
	PaymentMethod string                   `json:"payment_method" binding:"required"`
	PaymentAmount float64                  `json:"payment_amount"`
	AmountPaid    float64                  `json:"amount_paid"`
	DiscountAmt   float64                  `json:"discount_amount"`
	Discount      float64                  `json:"discount"`
	Tax           float64                  `json:"tax"`
	Notes         string                   `json:"notes"`
	OfflineID     string                   `json:"offline_id"`
}

// GetAmountPaid returns the effective payment amount (frontend may send either field)
func (r TransactionRequest) GetAmountPaid() float64 {
	if r.PaymentAmount > 0 {
		return r.PaymentAmount
	}
	return r.AmountPaid
}

// GetDiscount returns the effective discount (frontend may send either field)
func (r TransactionRequest) GetDiscount() float64 {
	if r.DiscountAmt > 0 {
		return r.DiscountAmt
	}
	return r.Discount
}

// TransactionItemRequest for transaction line items
type TransactionItemRequest struct {
	ProductID string  `json:"product_id" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required,gt=0"`
	UnitPrice float64 `json:"unit_price"`
}

// SyncRequest for offline sync
type SyncRequest struct {
	Transactions []TransactionRequest `json:"transactions"`
}

// APIResponse is a standard API response wrapper
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// PaginatedResponse for paginated results
type PaginatedResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Total   int         `json:"total"`
	Page    int         `json:"page"`
	Limit   int         `json:"limit"`
}

// ReportFilter for report queries
type ReportFilter struct {
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	BranchID  string `form:"branch_id"`
	CashierID string `form:"cashier_id"`
	Page      int    `form:"page,default=1"`
	Limit     int    `form:"limit,default=20"`
	Search    string `form:"search"`
}
