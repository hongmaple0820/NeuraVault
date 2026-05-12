package service

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/neuravault/backend/internal/model"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// SearchService 搜索服务
type SearchService struct {
	db    *gorm.DB
	redis *redis.Client
	cache sync.Map
}

// NewSearchService 创建搜索服务
func NewSearchService(db *gorm.DB, redisClient *redis.Client) *SearchService {
	return &SearchService{
		db:    db,
		redis: redisClient,
	}
}

// SearchAssets 搜索资源
func (s *SearchService) SearchAssets(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	// 尝试从缓存获取热门搜索结果
	cacheKey := s.getCacheKey(req)
	if req.Search == "" && req.Page == 1 {
		if cached, err := s.getFromCache(ctx, cacheKey); err == nil && cached != nil {
			return cached, nil
		}
	}

	// 构建查询
	query := s.db.Model(&model.Asset{}).Preload("Creator")
	
	// 只查询已审核通过的资源
	query = query.Where("status = ?", "approved")

	// 全文搜索
	if req.Search != "" {
		searchTerm := "%" + strings.ToLower(req.Search) + "%"
		query = query.Where(
			"LOWER(title) LIKE ? OR LOWER(description) LIKE ? OR LOWER(tags) LIKE ?",
			searchTerm, searchTerm, searchTerm,
		)
	}

	// 筛选条件
	if req.AssetType != "" {
		query = query.Where("asset_type = ?", req.AssetType)
	}
	if req.CategoryID > 0 {
		query = query.Where("category_id = ?", req.CategoryID)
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
	case "view_count":
		query = query.Order("view_count DESC")
	case "price_credits":
		if req.SortOrder == "desc" {
			query = query.Order("price_credits DESC")
		} else {
			query = query.Order("price_credits ASC")
		}
	case "rating_avg":
		query = query.Order("rating_avg DESC")
	default:
		// 默认排序：相关性（新建 + 热门）
		query = query.Order("created_at DESC, download_count DESC")
	}

	// 分页
	offset := (req.Page - 1) * req.PageSize
	var assets []model.Asset
	if err := query.Offset(offset).Limit(req.PageSize).Find(&assets).Error; err != nil {
		return nil, err
	}

	response := &SearchResponse{
		List:     assets,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	// 缓存热门搜索结果
	if req.Search == "" && req.Page == 1 {
		s.saveToCache(ctx, cacheKey, response)
	}

	return response, nil
}

// GetSearchSuggestions 获取搜索建议
func (s *SearchService) GetSearchSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	if query == "" {
		return s.GetHotSearches(ctx, limit)
	}

	// 从数据库获取匹配的建议
	var suggestions []string
	searchTerm := "%" + strings.ToLower(query) + "%"
	
	s.db.Model(&model.Asset{}).
		Where("LOWER(title) LIKE ?", searchTerm).
		Where("status = ?", "approved").
		Distinct("title").
		Limit(limit).
		Pluck("title", &suggestions)

	return suggestions, nil
}

// GetHotSearches 获取热门搜索
func (s *SearchService) GetHotSearches(ctx context.Context, limit int) ([]string, error) {
	// 从 Redis 获取热门搜索
	key := "hot_searches"
	items, err := s.redis.ZRevRange(ctx, key, 0, int64(limit-1)).Result()
	if err != nil {
		// Redis 不可用时返回空
		return []string{}, nil
	}
	return items, nil
}

// RecordSearch 记录搜索
func (s *SearchService) RecordSearch(ctx context.Context, query string) {
	if query == "" {
		return
	}

	// 记录到 Redis 排行榜
	key := "hot_searches"
	s.redis.ZIncrBy(ctx, key, 1, strings.ToLower(query))
	
	// 设置过期时间（7 天）
	s.redis.Expire(ctx, key, 7*24*time.Hour)
}

// ClearSearchCache 清除搜索缓存
func (s *SearchService) ClearSearchCache(ctx context.Context) {
	s.cache = sync.Map{}
}

func (s *SearchService) getCacheKey(req SearchRequest) string {
	return strings.Join([]string{
		req.Search,
		req.AssetType,
		req.SortBy,
		req.SortOrder,
	}, ":")
}

func (s *SearchService) getFromCache(ctx context.Context, key string) (*SearchResponse, error) {
	if val, ok := s.cache.Load(key); ok {
		if resp, ok := val.(*SearchResponse); ok {
			return resp, nil
		}
	}
	return nil, nil
}

func (s *SearchService) saveToCache(ctx context.Context, key string, resp *SearchResponse) {
	s.cache.Store(key, resp)
	// 缓存 5 分钟
	go func() {
		time.Sleep(5 * time.Minute)
		s.cache.Delete(key)
	}()
}

// SearchRequest 搜索请求
type SearchRequest struct {
	Search     string `form:"search"`
	AssetType  string `form:"asset_type"`
	CategoryID int64  `form:"category_id"`
	MinPrice   int    `form:"min_price"`
	MaxPrice   int    `form:"max_price"`
	SortBy     string `form:"sort_by"`
	SortOrder  string `form:"sort_order"`
	Page       int    `form:"page" binding:"min=1"`
	PageSize   int    `form:"page_size" binding:"min=1,max=100"`
}

// SearchResponse 搜索响应
type SearchResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}
