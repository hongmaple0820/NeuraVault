package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"github.com/neuravault/backend/internal/model"
	"gorm.io/gorm"
)

// ContentModerationService 内容审核服务
type ContentModerationService struct {
	db *gorm.DB
	nsfwAPIURL     string
	violenceAPIURL string
	textAPIURL     string
}

// NewContentModerationService 创建内容审核服务
func NewContentModerationService(db *gorm.DB) *ContentModerationService {
	return &ContentModerationService{
		db: db,
		// 可以使用第三方 API 或自建模型
		nsfwAPIURL:     "",
		violenceAPIURL: "",
		textAPIURL:     "",
	}
}

// ModerateAsset 审核资源
func (s *ContentModerationService) ModerateAsset(ctx context.Context, asset *model.Asset, file multipart.File) (*ModerationResult, error) {
	result := &ModerationResult{
		Passed: true,
		Scores: make(map[string]float64),
	}

	// 1. NSFW 检测
	nsfwScore, err := s.detectNSFW(ctx, file)
	if err != nil {
		return nil, err
	}
	result.Scores["nsfw"] = nsfwScore
	
	if nsfwScore > 0.8 {
		result.Passed = false
		result.Reason = "包含不适当内容"
		return result, nil
	}

	// 2. 暴力内容检测
	violenceScore, err := s.detectViolence(ctx, file)
	if err != nil {
		return nil, err
	}
	result.Scores["violence"] = violenceScore
	
	if violenceScore > 0.8 {
		result.Passed = false
		result.Reason = "包含暴力内容"
		return result, nil
	}

	// 3. 文本内容审核 (标题、描述)
	textIssues, err := s.moderateText(asset.Title + " " + asset.Description)
	if err != nil {
		return nil, err
	}
	
	if len(textIssues) > 0 {
		result.Passed = false
		result.Reason = fmt.Sprintf("文本包含敏感内容：%s", strings.Join(textIssues, ", "))
		return result, nil
	}

	// 4. 文件病毒扫描 (简化版，实际应使用 ClamAV)
	// isClean, err := s.scanVirus(file)
	// if err != nil || !isClean {
	// 	result.Passed = false
	// 	result.Reason = "文件可能包含病毒"
	// 	return result, nil
	// }

	return result, nil
}

// detectNSFW 检测 NSFW 内容
func (s *ContentModerationService) detectNSFW(ctx context.Context, file multipart.File) (float64, error) {
	// 简化实现：读取文件头进行简单判断
	// 实际应调用第三方 API 或使用本地 ML 模型
	
	header := make([]byte, 512)
	_, err := file.Read(header)
	if err != nil {
		return 0, err
	}
	
	// 重置文件指针
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return 0, err
	}
	
	// TODO: 调用 NSFW 检测 API
	// 这里返回 0 表示安全
	return 0.0, nil
}

// detectViolence 检测暴力内容
func (s *ContentModerationService) detectViolence(ctx context.Context, file multipart.File) (float64, error) {
	// 简化实现
	// 实际应调用第三方 API 或使用本地 ML 模型
	
	header := make([]byte, 512)
	_, err := file.Read(header)
	if err != nil {
		return 0, err
	}
	
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return 0, err
	}
	
	// TODO: 调用暴力内容检测 API
	return 0.0, nil
}

// moderateText 文本内容审核
func (s *ContentModerationService) moderateText(text string) ([]string, error) {
	issues := []string{}
	
	// 敏感词库 (简化版，实际应从数据库或配置文件加载)
	sensitiveWords := []string{
		"敏感词 1",
		"敏感词 2",
	}
	
	for _, word := range sensitiveWords {
		if strings.Contains(strings.ToLower(text), strings.ToLower(word)) {
			issues = append(issues, "包含敏感词")
			break
		}
	}
	
	return issues, nil
}

// scanVirus 病毒扫描
func (s *ContentModerationService) scanVirus(file multipart.File) (bool, error) {
	// 简化实现
	// 实际应使用 ClamAV 或其他杀毒引擎
	
	// 读取文件内容
	data, err := io.ReadAll(file)
	if err != nil {
		return false, err
	}
	
	// 简单检查文件是否包含可疑内容
	// 这里只是示例，实际需要更复杂的检测逻辑
	suspiciousSignatures := [][]byte{
		[]byte("MZ"), // Windows 可执行文件头
	}
	
	for _, sig := range suspiciousSignatures {
		if len(data) >= len(sig) && string(data[:len(sig)]) == string(sig) {
			return false, nil
		}
	}
	
	return true, nil
}

// ApproveAsset 通过审核
func (s *ContentModerationService) ApproveAsset(assetID int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var asset model.Asset
		if err := tx.First(&asset, assetID).Error; err != nil {
			return err
		}
		
		// 更新状态
		asset.Status = "approved"
		now := time.Now()
		asset.PublishedAt = &now
		
		if err := tx.Save(&asset).Error; err != nil {
			return err
		}
		
		// 发放上传奖励 (10 积分)
		var creator model.User
		if err := tx.First(&creator, asset.CreatorID).Error; err != nil {
			return err
		}
		
		creator.CreditBalance += 10
		
		// 创建交易记录
		transaction := &model.Transaction{
			UserID:        creator.ID,
			Type:          "earn",
			Amount:        10,
			BalanceBefore: creator.CreditBalance - 10,
			BalanceAfter:  creator.CreditBalance,
			Description:   "资源上传奖励",
			Status:        "completed",
		}
		
		if err := tx.Create(transaction).Error; err != nil {
			return err
		}
		
		return tx.Save(&creator).Error
	})
}

// RejectAsset 拒绝审核
func (s *ContentModerationService) RejectAsset(assetID int64, reason string) error {
	return s.db.Model(&model.Asset{}).Where("id = ?", assetID).Updates(map[string]interface{}{
		"status":          "rejected",
		"reject_reason":   reason,
	}).Error
}

// GetPendingAssets 获取待审核资源列表
func (s *ContentModerationService) GetPendingAssets(page, pageSize int) (*ListAssetsResponse, error) {
	query := s.db.Model(&model.Asset{}).Preload("Creator").Where("status = ?", "pending")
	
	var total int64
	query.Count(&total)
	
	var assets []model.Asset
	offset := (page - 1) * pageSize
	query.Offset(offset).Limit(pageSize).Order("created_at ASC").Find(&assets)
	
	return &ListAssetsResponse{
		List:     assets,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// ModerationResult 审核结果
type ModerationResult struct {
	Passed bool
	Reason string
	Scores map[string]float64
}

func getNowTime() time.Time {
	return time.Now()
}
