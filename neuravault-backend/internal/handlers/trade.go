package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/models"
	"github.com/neuravault/backend/internal/services"
	"github.com/neuravault/backend/pkg/api"
	"gorm.io/gorm"
)

type TradeHandler struct {
	db             *gorm.DB
	storageService services.StorageService
}

func NewTradeHandler(db *gorm.DB, storage services.StorageService) *TradeHandler {
	return &TradeHandler{
		db:             db,
		storageService: storage,
	}
}

// DownloadAsset 下载资源
func (h *TradeHandler) DownloadAsset(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)
	assetID := c.Param("id")

	// 1. 查询资源信息
	var asset models.Asset
	if err := h.db.First(&asset, assetID).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"资源不存在",
			err.Error(),
		))
		return
	}

	// 2. 检查资源状态
	if asset.Status != "approved" {
		c.JSON(http.StatusForbidden, api.NewErrorResponse(
			"FORBIDDEN",
			"资源未审核或已下架",
			nil,
		))
		return
	}

	// 3. 查询用户信息
	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"用户不存在",
			err.Error(),
		))
		return
	}

	// 4. 检查余额
	if user.CreditBalance < asset.PriceCredits {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"INSUFFICIENT_BALANCE",
			"积分余额不足",
			gin.H{
				"required": asset.PriceCredits,
				"balance":  user.CreditBalance,
			},
		))
		return
	}

	// 5. 开启事务
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 6. 扣除用户积分
	user.CreditBalance -= asset.PriceCredits
	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"扣除积分失败",
			err.Error(),
		))
		return
	}

	// 7. 计算创作者分成（根据等级 50-80%）
	shareRate := 0.5 // 默认 50%
	if asset.CreatorID != userID {
		var creator models.User
		if err := tx.First(&creator, asset.CreatorID).Error; err == nil {
			switch creator.CreatorLevel {
			case 1:
				shareRate = 0.5
			case 2:
				shareRate = 0.5
			case 3:
				shareRate = 0.6
			case 4:
				shareRate = 0.7
			case 5:
				shareRate = 0.8
			}
		}
	}

	creatorEarnings := int(float64(asset.PriceCredits) * shareRate)
	platformFee := asset.PriceCredits - creatorEarnings

	// 8. 增加创作者待结算收益
	if err := tx.Model(&models.User{}).Where("id = ?", asset.CreatorID).Update("total_earned", gorm.Expr("total_earned + ?", creatorEarnings)).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"更新收益失败",
			err.Error(),
		))
		return
	}

	// 9. 记录交易流水
	transaction := models.Transaction{
		UserID:         userID,
		Type:           "spend",
		Amount:         asset.PriceCredits,
		BalanceBefore:  user.CreditBalance + asset.PriceCredits,
		BalanceAfter:   user.CreditBalance,
		RelatedAssetID: &asset.ID,
		Description:    "下载资源：" + asset.Title,
		Status:         "completed",
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"记录交易失败",
			err.Error(),
		))
		return
	}

	// 10. 记录下载记录
	download := models.Download{
		UserID:          userID,
		AssetID:         asset.ID,
		CreditsPaid:     asset.PriceCredits,
		CreatorEarnings: creatorEarnings,
		PlatformFee:     platformFee,
		DownloadURL:     asset.FileURL,
	}
	if err := tx.Create(&download).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"记录下载失败",
			err.Error(),
		))
		return
	}

	// 11. 增加资源下载计数
	if err := tx.Model(&asset).Update("download_count", gorm.Expr("download_count + 1")).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"更新下载计数失败",
			err.Error(),
		))
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"提交交易失败",
			err.Error(),
		))
		return
	}

	// 12. 生成下载链接
	downloadURL := asset.FileURL

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"下载成功",
		gin.H{
			"download_url": downloadURL,
			"credits_used": asset.PriceCredits,
			"asset_id":     asset.ID,
		},
	))
}

// GetTransactions 获取交易记录
func (h *TradeHandler) GetTransactions(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var transactions []models.Transaction
	h.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(50).Find(&transactions)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"交易记录获取成功",
		transactions,
	))
}

// GetEarnings 获取收益统计
func (h *TradeHandler) GetEarnings(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"用户不存在",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"收益信息获取成功",
		gin.H{
			"total_earned":   user.TotalEarned,
			"credit_balance": user.CreditBalance,
			"creator_level":  user.CreatorLevel,
		},
	))
}
