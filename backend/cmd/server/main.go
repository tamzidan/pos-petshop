package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"pos-petshop-multitenant/internal/config"
	"pos-petshop-multitenant/internal/database"
	"pos-petshop-multitenant/internal/handlers"
	"pos-petshop-multitenant/internal/middleware"
	"pos-petshop-multitenant/internal/repositories"
)

func main() {
	cfg := config.Load()

	// Connect to database
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	authRepo := repositories.NewAuthRepository(db)
	branchRepo := repositories.NewBranchRepository(db)
	userRepo := repositories.NewUserRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	productRepo := repositories.NewProductRepository(db)
	inventoryRepo := repositories.NewInventoryRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authRepo, cfg)
	branchHandler := handlers.NewBranchHandler(branchRepo)
	userHandler := handlers.NewUserHandler(userRepo)
	roleHandler := handlers.NewRoleHandler(roleRepo)
	productHandler := handlers.NewProductHandler(productRepo)
	inventoryHandler := handlers.NewInventoryHandler(inventoryRepo)
	transactionHandler := handlers.NewTransactionHandler(transactionRepo, inventoryRepo, productRepo)
	reportHandler := handlers.NewReportHandler(transactionRepo, inventoryRepo)

	// Setup router
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	// Public routes
	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// Auth
		protected.GET("/auth/me", authHandler.GetMe)

		// Branches
		branches := protected.Group("/branches")
		{
			branches.GET("", middleware.PermissionMiddleware(db, "branch.view"), branchHandler.GetAll)
			branches.GET("/:id", middleware.PermissionMiddleware(db, "branch.view"), branchHandler.GetByID)
			branches.POST("", middleware.PermissionMiddleware(db, "branch.create"), branchHandler.Create)
			branches.PUT("/:id", middleware.PermissionMiddleware(db, "branch.update"), branchHandler.Update)
			branches.DELETE("/:id", middleware.PermissionMiddleware(db, "branch.delete"), branchHandler.Delete)
		}

		// Users
		users := protected.Group("/users")
		{
			users.GET("", middleware.PermissionMiddleware(db, "user.view"), userHandler.GetAll)
			users.GET("/:id", middleware.PermissionMiddleware(db, "user.view"), userHandler.GetByID)
			users.POST("", middleware.PermissionMiddleware(db, "user.create"), userHandler.Create)
			users.PUT("/:id", middleware.PermissionMiddleware(db, "user.update"), userHandler.Update)
			users.DELETE("/:id", middleware.PermissionMiddleware(db, "user.delete"), userHandler.Delete)
		}

		// Roles & Permissions
		roles := protected.Group("/roles")
		{
			roles.GET("", middleware.PermissionMiddleware(db, "role.view"), roleHandler.GetAll)
			roles.GET("/:id", middleware.PermissionMiddleware(db, "role.view"), roleHandler.GetByID)
			roles.POST("", middleware.PermissionMiddleware(db, "role.create"), roleHandler.Create)
			roles.PUT("/:id", middleware.PermissionMiddleware(db, "role.update"), roleHandler.Update)
			roles.DELETE("/:id", middleware.PermissionMiddleware(db, "role.delete"), roleHandler.Delete)
			roles.GET("/:id/permissions", middleware.PermissionMiddleware(db, "role.view"), roleHandler.GetPermissions)
			roles.PUT("/:id/permissions", middleware.PermissionMiddleware(db, "role.update"), roleHandler.UpdatePermissions)
		}
		protected.GET("/permissions", roleHandler.GetAllPermissions)

		// Products
		products := protected.Group("/products")
		{
			products.GET("", middleware.PermissionMiddleware(db, "product.view"), productHandler.GetAll)
			products.GET("/categories", middleware.PermissionMiddleware(db, "product.view"), productHandler.GetCategories)
			products.GET("/:id", middleware.PermissionMiddleware(db, "product.view"), productHandler.GetByID)
			products.POST("", middleware.PermissionMiddleware(db, "product.create"), productHandler.Create)
			products.PUT("/:id", middleware.PermissionMiddleware(db, "product.update"), productHandler.Update)
			products.DELETE("/:id", middleware.PermissionMiddleware(db, "product.delete"), productHandler.Delete)
		}

		// Inventory
		inventory := protected.Group("/inventory")
		{
			inventory.GET("/branch/:branchId", middleware.PermissionMiddleware(db, "inventory.view"), inventoryHandler.GetByBranch)
			inventory.GET("/product/:productId", middleware.PermissionMiddleware(db, "inventory.view"), inventoryHandler.GetAllBranches)
			inventory.PUT("/:productId/:branchId", middleware.PermissionMiddleware(db, "inventory.update"), inventoryHandler.UpdateStock)
			inventory.POST("/transfers", middleware.PermissionMiddleware(db, "inventory.transfer"), inventoryHandler.CreateTransfer)
			inventory.GET("/transfers", middleware.PermissionMiddleware(db, "inventory.view"), inventoryHandler.GetTransfers)
			inventory.PUT("/transfers/:id", middleware.PermissionMiddleware(db, "inventory.approve"), inventoryHandler.ApproveTransfer)
		}

		// Transactions
		transactions := protected.Group("/transactions")
		{
			transactions.POST("", middleware.PermissionMiddleware(db, "transaction.create"), transactionHandler.Create)
			transactions.GET("", middleware.PermissionMiddleware(db, "transaction.view"), transactionHandler.GetAll)
			transactions.GET("/:id", middleware.PermissionMiddleware(db, "transaction.view"), transactionHandler.GetByID)
			transactions.PUT("/:id/void", middleware.PermissionMiddleware(db, "transaction.void"), transactionHandler.Void)
		}

		// Sync
		protected.POST("/sync/transactions", transactionHandler.SyncOffline)

		// Reports
		reports := protected.Group("/reports")
		{
			reports.GET("/daily-sales", middleware.PermissionMiddleware(db, "report.sales"), reportHandler.DailySales)
			reports.GET("/top-products", middleware.PermissionMiddleware(db, "report.sales"), reportHandler.TopProducts)
			reports.GET("/revenue", middleware.PermissionMiddleware(db, "report.sales"), reportHandler.Revenue)
			reports.GET("/transactions", middleware.PermissionMiddleware(db, "report.transactions"), reportHandler.TransactionHistory)
			reports.GET("/transfers", middleware.PermissionMiddleware(db, "report.transfers"), reportHandler.TransferHistory)
			reports.GET("/inventory", middleware.PermissionMiddleware(db, "report.inventory"), reportHandler.InventoryReport)
		}
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Printf("Starting server on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
