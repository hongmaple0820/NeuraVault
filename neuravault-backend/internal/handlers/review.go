package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/models"
	"github.com/neuravault/backend/pkg/api"
	"gorm.io/gorm"
)

type ReviewHandler struct {
	db *gorm.DB
}

func NewReviewHandler(db *gorm.DB) *ReviewHandler {
	return &ReviewHandler{db: db}
}

// GetPendingReviews 获取待审核列表
func (h *ReviewHandler) GetPendingReviews(c *gin.Context) {
	page := 1
	pageSize := 20

	var assets []models.Asset
	var total int64

	h.db.Model(&models.Asset{}).Where("status = ?", "pending").Count(&total)

	h.db.Preload("Creator").
		Where("status = ?", "pending").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&assets)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"待审核列表获取成功",
		gin.H{
			"assets":    assets,
			"page":      page,
			"page_size": pageSize,
			"total":     total,
		},
	))
}

// ApproveAsset 审核通过
func (h *ReviewHandler) ApproveAsset(c *gin.Context) {
	reviewerIDRaw, _ := c.Get("user_id")
	reviewerID := reviewerIDRaw.(int64)
	assetID := c.Param("id")

	var input struct {
		Reason        string  `json:"reason"`
		NSFWScore     float64 `json:"nsfw_score"`
		ViolenceScore float64 `json:"violence_score"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	// 开启事务
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 查询资源
	var asset models.Asset
	if err := tx.First(&asset, assetID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"资源不存在",
			err.Error(),
		))
		return
	}

	if asset.Status != "pending" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"INVALID_STATUS",
			"只有待审核的资源可以审批",
			gin.H{
				"current_status": asset.Status,
			},
		))
		return
	}

	// 更新资源状态
	now := time.Now()
	asset.Status = "approved"
	asset.PublishedAt = &now

	if err := tx.Save(&asset).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to update asset",
			err.Error(),
		))
		return
	}

	// 创建审核记录
	review := models.Review{
		AssetID:       asset.ID,
		ReviewerID:    reviewerID,
		Action:        "approve",
		Reason:        input.Reason,
		NSFWScore:     input.NSFWScore,
		ViolenceScore: input.ViolenceScore,
	}

	if err := tx.Create(&review).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to create review",
			err.Error(),
		))
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to commit transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"资源已审核通过",
		asset,
	))
}

// RejectAsset 审核拒绝
func (h *ReviewHandler) RejectAsset(c *gin.Context) {
	reviewerIDRaw, _ := c.Get("user_id")
	reviewerID := reviewerIDRaw.(int64)
	assetID := c.Param("id")

	var input struct {
		Reason string `json:"reason" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	// 开启事务
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 查询资源
	var asset models.Asset
	if err := tx.First(&asset, assetID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"资源不存在",
			err.Error(),
		))
		return
	}

	if asset.Status != "pending" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"INVALID_STATUS",
			"只有待审核的资源可以拒绝",
			gin.H{
				"current_status": asset.Status,
			},
		))
		return
	}

	// 更新资源状态
	asset.Status = "rejected"
	asset.RejectReason = input.Reason

	if err := tx.Save(&asset).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to update asset",
			err.Error(),
		))
		return
	}

	// 创建审核记录
	review := models.Review{
		AssetID:    asset.ID,
		ReviewerID: reviewerID,
		Action:     "reject",
		Reason:     input.Reason,
	}

	if err := tx.Create(&review).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to create review",
			err.Error(),
		))
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to commit transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"资源已拒绝",
		asset,
	))
}

// GetReviewHistory 获取审核历史
func (h *ReviewHandler) GetReviewHistory(c *gin.Context) {
	assetID := c.Param("id")

	var reviews []models.Review
	h.db.Where("asset_id = ?", assetID).
		Order("created_at DESC").
		Find(&reviews)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"审核历史获取成功",
		gin.H{
			"reviews": reviews,
			"total":   len(reviews),
		},
	))
}
