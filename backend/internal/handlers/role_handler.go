package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type RoleHandler struct {
	repo *repositories.RoleRepository
}

func NewRoleHandler(repo *repositories.RoleRepository) *RoleHandler {
	return &RoleHandler{repo: repo}
}

func (h *RoleHandler) GetAll(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	roles, err := h.repo.GetAll(tenantID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: roles})
}

func (h *RoleHandler) GetByID(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	role, err := h.repo.GetByID(c.Param("id"), tenantID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Role not found"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: role})
}

func (h *RoleHandler) Create(c *gin.Context) {
	var req models.RoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	role := &models.Role{TenantID: tenantID.(string), Name: req.Name}
	if err := h.repo.Create(role); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: role})
}

func (h *RoleHandler) Update(c *gin.Context) {
	var req models.RoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	tenantID, _ := c.Get("tenant_id")
	role := &models.Role{ID: c.Param("id"), TenantID: tenantID.(string), Name: req.Name}
	if err := h.repo.Update(role); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: role})
}

func (h *RoleHandler) Delete(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	err := h.repo.Delete(c.Param("id"), tenantID.(string))
	if err == sql.ErrNoRows {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: "Cannot delete role with active users"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Role deleted"})
}

func (h *RoleHandler) GetPermissions(c *gin.Context) {
	role, err := h.repo.GetByID(c.Param("id"), "")
	if err != nil {
		// Try just getting permissions by role ID
		perms, err := h.repo.GetPermissions(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Role not found"})
			return
		}
		c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: perms})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: role.Permissions})
}

func (h *RoleHandler) UpdatePermissions(c *gin.Context) {
	var req models.RolePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	if err := h.repo.UpdatePermissions(c.Param("id"), req.Permissions); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Permissions updated"})
}

func (h *RoleHandler) GetAllPermissions(c *gin.Context) {
	perms, err := h.repo.GetAllPermissions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: perms})
}
