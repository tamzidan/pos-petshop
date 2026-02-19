package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"pos-petshop-multitenant/internal/config"
	"pos-petshop-multitenant/internal/middleware"
	"pos-petshop-multitenant/internal/models"
	"pos-petshop-multitenant/internal/repositories"
)

type AuthHandler struct {
	repo *repositories.AuthRepository
	cfg  *config.Config
}

func NewAuthHandler(repo *repositories.AuthRepository, cfg *config.Config) *AuthHandler {
	return &AuthHandler{repo: repo, cfg: cfg}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	// Check if email exists
	exists, _ := h.repo.EmailExists(req.Email)
	if exists {
		c.JSON(http.StatusConflict, models.APIResponse{Success: false, Error: "Email already registered"})
		return
	}

	// Check if username exists
	exists, _ = h.repo.UsernameExists(req.Username)
	if exists {
		c.JSON(http.StatusConflict, models.APIResponse{Success: false, Error: "Username already taken"})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to hash password"})
		return
	}

	// 1. Create tenant
	tenant := &models.Tenant{Name: req.TenantName, Email: req.Email, Phone: req.Phone}
	if err := h.repo.CreateTenant(tenant); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create tenant: " + err.Error()})
		return
	}

	// 2. Create default branch
	branch := &models.Branch{TenantID: tenant.ID, Name: "Cabang Utama", Address: "-", Phone: req.Phone}
	if err := h.repo.CreateBranch(branch); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create default branch"})
		return
	}

	// 3. Create owner role with all permissions
	ownerRole := &models.Role{TenantID: tenant.ID, Name: "Owner", IsDefault: false}
	if err := h.repo.CreateRole(ownerRole); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create owner role"})
		return
	}
	if err := h.repo.AssignAllPermissionsToRole(ownerRole.ID); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to assign permissions to owner role"})
		return
	}

	// 4. Create default kasir role with limited permissions
	kasirRole := &models.Role{TenantID: tenant.ID, Name: "Kasir", IsDefault: true}
	if err := h.repo.CreateRole(kasirRole); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create kasir role"})
		return
	}
	if err := h.repo.AssignDefaultCashierPermissions(kasirRole.ID); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to assign kasir permissions"})
		return
	}

	// 5. Create owner user
	ownerUser := &models.User{
		TenantID:     tenant.ID,
		BranchID:     branch.ID,
		RoleID:       ownerRole.ID,
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
		IsOwner:      true,
	}
	if err := h.repo.CreateUser(ownerUser); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create owner user"})
		return
	}

	// 6. Create default kasir user
	kasirHash, _ := bcrypt.GenerateFromPassword([]byte("kasir123"), bcrypt.DefaultCost)
	kasirUser := &models.User{
		TenantID:     tenant.ID,
		BranchID:     branch.ID,
		RoleID:       kasirRole.ID,
		Username:     req.Username + "_kasir",
		Email:        "",
		PasswordHash: string(kasirHash),
		FullName:     "Kasir Default",
		IsOwner:      false,
	}
	h.repo.CreateUser(kasirUser)

	// Generate tokens
	accessToken, _ := h.generateAccessToken(ownerUser)
	refreshToken, _ := h.generateRefreshToken(ownerUser)

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Registration successful",
		Data: models.AuthResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			User:         *ownerUser,
		},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	user, err := h.repo.GetUserByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{Success: false, Error: "Invalid username or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{Success: false, Error: "Invalid username or password"})
		return
	}

	accessToken, _ := h.generateAccessToken(user)
	refreshToken, _ := h.generateRefreshToken(user)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: models.AuthResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			User:         *user,
		},
	})
}

func (h *AuthHandler) GetMe(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.repo.GetUserByID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "User not found"})
		return
	}

	// Get permissions
	perms, _ := h.repo.GetUserPermissions(user.RoleID)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: gin.H{
			"user":        user,
			"permissions": perms,
		},
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: "Refresh token required"})
		return
	}

	claims := &middleware.Claims{}
	token, err := jwt.ParseWithClaims(body.RefreshToken, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(h.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, models.APIResponse{Success: false, Error: "Invalid refresh token"})
		return
	}

	user, err := h.repo.GetUserByID(claims.UserID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{Success: false, Error: "User not found"})
		return
	}

	accessToken, _ := h.generateAccessToken(user)
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    gin.H{"access_token": accessToken},
	})
}

func (h *AuthHandler) generateAccessToken(user *models.User) (string, error) {
	claims := middleware.Claims{
		UserID:   user.ID,
		TenantID: user.TenantID,
		BranchID: user.BranchID,
		RoleID:   user.RoleID,
		IsOwner:  user.IsOwner,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(h.cfg.JWTExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return middleware.GenerateToken(h.cfg, claims)
}

func (h *AuthHandler) generateRefreshToken(user *models.User) (string, error) {
	claims := middleware.Claims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(h.cfg.RefreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return middleware.GenerateToken(h.cfg, claims)
}
