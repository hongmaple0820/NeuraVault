package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/models"
	"github.com/neuravault/backend/pkg/api"
	"gorm.io/gorm"
)

type AssetHandler struct {
	db  *gorm.DB
	cfg interface{}
}

func NewAssetHandler(db *gorm.DB, cfg interface{}) *AssetHandler {
	return &AssetHandler{
		db:  db,
		cfg: cfg,
	}
}

// ListAssets 获取资源列表
func (h *AssetHandler) ListAssets(c *gin.Context) {
	page := 1
	pageSize := 20

	var assets []models.Asset
	h.db.Preload("Creator").Order("created_at DESC").Find(&assets)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Assets retrieved successfully",
		gin.H{
			"assets":    assets,
			"page":      page,
			"page_size": pageSize,
			"total":     len(assets),
		},
	))
}

// GetAsset 获取资源详情
func (h *AssetHandler) GetAsset(c *gin.Context) {
	id := c.Param("id")

	var asset models.Asset
	if err := h.db.Preload("Creator").First(&asset, id).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"Asset not found",
			err.Error(),
		))
		return
	}

	// 增加浏览量
	h.db.Model(&asset).Update("view_count", asset.ViewCount+1)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Asset retrieved successfully",
		asset,
	))
}

// CreateAsset 创建资源
func (h *AssetHandler) CreateAsset(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var input struct {
		Title        string   `json:"title" binding:"required,min=5,max=100"`
		Description  string   `json:"description" binding:"required,min=10,max=1000"`
		AssetType    string   `json:"asset_type" binding:"required,oneof=image video audio 3d prompt"`
		CategoryID   int64    `json:"category_id"`
		Tags         []string `json:"tags"`
		FileURL      string   `json:"file_url" binding:"required"`
		FileSize     int64    `json:"file_size"`
		FileFormat   string   `json:"file_format"`
		PriceCredits int      `json:"price_credits" binding:"required,min=1"`
		LicenseType  string   `json:"license_type" binding:"required,oneof=personal commercial exclusive free"`
		ModelUsed    string   `json:"ai_model_used"`
		PromptUsed   string   `json:"prompt_used"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	asset := models.Asset{
		CreatorID:    userID,
		Title:        input.Title,
		Description:  input.Description,
		AssetType:    input.AssetType,
		CategoryID:   input.CategoryID,
		Tags:         "", // TODO: Convert to JSON
		FileURL:      input.FileURL,
		FileSize:     input.FileSize,
		FileFormat:   input.FileFormat,
		PriceCredits: input.PriceCredits,
		LicenseType:  input.LicenseType,
		ModelUsed:    input.ModelUsed,
		PromptUsed:   input.PromptUsed,
		Status:       "pending",
	}

	if err := h.db.Create(&asset).Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to create asset",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, api.NewSuccessResponse(
		"ASSET_CREATED",
		"Asset created successfully, waiting for review",
		asset,
	))
}

// UpdateAsset 更新资源
func (h *AssetHandler) UpdateAsset(c *gin.Context) {
	id := c.Param("id")
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var asset models.Asset
	if err := h.db.First(&asset, id).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"Asset not found",
			err.Error(),
		))
		return
	}

	// 检查权限
	if asset.CreatorID != userID {
		c.JSON(http.StatusForbidden, api.NewErrorResponse(
			"FORBIDDEN",
			"You can only update your own assets",
			nil,
		))
		return
	}

	var input struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		PriceCredits int    `json:"price_credits"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	updates := make(map[string]interface{})
	if input.Title != "" {
		updates["title"] = input.Title
	}
	if input.Description != "" {
		updates["description"] = input.Description
	}
	if input.PriceCredits > 0 {
		updates["price_credits"] = input.PriceCredits
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"No updates provided",
			nil,
		))
		return
	}

	if err := h.db.Model(&asset).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to update asset",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Asset updated successfully",
		asset,
	))
}

// DeleteAsset 删除资源
func (h *AssetHandler) DeleteAsset(c *gin.Context) {
	id := c.Param("id")
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var asset models.Asset
	if err := h.db.First(&asset, id).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"Asset not found",
			err.Error(),
		))
		return
	}

	// 检查权限
	if asset.CreatorID != userID {
		c.JSON(http.StatusForbidden, api.NewErrorResponse(
			"FORBIDDEN",
			"You can only delete your own assets",
			nil,
		))
		return
	}

	if err := h.db.Delete(&asset).Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to delete asset",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Asset deleted successfully",
		nil,
	))
}

// GetUploadURL 获取上传 URL
func (h *AssetHandler) GetUploadURL(c *gin.Context) {
	var input struct {
		Filename    string `json:"filename" binding:"required"`
		ContentType string `json:"content_type" binding:"required"`
		AssetType   string `json:"asset_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	// TODO: Implement MinIO/Local storage upload URL generation
	// For now, return a mock URL
	uploadURL := "http://localhost:8080/uploads/" + input.Filename
	fileURL := uploadURL

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Upload URL generated",
		gin.H{
			"upload_url": uploadURL,
			"file_url":   fileURL,
		},
	))
}
