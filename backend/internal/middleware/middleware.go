package middleware

import (
	"database/sql"
	"net/http"
	"strings"

	"pos-petshop-multitenant/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	BranchID string `json:"branch_id"`
	RoleID   string `json:"role_id"`
	IsOwner  bool   `json:"is_owner"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "Bearer token required"})
			c.Abort()
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Set claims in context
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("branch_id", claims.BranchID)
		c.Set("role_id", claims.RoleID)
		c.Set("is_owner", claims.IsOwner)
		c.Set("username", claims.Username)

		c.Next()
	}
}

func GenerateToken(cfg *config.Config, claims Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

// PermissionMiddleware checks if user has the required permission
func PermissionMiddleware(db *sql.DB, requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		isOwner, _ := c.Get("is_owner")
		if isOwner == true {
			c.Next()
			return
		}

		roleID, _ := c.Get("role_id")
		branchID, _ := c.Get("branch_id")

		// Check if role has the permission (for any branch or specific branch)
		var count int
		err := db.QueryRow(`
			SELECT COUNT(*) FROM role_permissions rp
			JOIN permissions p ON p.id = rp.permission_id
			WHERE rp.role_id = $1 AND p.code = $2
			AND (rp.branch_id IS NULL OR rp.branch_id = $3)
		`, roleID, requiredPermission, branchID).Scan(&count)

		if err != nil || count == 0 {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "Insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// CORSMiddleware handles CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
