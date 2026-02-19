package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type BranchHandler struct {
	repo *repositories.BranchRepository
}

func NewBranchHandler(repo *repositories.BranchRepository) *BranchHandler {
	return &BranchHandler{repo: repo}
}

func (h *BranchHandler) GetAll(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	branches, err := h.repo.GetAll(tenantID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: branches})
}

func (h *BranchHandler) GetByID(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	branch, err := h.repo.GetByID(c.Param("id"), tenantID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Branch not found"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: branch})
}

func (h *BranchHandler) Create(c *gin.Context) {
	var req models.BranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	branch := &models.Branch{TenantID: tenantID.(string), Name: req.Name, Address: req.Address, Phone: req.Phone}
	if err := h.repo.Create(branch); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: branch})
}

func (h *BranchHandler) Update(c *gin.Context) {
	var req models.BranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	branch := &models.Branch{ID: c.Param("id"), TenantID: tenantID.(string), Name: req.Name, Address: req.Address, Phone: req.Phone}
	if err := h.repo.Update(branch); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: branch})
}

func (h *BranchHandler) Delete(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	if err := h.repo.Delete(c.Param("id"), tenantID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Branch deactivated"})
}
