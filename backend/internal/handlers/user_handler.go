package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type UserHandler struct {
	repo *repositories.UserRepository
}

func NewUserHandler(repo *repositories.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) GetAll(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	users, err := h.repo.GetAll(tenantID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: users})
}

func (h *UserHandler) GetByID(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	user, err := h.repo.GetByID(c.Param("id"), tenantID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "User not found"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: user})
}

func (h *UserHandler) Create(c *gin.Context) {
	var req models.UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	if req.Password == "" {
		req.Password = "default123"
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to hash password"})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	user := &models.User{
		TenantID:     tenantID.(string),
		BranchID:     req.BranchID,
		RoleID:       req.RoleID,
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
		IsOwner:      false,
	}
	if err := h.repo.Create(user); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create user: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: user})
}

func (h *UserHandler) Update(c *gin.Context) {
	var req models.UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	user := &models.User{
		ID:       c.Param("id"),
		TenantID: tenantID.(string),
		BranchID: req.BranchID,
		RoleID:   req.RoleID,
		Email:    req.Email,
		FullName: req.FullName,
	}

	if req.Password != "" {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		user.PasswordHash = string(hashedPassword)
	}

	if err := h.repo.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: user})
}

func (h *UserHandler) Delete(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	if err := h.repo.Delete(c.Param("id"), tenantID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "User deactivated"})
}
