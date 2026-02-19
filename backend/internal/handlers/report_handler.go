package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type ReportHandler struct {
	txRepo  *repositories.TransactionRepository
	invRepo *repositories.InventoryRepository
}

func NewReportHandler(txRepo *repositories.TransactionRepository, invRepo *repositories.InventoryRepository) *ReportHandler {
	return &ReportHandler{txRepo: txRepo, invRepo: invRepo}
}

func (h *ReportHandler) DailySales(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	var filter models.ReportFilter
	c.ShouldBindQuery(&filter)
	data, err := h.txRepo.GetDailySales(tenantID.(string), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: data})
}

func (h *ReportHandler) TopProducts(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	var filter models.ReportFilter
	c.ShouldBindQuery(&filter)
	data, err := h.txRepo.GetTopProducts(tenantID.(string), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: data})
}

func (h *ReportHandler) Revenue(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	var filter models.ReportFilter
	c.ShouldBindQuery(&filter)
	data, err := h.txRepo.GetRevenueByPeriod(tenantID.(string), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: data})
}

func (h *ReportHandler) TransactionHistory(c *gin.Context) {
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
	c.JSON(http.StatusOK, models.PaginatedResponse{Success: true, Data: transactions, Total: total, Page: filter.Page, Limit: filter.Limit})
}

func (h *ReportHandler) TransferHistory(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	branchID := c.Query("branch_id")
	transfers, err := h.invRepo.GetTransfers(tenantID.(string), branchID, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: transfers})
}

func (h *ReportHandler) InventoryReport(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	branchID := c.Query("branch_id")
	if branchID == "" {
		bid, _ := c.Get("branch_id")
		branchID = bid.(string)
	}
	inventory, err := h.invRepo.GetByBranch(tenantID.(string), branchID, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: inventory})
}
