package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/neuravault/backend/internal/model"
	"gorm.io/gorm"
)

// TradeService 交易服务
type TradeService struct {
	db *gorm.DB
}

// NewTradeService 创建交易服务
func NewTradeService(db *gorm.DB) *TradeService {
	return &TradeService{
		db: db,
	}
}

// DownloadAsset 下载资源 (核心交易逻辑)
func (s *TradeService) DownloadAsset(ctx context.Context, userID int64, assetID int64) (*DownloadInfo, error) {
	var downloadInfo *DownloadInfo
	
	return downloadInfo, s.db.Transaction(func(tx *gorm.DB) error {
		// 1. 查询资源信息 (加锁)
		var asset model.Asset
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&asset, assetID).Error; err != nil {
			return errors.New("asset not found")
		}

		// 检查资源状态
		if asset.Status != "approved" {
			return errors.New("asset not approved")
		}

		// 2. 查询用户余额 (加锁)
		var user model.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, userID).Error; err != nil {
			return errors.New("user not found")
		}

		// 3. 检查是否已购买
		var existingDownload model.Download
		err := tx.Where("user_id = ? AND asset_id = ?", userID, assetID).First(&existingDownload).Error
		if err == nil {
			// 已购买，直接返回
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// 4. 余额校验
		if user.CreditBalance < asset.PriceCredits {
			return errors.New("insufficient balance")
		}

		// 5. 查询创作者信息
		var creator model.User
		if err := tx.First(&creator, asset.CreatorID).Error; err != nil {
			return errors.New("creator not found")
		}

		// 6. 计算分成 (根据创作者等级)
		creatorSharePercent := getCreatorSharePercent(creator.CreatorLevel)
		creatorShare := int(float64(asset.PriceCredits) * creatorSharePercent)
		platformFee := asset.PriceCredits - creatorShare

		// 7. 扣除用户积分
		user.CreditBalance -= asset.PriceCredits

		// 8. 给创作者增加待结算收益
		creator.CreditBalance += creatorShare

		// 8. 记录交易流水
		transaction := &model.Transaction{
			UserID:         userID,
			Type:           "spend",
			Amount:         asset.PriceCredits,
			BalanceBefore:  user.CreditBalance + asset.PriceCredits,
			BalanceAfter:   user.CreditBalance,
			RelatedAssetID: assetID,
			RelatedUserID:  creator.ID,
			Description:    fmt.Sprintf("购买资源: %s", asset.Title),
			Status:         "completed",
		}
		if err := tx.Create(transaction).Error; err != nil {
			return err
		}

		// 9. 记录下载
		download := &model.Download{
			UserID:          userID,
			AssetID:         assetID,
			CreditsPaid:     asset.PriceCredits,
			CreatorEarnings: creatorShare,
			PlatformFee:     platformFee,
			DownloadURL:     asset.FileURL,
		}
		if err := tx.Create(download).Error; err != nil {
			return err
		}

		// 10. 增加资源下载计数
		asset.DownloadCount++

		// 11. 保存用户和创作者余额
		if err := tx.Save(&user).Error; err != nil {
			return err
		}
		if err := tx.Save(&creator).Error; err != nil {
			return err
		}
		if err := tx.Save(&asset).Error; err != nil {
			return err
		}

		// 12. 设置下载信息
		downloadInfo = &DownloadInfo{
			DownloadURL: asset.FileURL,
			ExpiresAt:   time.Now().Add(24 * time.Hour),
		}

		return nil
	})
}

// getCreatorSharePercent 根据创作者等级获取分成比例
func getCreatorSharePercent(level int) float64 {
	switch level {
	case 1:
		return 0.50 // L1: 50%
	case 2:
		return 0.60 // L2: 60%
	case 3:
		return 0.70 // L3: 70%
	case 4:
		return 0.80 // L4: 80%
	default:
		return 0.50
	}
}

// DownloadInfo 下载信息
type DownloadInfo struct {
	DownloadURL string `json:"download_url"`
	ExpiresAt   time.Time `json:"expires_at"`
}
