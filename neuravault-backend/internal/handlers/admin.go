package handlers

import (
	"net/http"

	"github.com/neuravault/backend/internal/models"
	"github.com/neuravault/backend/pkg/api"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db *gorm.DB
}

func NewAdminHandler(db *gorm.DB) *AdminHandler {
	return &AdminHandler{db: db}
}

// GetDashboard 获取仪表盘数据
func (h *AdminHandler) GetDashboard(c *gin.Context) {
	var stats struct {
		TotalUsers      int64 `json:"total_users"`
		TotalAssets     int64 `json:"total_assets"`
		TotalDownloads  int64 `json:"total_downloads"`
		PendingReviews  int64 `json:"pending_reviews"`
		TotalRevenue    int64 `json:"total_revenue"`
	}

	h.db.Model(&models.User{}).Count(&stats.TotalUsers)
	h.db.Model(&models.Asset{}).Count(&stats.TotalAssets)
	h.db.Model(&models.Download{}).Count(&stats.TotalDownloads)
	h.db.Model(&models.Asset{}).Where("status = ?", "pending").Count(&stats.PendingReviews)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Dashboard data retrieved",
		stats,
	))
}

// ListUsers 获取用户列表
func (h *AdminHandler) ListUsers(c *gin.Context) {
	var users []models.User
	h.db.Find(&users)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Users retrieved",
		users,
	))
}

// ListAssets 获取资源列表
func (h *AdminHandler) ListAssets(c *gin.Context) {
	var assets []models.Asset
	h.db.Preload("Creator").Find(&assets)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Assets retrieved",
		assets,
	))
}
