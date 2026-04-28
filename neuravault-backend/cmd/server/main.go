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
	db, err := database.InitDatabase(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 运行数据库迁移
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 注册中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.RateLimit())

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
		Addr:    ":" + cfg.ServerPort,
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
	log.Printf("Server starting on port %s", cfg.ServerPort)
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
		authHandler := handlers.NewAuthHandler(db, cfg)
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", middleware.Auth(), authHandler.Logout)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/password/reset", authHandler.ResetPassword)
	}

	// 用户路由
	users := v1.Group("/users")
	users.Use(middleware.Auth())
	{
		userHandler := handlers.NewUserHandler(db)
		users.GET("/profile", userHandler.GetProfile)
		users.PUT("/profile", userHandler.UpdateProfile)
		users.GET("/credits", userHandler.GetCredits)
	}

	// 资源路由
	assets := v1.Group("/assets")
	{
		assetHandler := handlers.NewAssetHandler(db, cfg)
		assets.GET("", assetHandler.ListAssets)
		assets.GET("/:id", assetHandler.GetAsset)
		assets.POST("", middleware.Auth(), middleware.CreatorRequired(), assetHandler.CreateAsset)
		assets.PUT("/:id", middleware.Auth(), assetHandler.UpdateAsset)
		assets.DELETE("/:id", middleware.Auth(), assetHandler.DeleteAsset)
		assets.POST("/upload-url", middleware.Auth(), assetHandler.GetUploadURL)
	}

	// 管理后台路由
	admin := v1.Group("/admin")
	admin.Use(middleware.Auth(), middleware.AdminRequired())
	{
		adminHandler := handlers.NewAdminHandler(db)
		admin.GET("/dashboard", adminHandler.GetDashboard)
		admin.GET("/users", adminHandler.ListUsers)
		admin.GET("/assets", adminHandler.ListAssets)
	}
}
