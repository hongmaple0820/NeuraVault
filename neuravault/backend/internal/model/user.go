package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID                 int64      `gorm:"primaryKey" json:"id"`
	Username           string     `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Email              string     `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Phone              string     `gorm:"size:20;index" json:"phone"`
	PasswordHash       string     `gorm:"size:255;not null" json:"-"`
	AvatarURL          string     `gorm:"size:500" json:"avatar_url"`
	Bio                string     `gorm:"type:text" json:"bio"`
	UserType           string     `gorm:"size:20;default:'user'" json:"user_type"`
	CreatorLevel       int        `gorm:"default:1" json:"creator_level"`
	CreditBalance      int        `gorm:"default:100" json:"credit_balance"`
	TotalEarned        float64    `gorm:"default:0" json:"total_earned"`
	TotalDownloaded    int        `gorm:"default:0" json:"total_downloaded"`
	VerificationStatus string     `gorm:"size:20;default:'unverified'" json:"verification_status"`
	Status             string     `gorm:"size:20;default:'active'" json:"status"`
	LastLoginAt        *time.Time `json:"last_login_at"`
	CreatedAt          time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
