package model

import (
	"time"
)

// Transaction 交易记录模型
type Transaction struct {
	ID              int64      `gorm:"primaryKey" json:"id"`
	UserID          int64      `gorm:"not null;index" json:"user_id"`
	Type            string     `gorm:"size:20;not null;index" json:"type"`
	Amount          int        `gorm:"not null" json:"amount"`
	BalanceBefore   int        `gorm:"not null" json:"balance_before"`
	BalanceAfter    int        `gorm:"not null" json:"balance_after"`
	RelatedAssetID  int64      `gorm:"index" json:"related_asset_id"`
	RelatedUserID   int64      `gorm:"index" json:"related_user_id"`
	Description     string     `gorm:"size:500" json:"description"`
	Status          string     `gorm:"size:20;default:'pending'" json:"status"`
	CreatedAt       time.Time  `gorm:"autoCreateTime;index" json:"created_at"`
	
	User            User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	RelatedAsset    Asset      `gorm:"foreignKey:RelatedAssetID" json:"related_asset,omitempty"`
}

func (Transaction) TableName() string {
	return "transactions"
}

// Download 下载记录模型
type Download struct {
	ID              int64      `gorm:"primaryKey" json:"id"`
	UserID          int64      `gorm:"not null;index:idx_user_asset,unique" json:"user_id"`
	AssetID         int64      `gorm:"not null;index:idx_user_asset,unique;index" json:"asset_id"`
	CreditsPaid     int        `gorm:"not null" json:"credits_paid"`
	CreatorEarnings int        `gorm:"not null" json:"creator_earnings"`
	PlatformFee     int        `gorm:"not null" json:"platform_fee"`
	DownloadURL     string     `gorm:"size:500" json:"download_url"`
	URLExpiresAt    *time.Time `json:"url_expires_at"`
	DownloadedAt    time.Time  `gorm:"autoCreateTime;index" json:"downloaded_at"`
	
	User            User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Asset           Asset      `gorm:"foreignKey:AssetID" json:"asset,omitempty"`
}

func (Download) TableName() string {
	return "downloads"
}

// Withdrawal 提现申请模型
type Withdrawal struct {
	ID            int64      `gorm:"primaryKey" json:"id"`
	UserID        int64      `gorm:"not null;index" json:"user_id"`
	Amount        float64    `gorm:"not null" json:"amount"`
	Fee           float64    `gorm:"not null" json:"fee"`
	ActualAmount  float64    `gorm:"not null" json:"actual_amount"`
	PaymentMethod string     `gorm:"size:20;not null" json:"payment_method"`
	AccountInfo   JSONB      `gorm:"type:jsonb;not null" json:"account_info"`
	Status        string     `gorm:"size:20;default:'pending';index" json:"status"`
	ProcessedBy   int64      `gorm:"index" json:"processed_by"`
	ProcessedAt   *time.Time `json:"processed_at"`
	RejectReason  string     `gorm:"size:500" json:"reject_reason"`
	TransactionID string     `gorm:"size:100" json:"transaction_id"`
	CreatedAt     time.Time  `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	
	User          User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Withdrawal) TableName() string {
	return "withdrawals"
}
