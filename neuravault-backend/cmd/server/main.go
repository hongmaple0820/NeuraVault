package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/neuravault/backend/internal/config"
	"github.com/neuravault/backend/internal/database"
	"github.com/neuravault/backend/internal/handlers"
	"github.com/neuravault/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := database.InitDatabase(cfg.Database.URL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 运行数据库迁移
	if err := database.Migrate(db.DB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 注册中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.RateLimit())

	// 初始化 JWT 中间件
	middleware.InitJWT(cfg.JWT.SecretKey)

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"version": "1.0.0",
		})
	})

	// 注册路由
	setupRoutes(r, db, cfg)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	// 优雅关闭
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		log.Println("Shutting down server...")
		if err := srv.Shutdown(context.Background()); err != nil {
			log.Fatalf("Server forced to shutdown: %v", err)
		}
	}()

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}

	log.Println("Server stopped")
}

func setupRoutes(r *gin.Engine, db *database.DB, cfg *config.Config) {
	// API v1 路由组
	v1 := r.Group("/api/v1")

	// 认证路由
	auth := v1.Group("/auth")
	{
		authHandler := handlers.NewAuthHandler(db.DB, cfg.JWT.SecretKey)
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", middleware.Auth(), authHandler.GetProfile)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	// 用户路由
	users := v1.Group("/users")
	users.Use(middleware.Auth())
	{
		users.GET("/profile", handlers.NewUserHandler(db.DB).GetProfile)
		users.PUT("/profile", handlers.NewUserHandler(db.DB).UpdateProfile)
		users.GET("/credits", handlers.NewUserHandler(db.DB).GetCredits)
	}

	// 资源路由
	assets := v1.Group("/assets")
	{
		assetHandler := handlers.NewAssetHandler(db.DB, cfg)
		assets.GET("", assetHandler.ListAssets)
		assets.GET("/:id", assetHandler.GetAsset)
		assets.POST("", middleware.Auth(), middleware.CreatorRequired(), assetHandler.CreateAsset)
		assets.PUT("/:id", middleware.Auth(), assetHandler.UpdateAsset)
		assets.DELETE("/:id", middleware.Auth(), assetHandler.DeleteAsset)
		assets.POST("/upload-url", middleware.Auth(), assetHandler.GetUploadURL)
	}
	
	// 下载路由（需要认证）
	download := v1.Group("")
	download.Use(middleware.Auth())
	{
		tradeHandler := handlers.NewTradeHandler(db.DB, nil)
		download.POST("/assets/:id/download", tradeHandler.DownloadAsset)
	}
	
	// 交易记录路由（需要认证）
	transactions := v1.Group("/transactions")
	transactions.Use(middleware.Auth())
	{
		tradeHandler := handlers.NewTradeHandler(db.DB, nil)
		transactions.GET("", tradeHandler.GetTransactions)
	}
	
	// 收益路由（需要认证）
	earnings := v1.Group("/earnings")
	earnings.Use(middleware.Auth())
	{
		tradeHandler := handlers.NewTradeHandler(db.DB, nil)
		earnings.GET("", tradeHandler.GetEarnings)
	}
	
	// 提现路由（需要认证）
	withdrawals := v1.Group("/withdrawals")
	withdrawals.Use(middleware.Auth())
	{
		withdrawalHandler := handlers.NewWithdrawalHandler(db.DB)
		withdrawals.POST("", withdrawalHandler.CreateWithdrawal)
		withdrawals.GET("", withdrawalHandler.GetWithdrawals)
	}

	// 管理后台路由
	admin := v1.Group("/admin")
	admin.Use(middleware.Auth(), middleware.AdminRequired())
	{
		adminHandler := handlers.NewAdminHandler(db.DB)
		admin.GET("/dashboard", adminHandler.GetDashboard)
		admin.GET("/users", adminHandler.ListUsers)
		admin.GET("/assets", adminHandler.ListAssets)
		
		// 提现管理
		withdrawalHandler := handlers.NewWithdrawalHandler(db.DB)
		admin.GET("/withdrawals", withdrawalHandler.AdminListWithdrawals)
		admin.POST("/withdrawals/:id/approve", withdrawalHandler.AdminApproveWithdrawal)
		admin.POST("/withdrawals/:id/reject", withdrawalHandler.AdminRejectWithdrawal)
		
		// 审核管理
		reviewHandler := handlers.NewReviewHandler(db.DB)
		admin.GET("/reviews/pending", reviewHandler.GetPendingReviews)
		admin.POST("/reviews/:id/approve", reviewHandler.ApproveAsset)
		admin.POST("/reviews/:id/reject", reviewHandler.RejectAsset)
	}
}
