package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID                int64          `gorm:"primaryKey" json:"id"`
	Username          string         `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Email             string         `gorm:"uniqueIndex;size:100;not null" json:"email"`
	Phone             string         `gorm:"uniqueIndex;size:20" json:"phone,omitempty"`
	PasswordHash      string         `gorm:"size:255;not null" json:"-"`
	AvatarURL         string         `gorm:"size:500" json:"avatar_url,omitempty"`
	Bio               string         `gorm:"type:text" json:"bio,omitempty"`
	UserType          string         `gorm:"type:varchar(20);default:'user'" json:"user_type"` // user, creator, vip, admin, moderator
	CreatorLevel      int            `gorm:"default:1" json:"creator_level"`
	CreditBalance     int            `gorm:"default:100" json:"credit_balance"`
	TotalEarned       float64        `gorm:"type:decimal(10,2);default:0" json:"total_earned"`
	TotalDownloaded   int            `gorm:"default:0" json:"total_downloaded"`
	VerificationStatus string        `gorm:"type:varchar(20);default:'unverified'" json:"verification_status"` // unverified, pending, verified
	Status            string         `gorm:"type:varchar(20);default:'active'" json:"status"` // active, disabled, banned
	LastLoginAt       *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (User) TableName() string {
	return "users"
}

// Asset 资源模型
type Asset struct {
	ID              int64          `gorm:"primaryKey" json:"id"`
	CreatorID       int64          `gorm:"not null;index" json:"creator_id"`
	Creator         *User          `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
	Title           string         `gorm:"size:200;not null" json:"title"`
	Description     string         `gorm:"type:text" json:"description,omitempty"`
	AssetType       string         `gorm:"type:varchar(20);not null" json:"asset_type"` // image, video, audio, 3d, prompt
	CategoryID      int64          `gorm:"index" json:"category_id,omitempty"`
	Category        *Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags            string         `gorm:"type:json" json:"tags"` // ['tag1', 'tag2']
	FileURL         string         `gorm:"size:500;not null" json:"file_url"`
	ThumbnailURL    string         `gorm:"size:500" json:"thumbnail_url,omitempty"`
	PreviewURL      string         `gorm:"size:500" json:"preview_url,omitempty"`
	FileSize        int64          `gorm:"not null" json:"file_size"`
	FileFormat      string         `gorm:"size:20" json:"file_format"`
	PriceCredits    int            `gorm:"not null" json:"price_credits"`
	LicenseType     string         `gorm:"type:varchar(20);default:'personal'" json:"license_type"` // personal, commercial, exclusive, free
	ModelUsed       string         `gorm:"size:100" json:"ai_model_used,omitempty"`
	PromptUsed      string         `gorm:"type:text" json:"prompt_used,omitempty"`
	DownloadCount   int            `gorm:"default:0" json:"download_count"`
	ViewCount       int            `gorm:"default:0" json:"view_count"`
	RatingAvg       float64        `gorm:"type:decimal(2,1);default:0" json:"rating_avg"`
	RatingCount     int            `gorm:"default:0" json:"rating_count"`
	Status          string         `gorm:"type:varchar(20);default:'pending';index" json:"status"` // pending, approved, rejected, disabled
	RejectReason    string         `gorm:"size:500" json:"reject_reason,omitempty"`
	PublishedAt     *time.Time     `json:"published_at,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (Asset) TableName() string {
	return "assets"
}

// Category 分类模型
type Category struct {
	ID        int64      `gorm:"primaryKey" json:"id"`
	Name      string     `gorm:"size:100;not null" json:"name"`
	ParentID  *int64     `gorm:"index" json:"parent_id,omitempty"`
	IconURL   string     `gorm:"size:500" json:"icon_url,omitempty"`
	SortOrder int        `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// TableName 表名
func (Category) TableName() string {
	return "categories"
}

// Transaction 交易记录模型
type Transaction struct {
	ID              int64         `gorm:"primaryKey" json:"id"`
	UserID          int64         `gorm:"not null;index" json:"user_id"`
	Type            string        `gorm:"type:varchar(20);not null" json:"type"` // earn, spend, withdraw, deposit, refund
	Amount          int           `gorm:"not null" json:"amount"`
	BalanceBefore   int           `gorm:"not null" json:"balance_before"`
	BalanceAfter    int           `gorm:"not null" json:"balance_after"`
	RelatedAssetID  *int64        `gorm:"index" json:"related_asset_id,omitempty"`
	RelatedUserID   *int64        `gorm:"index" json:"related_user_id,omitempty"`
	Description     string        `gorm:"size:500" json:"description,omitempty"`
	Status          string        `gorm:"type:varchar(20);default:'completed'" json:"status"`
	CreatedAt       time.Time     `json:"created_at"`
}

// TableName 表名
func (Transaction) TableName() string {
	return "transactions"
}

// Download 下载记录模型
type Download struct {
	ID              int64      `gorm:"primaryKey" json:"id"`
	UserID          int64      `gorm:"not null;index" json:"user_id"`
	AssetID         int64      `gorm:"not null;index" json:"asset_id"`
	CreditsPaid     int        `gorm:"not null" json:"credits_paid"`
	CreatorEarnings int        `gorm:"not null" json:"creator_earnings"`
	PlatformFee     int        `gorm:"not null" json:"platform_fee"`
	DownloadURL     string     `gorm:"size:500" json:"download_url"`
	URLExpiresAt    *time.Time `json:"url_expires_at"`
	DownloadedAt    time.Time  `gorm:"autoCreateTime" json:"downloaded_at"`
}

// TableName 表名
func (Download) TableName() string {
	return "downloads"
}

// Withdrawal 提现申请模型
type Withdrawal struct {
	ID            int64          `gorm:"primaryKey" json:"id"`
	UserID        int64          `gorm:"not null;index" json:"user_id"`
	Amount        float64        `gorm:"type:decimal(10,2);not null" json:"amount"`
	Fee           float64        `gorm:"type:decimal(10,2);not null" json:"fee"`
	ActualAmount  float64        `gorm:"type:decimal(10,2);not null" json:"actual_amount"`
	PaymentMethod string         `gorm:"type:varchar(20);not null" json:"payment_method"` // alipay, wechat, bank_transfer, stripe
	AccountInfo   string         `gorm:"type:json;not null" json:"account_info"`
	Status        string         `gorm:"type:varchar(20);default:'pending';index" json:"status"` // pending, approved, rejected, processing, completed
	ProcessedBy   *int64         `json:"processed_by,omitempty"`
	ProcessedAt   *time.Time     `json:"processed_at,omitempty"`
	RejectReason  string         `gorm:"size:500" json:"reject_reason,omitempty"`
	TransactionID string         `gorm:"size:100" json:"transaction_id,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// TableName 表名
func (Withdrawal) TableName() string {
	return "withdrawals"
}

// Review 审核记录模型
type Review struct {
	ID            int64      `gorm:"primaryKey" json:"id"`
	AssetID       int64      `gorm:"not null;index" json:"asset_id"`
	ReviewerID    int64      `gorm:"index" json:"reviewer_id,omitempty"`
	Action        string     `gorm:"type:varchar(20);not null" json:"action"` // approve, reject, request_changes
	Reason        string     `gorm:"type:text" json:"reason,omitempty"`
	NSFWScore     float64    `json:"nsfw_score,omitempty"`
	ViolenceScore float64    `json:"violence_score,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// TableName 表名
func (Review) TableName() string {
	return "reviews"
}

// RefreshToken 刷新 Token 模型
type RefreshToken struct {
	ID        int64         `gorm:"primaryKey" json:"id"`
	UserID    int64         `gorm:"uniqueIndex;not null" json:"user_id"`
	Token     string        `gorm:"uniqueIndex;size:255;not null" json:"-"`
	ExpiresAt time.Time     `json:"expires_at"`
	CreatedAt time.Time     `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (RefreshToken) TableName() string {
	return "refresh_tokens"
}
