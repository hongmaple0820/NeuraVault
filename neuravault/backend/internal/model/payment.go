package model

import (
	"time"
)

// PaymentTransaction 支付交易记录
type PaymentTransaction struct {
	ID              int64      `gorm:"primaryKey" json:"id"`
	UserID          int64      `gorm:"not null;index" json:"user_id"`
	OrderID         string     `gorm:"size:100;uniqueIndex;not null" json:"order_id"`
	Provider        string     `gorm:"size:20;not null" json:"provider"` // stripe/alipay/wechat
	Amount          float64    `gorm:"not null" json:"amount"`
	Currency        string     `gorm:"size:3;default:'USD'" json:"currency"`
	CreditsAmount   int64      `gorm:"not null" json:"credits_amount"` // 获得的积分
	Status          string     `gorm:"size:20;default:'pending';index" json:"status"` // pending/success/failed/refunded
	ProviderPaymentID string   `gorm:"size:200" json:"-"` // 第三方支付 ID
	ProviderData    string     `gorm:"type:text" json:"-"` // 原始响应数据
	Description     string     `gorm:"size:500" json:"description"`
	PaidAt          *time.Time `json:"paid_at"`
	RefundedAt      *time.Time `json:"refunded_at"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	
	User            User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (PaymentTransaction) TableName() string {
	return "payment_transactions"
}

// PaymentPackage 积分套餐
type PaymentPackage struct {
	ID           int64   `gorm:"primaryKey" json:"id"`
	Name         string  `gorm:"size:100;not null" json:"name"`
	Description  string  `gorm:"type:text" json:"description"`
	Credits      int64   `gorm:"not null" json:"credits"`
	Price        float64 `gorm:"not null" json:"price"`
	Currency     string  `gorm:"size:3;default:'USD'" json:"currency"`
	Discount     float64 `gorm:"default:0" json:"discount"` // 折扣率 0-1
	StripePriceID string `gorm:"size:100" json:"-"` // Stripe Price ID
	IsActive     bool    `gorm:"default:true" json:"is_active"`
	SortOrder    int     `gorm:"default:0" json:"sort_order"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (PaymentPackage) TableName() string {
	return "payment_packages"
}

// WithdrawalRequest 提现申请
type WithdrawalRequest struct {
	ID           int64      `gorm:"primaryKey" json:"id"`
	UserID       int64      `gorm:"not null;index" json:"user_id"`
	Amount       int64      `gorm:"not null" json:"amount"` // 积分
	CreditAmount float64    `gorm:"not null" json:"credit_amount"` // 对应的法币金额
	BankName     string     `gorm:"size:100" json:"bank_name"`
	BankAccount  string     `gorm:"size:100" json:"bank_account"`
	AccountName  string     `gorm:"size:100" json:"account_name"`
	AlipayAccount string   `gorm:"size:100" json:"alipay_account"`
	Method       string     `gorm:"size:20" json:"method"` // bank_transfer/alipay
	Status       string     `gorm:"size:20;default:'pending';index" json:"status"` // pending/approved/rejected
	Reason       string     `gorm:"type:text" json:"reason"` // 拒绝原因
	ProcessedBy  *int64     `json:"processed_by"`
	ProcessedAt  *time.Time `json:"processed_at"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	
	User         User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (WithdrawalRequest) TableName() string {
	return "withdrawal_requests"
}
