package service

import (
	"context"
	"fmt"
	"time"

	"github.com/neuravault/backend/internal/model"
	"gorm.io/gorm"
)

// NotificationService 通知服务
type NotificationService struct {
	db *gorm.DB
}

// NewNotificationService 创建通知服务
func NewNotificationService(db *gorm.DB) *NotificationService {
	return &NotificationService{
		db: db,
	}
}

// CreateNotification 创建通知
func (s *NotificationService) CreateNotification(ctx context.Context, req CreateNotificationRequest) (*model.Notification, error) {
	notification := &model.Notification{
		UserID:   req.UserID,
		Type:     req.Type,
		Title:    req.Title,
		Content:  req.Content,
		Data:     req.Data,
		Read:     false,
		ReadAt:   nil,
	}

	if err := s.db.Create(notification).Error; err != nil {
		return nil, err
	}

	return notification, nil
}

// GetUserNotifications 获取用户通知列表
func (s *NotificationService) GetUserNotifications(ctx context.Context, userID int64, page, pageSize int) (*NotificationListResponse, error) {
	query := s.db.Model(&model.Notification{}).Where("user_id = ?", userID)

	var total int64
	query.Count(&total)

	var notifications []model.Notification
	offset := (page - 1) * pageSize
	query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&notifications)

	return &NotificationListResponse{
		List:     notifications,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// MarkAsRead 标记通知为已读
func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID int64, userID int64) error {
	now := time.Now()
	return s.db.Model(&model.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Updates(map[string]interface{}{
			"read":     true,
			"read_at":  now,
		}).Error
}

// MarkAllAsRead 标记所有通知为已读
func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID int64) error {
	now := time.Now()
	return s.db.Model(&model.Notification{}).
		Where("user_id = ? AND read = ?", userID, false).
		Updates(map[string]interface{}{
			"read":    true,
			"read_at": now,
		}).Error
}

// GetUnreadCount 获取未读通知数量
func (s *NotificationService) GetUnreadCount(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := s.db.Model(&model.Notification{}).
		Where("user_id = ? AND read = ?", userID, false).
		Count(&count).Error
	return count, err
}

// NotifyAssetApproved 通知资源审核通过
func (s *NotificationService) NotifyAssetApproved(ctx context.Context, userID int64, assetID int64, assetTitle string) error {
	req := CreateNotificationRequest{
		UserID:  userID,
		Type:    "system",
		Title:   "资源审核通过",
		Content: fmt.Sprintf("您的资源《%s》已通过审核，现在可以被其他用户浏览和下载了。", assetTitle),
		Data: map[string]interface{}{
			"asset_id": assetID,
			"type":     "asset_approved",
		},
	}

	_, err := s.CreateNotification(ctx, req)
	return err
}

// NotifyAssetRejected 通知资源审核拒绝
func (s *NotificationService) NotifyAssetRejected(ctx context.Context, userID int64, assetID int64, assetTitle string, reason string) error {
	req := CreateNotificationRequest{
		UserID:  userID,
		Type:    "system",
		Title:   "资源审核未通过",
		Content: fmt.Sprintf("您的资源《%s》未通过审核，原因：%s", assetTitle, reason),
		Data: map[string]interface{}{
			"asset_id": assetID,
			"type":     "asset_rejected",
		},
	}

	_, err := s.CreateNotification(ctx, req)
	return err
}

// NotifyDownload 通知资源被下载
func (s *NotificationService) NotifyDownload(ctx context.Context, userID int64, assetID int64, assetTitle string, earnings int) error {
	req := CreateNotificationRequest{
		UserID:  userID,
		Type:    "transaction",
		Title:   "获得收益",
		Content: fmt.Sprintf("您的资源《%s》被下载，获得 %d 积分收益", assetTitle, earnings),
		Data: map[string]interface{}{
			"asset_id": assetID,
			"type":     "download_earnings",
			"amount":   earnings,
		},
	}

	_, err := s.CreateNotification(ctx, req)
	return err
}

// NotifySystem 发送系统通知
func (s *NotificationService) NotifySystem(ctx context.Context, userID int64, title, content string) error {
	req := CreateNotificationRequest{
		UserID:  userID,
		Type:    "system",
		Title:   title,
		Content: content,
		Data: map[string]interface{}{
			"type": "system_announcement",
		},
	}

	_, err := s.CreateNotification(ctx, req)
	return err
}

// CreateNotificationRequest 创建通知请求
type CreateNotificationRequest struct {
	UserID  int64                  `json:"user_id"`
	Type    string                 `json:"type"` // system, transaction, interaction
	Title   string                 `json:"title"`
	Content string                 `json:"content"`
	Data    map[string]interface{} `json:"data"`
}

// NotificationListResponse 通知列表响应
type NotificationListResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}
