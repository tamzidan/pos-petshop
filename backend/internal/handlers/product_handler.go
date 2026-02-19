package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type ProductHandler struct {
	repo *repositories.ProductRepository
}

func NewProductHandler(repo *repositories.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	search := c.Query("search")
	category := c.Query("category")
	products, err := h.repo.GetAll(tenantID.(string), search, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: products})
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	product, err := h.repo.GetByID(c.Param("id"), tenantID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Product not found"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: product})
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req models.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	product := &models.Product{
		TenantID: tenantID.(string), SKU: req.SKU, Name: req.Name,
		Description: req.Description, Price: req.Price, Category: req.Category, Unit: req.Unit,
	}
	if product.Unit == "" {
		product.Unit = "pcs"
	}
	if err := h.repo.Create(product); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create product: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: product})
}

func (h *ProductHandler) Update(c *gin.Context) {
	var req models.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	product := &models.Product{
		ID: c.Param("id"), TenantID: tenantID.(string), SKU: req.SKU, Name: req.Name,
		Description: req.Description, Price: req.Price, Category: req.Category, Unit: req.Unit,
	}
	if err := h.repo.Update(product); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: product})
}

func (h *ProductHandler) Delete(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	if err := h.repo.Delete(c.Param("id"), tenantID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Product deactivated"})
}

func (h *ProductHandler) GetCategories(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	categories, err := h.repo.GetCategories(tenantID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: categories})
}
