package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/neuravault/backend/internal/middleware"
	"github.com/neuravault/backend/internal/model"
	"github.com/neuravault/backend/internal/pkg/storage"
	"github.com/neuravault/backend/internal/pkg/validator"
	"gorm.io/gorm"
)

// AssetService 资源服务
type AssetService struct {
	db          *gorm.DB
	storage     storage.FileStorage
	validator   *validator.FileValidator
}

// NewAssetService 创建资源服务
func NewAssetService(db *gorm.DB, storage storage.FileStorage) *AssetService {
	return &AssetService{
		db:        db,
		storage:   storage,
		validator: validator.NewFileValidator(),
	}
}

// CreateAsset 创建资源
func (s *AssetService) CreateAsset(creatorID int64, file multipart.File, filename string, req CreateAssetRequest) (*model.Asset, error) {
	// 验证文件
	if err := s.validator.Validate(file, req.AssetType); err != nil {
		return nil, err
	}

	// 生成存储路径
	ext := filepath.Ext(filename)
	storePath := fmt.Sprintf("assets/%d/%d%s", creatorID, time.Now().UnixNano(), ext)

	// 上传文件
	_, err := s.storage.Upload(file, storePath)
	if err != nil {
		return nil, err
	}

	// 获取文件信息
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}
	
	// 读取文件内容计算大小
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	fileSize := int64(len(content))

	// 创建资源记录（对输入进行XSS清理）
	asset := &model.Asset{
		CreatorID:     creatorID,
		Title:         middleware.SanitizeString(req.Title),
		Description:   middleware.SanitizeString(req.Description),
		AssetType:     req.AssetType,
		CategoryID:    req.CategoryID,
		Tags:          sanitizeTags(req.Tags),
		FileURL:       storePath,
		FileSize:      fileSize,
		FileFormat:    strings.TrimPrefix(ext, "."),
		PriceCredits:  req.PriceCredits,
		LicenseType:   req.LicenseType,
		AIModelUsed:   middleware.SanitizeString(req.AIModelUsed),
		PromptUsed:    middleware.SanitizeString(req.PromptUsed),
		Status:        "pending",
	}

	if err := s.db.Create(asset).Error; err != nil {
		return nil, err
	}

	return asset, nil
}

// GetAssetByID 根据 ID 获取资源
func (s *AssetService) GetAssetByID(id int64) (*model.Asset, error) {
	var asset model.Asset
	if err := s.db.Preload("Creator").First(&asset, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("asset not found")
		}
		return nil, err
	}
	return &asset, nil
}

// ListAssets 获取资源列表
func (s *AssetService) ListAssets(ctx context.Context, req ListAssetsRequest) (*ListAssetsResponse, error) {
	query := s.db.Model(&model.Asset{}).Preload("Creator")

	// 筛选条件
	if req.AssetType != "" {
		query = query.Where("asset_type = ?", req.AssetType)
	}

	if req.CategoryID > 0 {
		query = query.Where("category_id = ?", req.CategoryID)
	}

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	if req.Search != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", 
			"%"+req.Search+"%", "%"+req.Search+"%")
	}

	if req.MinPrice > 0 {
		query = query.Where("price_credits >= ?", req.MinPrice)
	}

	if req.MaxPrice > 0 {
		query = query.Where("price_credits <= ?", req.MaxPrice)
	}

	// 统计总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// 排序
	switch req.SortBy {
	case "created_at":
		if req.SortOrder == "desc" {
			query = query.Order("created_at DESC")
		} else {
			query = query.Order("created_at ASC")
		}
	case "download_count":
		query = query.Order("download_count DESC")
	case "price_credits":
		if req.SortOrder == "desc" {
			query = query.Order("price_credits DESC")
		} else {
			query = query.Order("price_credits ASC")
		}
	default:
		query = query.Order("created_at DESC")
	}

	// 分页
	offset := (req.Page - 1) * req.PageSize
	var assets []model.Asset
	if err := query.Offset(offset).Limit(req.PageSize).Find(&assets).Error; err != nil {
		return nil, err
	}

	return &ListAssetsResponse{
		List:     assets,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// UpdateAsset 更新资源
func (s *AssetService) UpdateAsset(id int64, updates map[string]interface{}) (*model.Asset, error) {
	var asset model.Asset
	if err := s.db.First(&asset, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("asset not found")
		}
		return nil, err
	}

	if err := s.db.Model(&asset).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &asset, nil
}

// DeleteAsset 删除资源
func (s *AssetService) DeleteAsset(id int64) error {
	var asset model.Asset
	if err := s.db.First(&asset, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("asset not found")
		}
		return err
	}

	// 删除文件
	if err := s.storage.Delete(asset.FileURL); err != nil {
		return err
	}

	// 删除记录
	return s.db.Delete(&asset).Error
}

// GetDownloadURL 获取下载 URL
func (s *AssetService) GetDownloadURL(assetID int64, userID int64) (string, error) {
	// 检查用户是否已购买
	var download model.Download
	err := s.db.Where("user_id = ? AND asset_id = ?", userID, assetID).First(&download).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("asset not purchased")
		}
		return "", err
	}

	// 生成临时下载链接
	return s.storage.GetURL(download.DownloadURL, 3600) // 1 小时有效期
}

// IncrementViewCount 增加浏览计数
func (s *AssetService) IncrementViewCount(id int64) error {
	return s.db.Model(&model.Asset{}).Where("id = ?", id).UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

// IncrementDownloadCount 增加下载计数
func (s *AssetService) IncrementDownloadCount(id int64) error {
	return s.db.Model(&model.Asset{}).Where("id = ?", id).UpdateColumn("download_count", gorm.Expr("download_count + 1")).Error
}

// GetCreatorAssets 获取创作者的资源列表
func (s *AssetService) GetCreatorAssets(creatorID int64, page, pageSize int) (*ListAssetsResponse, error) {
	query := s.db.Model(&model.Asset{}).Where("creator_id = ?", creatorID)

	var total int64
	query.Count(&total)

	var assets []model.Asset
	offset := (page - 1) * pageSize
	query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&assets)

	return &ListAssetsResponse{
		List:     assets,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateAssetRequest 创建资源请求
type CreateAssetRequest struct {
	Title        string   `json:"title" binding:"required,min=5,max=100"`
	Description  string   `json:"description" binding:"required,min=10,max=1000"`
	AssetType    string   `json:"asset_type" binding:"required,oneof=image video audio 3d prompt"`
	CategoryID   int64    `json:"category_id"`
	Tags         []string `json:"tags" binding:"required,min=3"`
	PriceCredits int      `json:"price_credits" binding:"required,min=1"`
	LicenseType  string   `json:"license_type" binding:"required,oneof=personal commercial exclusive free"`
	AIModelUsed  string   `json:"ai_model_used"`
	PromptUsed   string   `json:"prompt_used"`
}

// ListAssetsRequest 查询资源列表请求
type ListAssetsRequest struct {
	AssetType    string `form:"asset_type"`
	CategoryID   int64  `form:"category_id"`
	Status       string `form:"status"`
	Search       string `form:"search"`
	MinPrice     int    `form:"min_price"`
	MaxPrice     int    `form:"max_price"`
	SortBy       string `form:"sort_by"`
	SortOrder    string `form:"sort_order"`
	Page         int    `form:"page" binding:"min=1"`
	PageSize     int    `form:"page_size" binding:"min=1,max=100"`
}

// ListAssetsResponse 查询资源列表响应
type ListAssetsResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func sliceToJSONB(slice []string) model.JSONB {
	result := make(model.JSONB)
	for i, s := range slice {
		result[strconv.Itoa(i)] = middleware.SanitizeString(s)
	}
	return result
}

func sanitizeTags(tags []string) model.JSONB {
	result := make(model.JSONB)
	for i, tag := range tags {
		result[strconv.Itoa(i)] = middleware.SanitizeString(tag)
	}
	return result
}
