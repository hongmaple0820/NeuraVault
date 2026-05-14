package handler

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/config"
	"github.com/neuravault/backend/internal/database"
	"github.com/neuravault/backend/internal/middleware"
	"github.com/neuravault/backend/internal/pkg/storage"
	"github.com/neuravault/backend/internal/service"
	"github.com/neuravault/backend/internal/utils"
	"gorm.io/gorm"
)

var (
	localDB             *gorm.DB
	userService         *service.UserService
	moderationService   *service.ContentModerationService
	tradeService        *service.TradeService
	assetService        *service.AssetService
	searchService       *service.SearchService
	notificationService *service.NotificationService
	reviewService       *service.ReviewService
	paymentService      *service.PaymentService
	tokenBlacklist      *utils.TokenBlacklist
)

func NewRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// 初始化数据库
	var err error
	localDB, err = database.Connect(cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}

	// 初始化服务
	userService = service.NewUserService(localDB)
	moderationService = service.NewContentModerationService(localDB)
	tradeService = service.NewTradeService(localDB)
	searchService = service.NewSearchService(localDB, nil)
	notificationService = service.NewNotificationService(localDB)
	reviewService = service.NewReviewService(localDB)
	paymentService = service.NewPaymentService(localDB)

	// 初始化Token黑名单（使用Redis）
	if cfg.RedisURL != "" {
		tokenBlacklist, err = utils.NewTokenBlacklist(cfg.RedisURL)
		if err != nil {
			// Redis连接失败不影响基本功能，记录日志即可
			gin.DefaultWriter.Write([]byte("Warning: Failed to initialize token blacklist: " + err.Error() + "\n"))
		}
	}

	// 初始化存储服务
	var fileStorage storage.FileStorage
	if cfg.StorageType == "minio" {
		fileStorage, err = storage.NewMinIOStorage(
			cfg.MinIO.Endpoint,
			cfg.MinIO.AccessKey,
			cfg.MinIO.SecretKey,
			cfg.MinIO.Bucket,
			cfg.MinIO.UseSSL,
		)
	} else {
		uploadDir := "./uploads"
		os.MkdirAll(uploadDir, 0755)
		fileStorage = storage.NewLocalStorage(uploadDir)
	}

	assetService = service.NewAssetService(localDB, fileStorage)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "NeuraVault API is running",
		})
	})

	// 应用XSS防护中间件
	r.Use(middleware.XSSProtection())
	// 应用错误处理中间件
	r.Use(middleware.ErrorHandler())

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 认证路由
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handleRegister)
			auth.POST("/login", handleLogin)
			auth.POST("/logout", middleware.Auth(), handleLogout)
			auth.POST("/refresh", handleRefreshToken)
		}

		// 用户路由
		users := v1.Group("/users")
		users.Use(middleware.Auth())
		{
			users.GET("/profile", handleGetProfile)
			users.PUT("/profile", handleUpdateProfile)
			users.GET("/assets", handleGetUserAssets)
			users.POST("/withdraw", handleCreateWithdrawal)
		}

		// 资源路由
		assets := v1.Group("/assets")
		{
			assets.GET("", handleListAssets)
			assets.GET("/:id", handleGetAsset)
			assets.GET("/search", handleSearchAssets)
			assets.GET("/suggestions", handleGetSuggestions)
			assets.GET("/hot-searches", handleGetHotSearches)

			// 需要认证
			assets.PUT("/:id", middleware.Auth(), handleUpdateAsset)
			assets.DELETE("/:id", middleware.Auth(), handleDeleteAsset)
			assets.POST("/upload", middleware.Auth(), handleUploadAsset)
			assets.POST("/:id/download", middleware.Auth(), handleDownloadAsset)
			assets.POST("/:id/like", middleware.Auth(), handleLikeAsset)
		}

		// 审核路由 (需要管理员权限)
		review := v1.Group("/review")
		review.Use(middleware.Auth(), middleware.RBAC("admin", "moderator"))
		{
			review.GET("/pending", handleGetPendingAssets)
			review.POST("/:id/approve", handleApproveAsset)
			review.POST("/:id/reject", handleRejectAsset)
		}

		// 通知路由
		notifications := v1.Group("/notifications")
		notifications.Use(middleware.Auth())
		{
			notifications.GET("", handleGetNotifications)
			notifications.POST("/:id/read", handleMarkAsRead)
			notifications.POST("/read-all", handleMarkAllAsRead)
			notifications.GET("/unread-count", handleGetUnreadCount)
		}

		// 评论路由
		reviews := v1.Group("/reviews")
		reviews.Use(middleware.Auth())
		{
			reviews.GET("/assets/:asset_id", handleGetReviews)
			reviews.POST("/assets/:asset_id", handleCreateReview)
			reviews.GET("/assets/:asset_id/stats", handleGetReviewStats)
			reviews.DELETE("/:review_id", handleDeleteReview)
			reviews.POST("/:review_id/vote", handleVoteReview)
			reviews.POST("/:review_id/report", handleReportReview)
		}

		// 支付路由
		payments := v1.Group("/payments")
		{
			payments.GET("/packages", handleGetPaymentPackages)
			payments.POST("/order", middleware.Auth(), handleCreatePaymentOrder)
			payments.GET("/verify", middleware.Auth(), handleVerifyPayment)
			payments.GET("/history", middleware.Auth(), handleGetPaymentHistory)
		}

		// 管理后台路由
		admin := v1.Group("/admin")
		admin.Use(middleware.Auth(), middleware.RBAC("admin"))
		{
			admin.GET("/dashboard", handleGetDashboard)
			admin.GET("/users", handleGetUsers)
			admin.PUT("/users/:id", handleUpdateUser)
			admin.POST("/users/:id/credits", handleAdjustCredits)
		}
	}

	return r
}

// 辅助函数：获取项目根目录
func getProjectRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}