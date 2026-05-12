package service

import (
	"context"
	"errors"

	"github.com/neuravault/backend/internal/model"
	"gorm.io/gorm"
)

// ReviewService 评论服务
type ReviewService struct {
	db *gorm.DB
}

// NewReviewService 创建评论服务
func NewReviewService(db *gorm.DB) *ReviewService {
	return &ReviewService{
		db: db,
	}
}

// CreateReviewReq 创建评论请求
type CreateReviewReq struct {
	UserID   int64  `json:"user_id"`
	AssetID  int64  `json:"asset_id"`
	Rating   int    `json:"rating"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	ParentID *int64 `json:"parent_id"`
}

// CreateReview 创建评论/回复
func (s *ReviewService) CreateReview(ctx context.Context, req *CreateReviewReq) (*model.Review, error) {
	// 验证评分
	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}
	
	// 验证是否已购买该资源（只有购买过的用户才能评论）
	var download model.Download
	err := s.db.Where("user_id = ? AND asset_id = ?", req.UserID, req.AssetID).First(&download).Error
	if err != nil {
		return nil, errors.New("please purchase the asset before reviewing")
	}
	
	// 检查是否已经评论过（同一用户同一资源只能评论一次）
	if req.ParentID == nil {
		// 主评论检查
		var existingReview model.Review
		err := s.db.Where("user_id = ? AND asset_id = ? AND parent_id IS NULL", req.UserID, req.AssetID).First(&existingReview).Error
		if err == nil {
			return nil, errors.New("you have already reviewed this asset")
		}
	}
	
	// 获取根评论 ID
	var rootID *int64
	if req.ParentID != nil {
		// 回复评论
		var parent model.Review
		if err := s.db.First(&parent, req.ParentID).Error; err != nil {
			return nil, errors.New("parent review not found")
		}
		
		if parent.RootID != nil {
			rootID = parent.RootID
		} else {
			rootID = req.ParentID
		}
	}
	
	// 创建评论
	review := &model.Review{
		UserID:   req.UserID,
		AssetID:  req.AssetID,
		Rating:   req.Rating,
		Title:    req.Title,
		Content:  req.Content,
		ParentID: req.ParentID,
		RootID:   rootID,
		Status:   "visible",
	}
	
	if err := s.db.Create(review).Error; err != nil {
		return nil, err
	}
	
	// 如果是主评论，更新资源的平均评分
	if req.ParentID == nil {
		s.updateAssetRating(req.AssetID)
	}
	
	// 加载用户信息
	s.db.Preload("User").First(review, review.ID)
	
	return review, nil
}

// GetReviewsReq 获取评论请求
type GetReviewsReq struct {
	AssetID  int64 `form:"asset_id"`
	Page     int   `form:"page"`
	PageSize int   `form:"page_size"`
	SortBy   string `form:"sort_by"` // created_at/helpful/rating
	SortOrder string `form:"sort_order"` // asc/desc
}

// GetReviews 获取评论列表
func (s *ReviewService) GetReviews(ctx context.Context, req *GetReviewsReq) (*GetReviewsResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	
	// 构建查询
	query := s.db.Model(&model.Review{}).
		Where("asset_id = ? AND parent_id IS NULL AND status = ?", req.AssetID, "visible").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar_url")
		}).
		Preload("Replies", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "visible").
				Preload("User", func(db *gorm.DB) *gorm.DB {
					return db.Select("id, username, avatar_url")
				}).
				Order("created_at ASC").
				Limit(10) // 最多显示 10 条回复
		})
	
	// 排序
	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortOrder := req.SortOrder
	if sortOrder == "" || (sortOrder != "asc" && sortOrder != "desc") {
		sortOrder = "desc"
	}
	
	query = query.Order(sortBy + " " + sortOrder)
	
	// 统计总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	
	// 分页
	offset := (page - 1) * pageSize
	var reviews []model.Review
	if err := query.Offset(offset).Limit(pageSize).Find(&reviews).Error; err != nil {
		return nil, err
	}
	
	return &GetReviewsResponse{
		Reviews:  reviews,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetReviewsResponse 评论列表响应
type GetReviewsResponse struct {
	Reviews  []model.Review `json:"reviews"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// DeleteReview 删除评论
func (s *ReviewService) DeleteReview(reviewID, userID int64, isAdmin bool) error {
	var review model.Review
	if err := s.db.First(&review, reviewID).Error; err != nil {
		return errors.New("review not found")
	}
	
	// 只有评论作者或管理员可以删除
	if review.UserID != userID && !isAdmin {
		return errors.New("no permission to delete this review")
	}
	
	// 软删除
	review.Status = "deleted"
	if err := s.db.Save(&review).Error; err != nil {
		return err
	}
	
	// 更新资源评分
	s.updateAssetRating(review.AssetID)
	
	return nil
}

// VoteReview 投票评论（有用/无用）
func (s *ReviewService) VoteReview(reviewID, userID int64, value int8) error {
	if value != 1 && value != -1 {
		return errors.New("vote value must be 1 or -1")
	}
	
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 检查评论是否存在
		var review model.Review
		if err := tx.First(&review, reviewID).Error; err != nil {
			return errors.New("review not found")
		}
		
		// 检查是否已投票
		var vote model.ReviewVote
		err := tx.Where("review_id = ? AND user_id = ?", reviewID, userID).First(&vote).Error
		
		if err == nil {
			// 更新投票
			if vote.Value == value {
				// 取消投票
				return tx.Delete(&vote).Error
			} else {
				vote.Value = value
				if err := tx.Save(&vote).Error; err != nil {
					return err
				}
			}
		} else {
			// 创建新投票
			vote = model.ReviewVote{
				ReviewID: reviewID,
				UserID:   userID,
				Value:    value,
			}
			if err := tx.Create(&vote).Error; err != nil {
				return err
			}
		}
		
		// 更新评论的 helpful 计数
		var helpful int64
		tx.Model(&model.ReviewVote{}).
			Where("review_id = ? AND value = 1", reviewID).
			Count(&helpful)
		
		return tx.Model(&model.Review{}).Where("id = ?", reviewID).Update("helpful", helpful).Error
	})
}

// ReportReview 举报评论
func (s *ReviewService) ReportReview(reviewID, reporterID int64, reason string) error {
	// 检查评论是否存在
	var review model.Review
	if err := s.db.First(&review, reviewID).Error; err != nil {
		return errors.New("review not found")
	}
	
	// 创建举报
	report := &model.ReviewReport{
		ReviewID:   reviewID,
		ReporterID: reporterID,
		Reason:     reason,
		Status:     "pending",
	}
	
	return s.db.Create(report).Error
}

// updateAssetRating 更新资源平均评分
func (s *ReviewService) updateAssetRating(assetID int64) {
	var avgRating float64
	var count int64
	
	s.db.Model(&model.Review{}).
		Where("asset_id = ? AND parent_id IS NULL AND status = ?", assetID, "visible").
		Select("AVG(rating)").
		Scan(&avgRating)
	
	s.db.Model(&model.Review{}).
		Where("asset_id = ? AND parent_id IS NULL AND status = ?", assetID, "visible").
		Count(&count)
	
	s.db.Model(&model.Asset{}).
		Where("id = ?", assetID).
		Updates(map[string]interface{}{
			"rating_avg":   avgRating,
			"rating_count": count,
		})
}

// GetReviewStats 获取评论统计
func (s *ReviewService) GetReviewStats(assetID int64) (*ReviewStats, error) {
	var totalReviews int64
	var avgRating float64
	var ratingDistribution []struct {
		Rating int   `json:"rating"`
		Count  int64 `json:"count"`
	}
	
	s.db.Model(&model.Review{}).
		Where("asset_id = ? AND parent_id IS NULL AND status = ?", assetID, "visible").
		Count(&totalReviews)
	
	s.db.Model(&model.Review{}).
		Where("asset_id = ? AND parent_id IS NULL AND status = ?", assetID, "visible").
		Select("AVG(rating)").
		Scan(&avgRating)
	
	s.db.Model(&model.Review{}).
		Where("asset_id = ? AND parent_id IS NULL AND status = ?", assetID, "visible").
		Select("rating, COUNT(*) as count").
		Group("rating").
		Scan(&ratingDistribution)
	
	return &ReviewStats{
		TotalReviews:       totalReviews,
		AverageRating:      avgRating,
		RatingDistribution: ratingDistribution,
	}, nil
}

// ReviewStats 评论统计
type ReviewStats struct {
	TotalReviews       int64 `json:"total_reviews"`
	AverageRating      float64 `json:"average_rating"`
	RatingDistribution []struct {
		Rating int   `json:"rating"`
		Count  int64 `json:"count"`
	} `json:"rating_distribution"`
}
