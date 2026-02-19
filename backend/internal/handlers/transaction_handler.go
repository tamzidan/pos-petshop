package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type TransactionHandler struct {
	txRepo   *repositories.TransactionRepository
	invRepo  *repositories.InventoryRepository
	prodRepo *repositories.ProductRepository
}

func NewTransactionHandler(
	txRepo *repositories.TransactionRepository,
	invRepo *repositories.InventoryRepository,
	prodRepo *repositories.ProductRepository,
) *TransactionHandler {
	return &TransactionHandler{txRepo: txRepo, invRepo: invRepo, prodRepo: prodRepo}
}

func (h *TransactionHandler) Create(c *gin.Context) {
	var req models.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	branchID, _ := c.Get("branch_id")
	userID, _ := c.Get("user_id")

	tid := tenantID.(string)
	bid := branchID.(string)
	uid := userID.(string)

	// Allow frontend to specify branch
	if req.BranchID != "" {
		bid = req.BranchID
	}

	amountPaid := req.GetAmountPaid()
	discount := req.GetDiscount()

	// Check offline duplicate
	if req.OfflineID != "" {
		exists, _ := h.txRepo.CheckOfflineIDExists(req.OfflineID, tid)
		if exists {
			c.JSON(http.StatusConflict, models.APIResponse{Success: false, Error: "Transaction already synced"})
			return
		}
	}

	// Generate invoice number
	invoiceNumber, err := h.txRepo.GenerateInvoiceNumber(tid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to generate invoice"})
		return
	}

	// Calculate totals and validate stock
	var subtotal float64
	var items []models.TransactionItem
	for _, item := range req.Items {
		product, err := h.prodRepo.GetByID(item.ProductID, tid)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: "Product not found: " + item.ProductID})
			return
		}

		// Check stock
		stock, _ := h.invRepo.GetStock(item.ProductID, bid)
		if stock < item.Quantity {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Insufficient stock for " + product.Name,
			})
			return
		}

		// Use price from request if provided, otherwise from product
		unitPrice := product.Price
		if item.UnitPrice > 0 {
			unitPrice = item.UnitPrice
		}

		itemSubtotal := unitPrice * float64(item.Quantity)
		subtotal += itemSubtotal
		items = append(items, models.TransactionItem{
			ProductID:    item.ProductID,
			ProductName:  product.Name,
			ProductPrice: unitPrice,
			Quantity:     item.Quantity,
			Subtotal:     itemSubtotal,
		})
	}

	total := subtotal + req.Tax - discount

	changeAmount := amountPaid - total
	if changeAmount < 0 {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: "Insufficient payment amount"})
		return
	}

	// Begin transaction
	tx, err := h.txRepo.BeginTx()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to start transaction"})
		return
	}

	transaction := &models.Transaction{
		TenantID:      tid,
		BranchID:      bid,
		CashierID:     uid,
		InvoiceNumber: invoiceNumber,
		Subtotal:      subtotal,
		Tax:           req.Tax,
		Discount:      discount,
		Total:         total,
		AmountPaid:    amountPaid,
		ChangeAmount:  changeAmount,
		PaymentMethod: req.PaymentMethod,
		Notes:         req.Notes,
		IsSynced:      req.OfflineID == "",
		OfflineID:     req.OfflineID,
	}

	if err := h.txRepo.Create(tx, transaction); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create transaction"})
		return
	}

	// Create items and reduce stock
	for i := range items {
		items[i].TransactionID = transaction.ID
		if err := h.txRepo.CreateItem(tx, &items[i]); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create item"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to commit transaction"})
		return
	}

	// Reduce stock (outside main transaction for simplicity)
	for _, item := range items {
		h.invRepo.ReduceStock(item.ProductID, bid, item.Quantity)
	}

	transaction.Items = items
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: transaction})
}

func (h *TransactionHandler) GetAll(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	var filter models.ReportFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		filter.Page = 1
		filter.Limit = 20
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	transactions, total, err := h.txRepo.GetAll(tenantID.(string), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.PaginatedResponse{
		Success: true,
		Data:    transactions,
		Total:   total,
		Page:    filter.Page,
		Limit:   filter.Limit,
	})
}

func (h *TransactionHandler) GetByID(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	transaction, err := h.txRepo.GetByID(c.Param("id"), tenantID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Transaction not found"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: transaction})
}

func (h *TransactionHandler) Void(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	branchID, _ := c.Get("branch_id")

	// Get transaction to restore stock
	transaction, err := h.txRepo.GetByID(c.Param("id"), tenantID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Transaction not found"})
		return
	}

	if err := h.txRepo.VoidTransaction(c.Param("id"), tenantID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	// Restore stock
	for _, item := range transaction.Items {
		h.invRepo.RestoreStock(item.ProductID, branchID.(string), item.Quantity)
	}

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Transaction voided, stock restored"})
}

func (h *TransactionHandler) SyncOffline(c *gin.Context) {
	var req models.SyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	var results []map[string]interface{}
	for _, txReq := range req.Transactions {
		// Set context for each transaction
		c.Set("offline_processing", true)
		txReq.OfflineID = txReq.OfflineID

		// Process via the Create handler logic inline
		tenantID, _ := c.Get("tenant_id")
		branchID, _ := c.Get("branch_id")
		userID, _ := c.Get("user_id")
		tid := tenantID.(string)
		bid := branchID.(string)
		uid := userID.(string)

		// Check duplicate
		if txReq.OfflineID != "" {
			exists, _ := h.txRepo.CheckOfflineIDExists(txReq.OfflineID, tid)
			if exists {
				results = append(results, map[string]interface{}{
					"offline_id": txReq.OfflineID,
					"status":     "duplicate",
					"message":    "Already synced",
				})
				continue
			}
		}

		invoiceNumber, _ := h.txRepo.GenerateInvoiceNumber(tid)

		// Calculate and validate
		var subtotal float64
		var items []models.TransactionItem
		valid := true
		errorMsg := ""

		for _, item := range txReq.Items {
			product, err := h.prodRepo.GetByID(item.ProductID, tid)
			if err != nil {
				valid = false
				errorMsg = "Product not found"
				break
			}
			stock, _ := h.invRepo.GetStock(item.ProductID, bid)
			if stock < item.Quantity {
				valid = false
				errorMsg = "Insufficient stock for " + product.Name
				break
			}
			itemSubtotal := product.Price * float64(item.Quantity)
			subtotal += itemSubtotal
			items = append(items, models.TransactionItem{
				ProductID: item.ProductID, ProductName: product.Name,
				ProductPrice: product.Price, Quantity: item.Quantity, Subtotal: itemSubtotal,
			})
		}

		if !valid {
			results = append(results, map[string]interface{}{
				"offline_id": txReq.OfflineID,
				"status":     "conflict",
				"message":    errorMsg,
			})
			continue
		}

		total := subtotal + txReq.Tax - txReq.Discount
		tx, _ := h.txRepo.BeginTx()
		transaction := &models.Transaction{
			TenantID: tid, BranchID: bid, CashierID: uid,
			InvoiceNumber: invoiceNumber, Subtotal: subtotal,
			Tax: txReq.Tax, Discount: txReq.Discount, Total: total,
			AmountPaid: txReq.AmountPaid, ChangeAmount: txReq.AmountPaid - total,
			PaymentMethod: txReq.PaymentMethod, Notes: txReq.Notes,
			IsSynced: true, OfflineID: txReq.OfflineID,
		}

		if err := h.txRepo.Create(tx, transaction); err != nil {
			tx.Rollback()
			results = append(results, map[string]interface{}{"offline_id": txReq.OfflineID, "status": "error", "message": err.Error()})
			continue
		}
		for i := range items {
			items[i].TransactionID = transaction.ID
			h.txRepo.CreateItem(tx, &items[i])
		}
		tx.Commit()
		for _, item := range items {
			h.invRepo.ReduceStock(item.ProductID, bid, item.Quantity)
		}

		results = append(results, map[string]interface{}{
			"offline_id": txReq.OfflineID, "status": "synced", "transaction_id": transaction.ID,
		})
	}

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: results})
}
