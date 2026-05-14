package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// Asset 资源模型
type Asset struct {
	ID            int64      `gorm:"primaryKey" json:"id"`
	CreatorID     int64      `gorm:"not null;index" json:"creator_id"`
	Title         string     `gorm:"size:200;not null" json:"title"`
	Description   string     `gorm:"type:text" json:"description"`
	AssetType     string     `gorm:"size:20;not null;index:idx_asset_type_status" json:"asset_type"`
	CategoryID    int64      `gorm:"index:idx_category_status" json:"category_id"`
	Tags          JSONB      `gorm:"type:text" json:"tags"`
	FileURL       string     `gorm:"size:500;not null" json:"file_url"`
	ThumbnailURL  string     `gorm:"size:500" json:"thumbnail_url"`
	PreviewURL    string     `gorm:"size:500" json:"preview_url"`
	FileSize      int64      `gorm:"not null" json:"file_size"`
	FileFormat    string     `gorm:"size:20" json:"file_format"`
	PriceCredits  int        `gorm:"not null" json:"price_credits"`
	LicenseType   string     `gorm:"size:20;default:'personal'" json:"license_type"`
	AIModelUsed   string     `gorm:"size:100" json:"ai_model_used"`
	PromptUsed    string     `gorm:"type:text" json:"prompt_used"`
	DownloadCount int        `gorm:"default:0" json:"download_count"`
	ViewCount     int        `gorm:"default:0" json:"view_count"`
	RatingAvg     float64    `gorm:"default:0" json:"rating_avg"`
	RatingCount   int        `gorm:"default:0" json:"rating_count"`
	Status        string     `gorm:"size:20;default:'pending';index:idx_asset_type_status,index:idx_category_status" json:"status"`
	RejectReason  string     `gorm:"size:500" json:"reject_reason"`
	PublishedAt   *time.Time `json:"published_at"`
	CreatedAt     time.Time  `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	
	Creator      User       `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
	Category     Category   `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (Asset) TableName() string {
	return "assets"
}

// Category 分类模型
type Category struct {
	ID        int64      `gorm:"primaryKey" json:"id"`
	Name      string     `gorm:"size:100;not null" json:"name"`
	ParentID  int64      `gorm:"index" json:"parent_id"`
	IconURL   string     `gorm:"size:500" json:"icon_url"`
	SortOrder int        `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Category) TableName() string {
	return "categories"
}

// JSONB 自定义类型，支持 SQLite 和 PostgreSQL
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	bytes, err := json.Marshal(j)
	return string(bytes), err
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = JSONB{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		bytes = []byte("{}")
	}
	return json.Unmarshal(bytes, j)
}

func (JSONB) GormDataType() string {
	return "text"
}
