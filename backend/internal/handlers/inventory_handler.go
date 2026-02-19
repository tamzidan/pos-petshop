package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type InventoryHandler struct {
	repo *repositories.InventoryRepository
}

func NewInventoryHandler(repo *repositories.InventoryRepository) *InventoryHandler {
	return &InventoryHandler{repo: repo}
}

func (h *InventoryHandler) GetByBranch(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	branchID := c.Param("branchId")
	if branchID == "" {
		bid, _ := c.Get("branch_id")
		branchID = bid.(string)
	}
	search := c.Query("search")
	inventory, err := h.repo.GetByBranch(tenantID.(string), branchID, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: inventory})
}

func (h *InventoryHandler) GetAllBranches(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	productID := c.Param("productId")
	inventory, err := h.repo.GetAllBranches(tenantID.(string), productID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: inventory})
}

func (h *InventoryHandler) UpdateStock(c *gin.Context) {
	var req models.InventoryUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	productID := c.Param("productId")
	branchID := c.Param("branchId")
	if err := h.repo.UpdateStock(tenantID.(string), productID, branchID, req.Stock, req.MinStock); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Stock updated"})
}

func (h *InventoryHandler) CreateTransfer(c *gin.Context) {
	var req models.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	userID, _ := c.Get("user_id")
	transfer := &models.InventoryTransfer{
		TenantID:     tenantID.(string),
		FromBranchID: req.FromBranchID,
		ToBranchID:   req.ToBranchID,
		ProductID:    req.ProductID,
		Quantity:     req.Quantity,
		RequestedBy:  userID.(string),
		Notes:        req.Notes,
	}
	if err := h.repo.CreateTransfer(transfer); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: transfer})
}

func (h *InventoryHandler) GetTransfers(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	branchID := c.Query("branch_id")
	status := c.Query("status")
	transfers, err := h.repo.GetTransfers(tenantID.(string), branchID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: transfers})
}

func (h *InventoryHandler) ApproveTransfer(c *gin.Context) {
	var req models.TransferApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	userID, _ := c.Get("user_id")
	if err := h.repo.ApproveTransfer(c.Param("id"), userID.(string), req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Transfer " + req.Status})
}
