package model

import (
	"time"
)

// Review 评论/评分模型
type Review struct {
	ID         int64      `gorm:"primaryKey" json:"id"`
	UserID     int64      `gorm:"not null;index" json:"user_id"`
	AssetID    int64      `gorm:"not null;index" json:"asset_id"`
	Rating     int        `gorm:"not null" json:"rating"` // 1-5 星
	Title      string     `gorm:"size:100" json:"title"`
	Content    string     `gorm:"type:text" json:"content"`
	ParentID   *int64     `gorm:"index" json:"parent_id"` // 回复的评论 ID
	RootID     *int64     `gorm:"index" json:"root_id"`   // 根评论 ID
	Helpful    int        `gorm:"default:0" json:"helpful"` // 有用数
	Status     string     `gorm:"size:20;default:'visible';index" json:"status"` // visible/hidden/deleted
	IPAddress  string     `gorm:"size:45" json:"-"` // IP 地址（防刷）
	CreatedAt  time.Time  `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"index" json:"-"`
	
	User       User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Replies    []Review   `gorm:"foreignKey:RootID" json:"replies,omitempty"`
}

func (Review) TableName() string {
	return "reviews"
}

// ReviewVote 评论点赞
type ReviewVote struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	ReviewID  int64     `gorm:"not null;uniqueIndex:idx_user_review" json:"review_id"`
	UserID    int64     `gorm:"not null;uniqueIndex:idx_user_review" json:"user_id"`
	Value     int8      `gorm:"not null" json:"value"` // 1: 有用，-1: 无用
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (ReviewVote) TableName() string {
	return "review_votes"
}

// ReviewReport 评论举报
type ReviewReport struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	ReviewID  int64     `gorm:"not null;index" json:"review_id"`
	ReporterID int64    `gorm:"not null" json:"reporter_id"`
	Reason    string    `gorm:"type:text;not null" json:"reason"`
	Status    string    `gorm:"size:20;default:'pending'" json:"status"` // pending/processed/rejected
	HandledBy *int64    `json:"handled_by"`
	HandledAt *time.Time `json:"handled_at"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (ReviewReport) TableName() string {
	return "review_reports"
}
