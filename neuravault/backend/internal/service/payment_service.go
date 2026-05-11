package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/neuravault/backend/internal/model"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"gorm.io/gorm"
)

// PaymentService 支付服务
type PaymentService struct {
	db *gorm.DB
}

// NewPaymentService 创建支付服务
func NewPaymentService(db *gorm.DB) *PaymentService {
	stripeKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeKey != "" {
		stripe.Key = stripeKey
	}
	
	return &PaymentService{
		db: db,
	}
}

// CreateOrderReq 创建订单请求
type CreateOrderReq struct {
	UserID      int64  `json:"user_id"`
	PackageID   int64  `json:"package_id"`
	Provider    string `json:"provider"`
	SuccessURL  string `json:"success_url"`
	CancelURL   string `json:"cancel_url"`
}

// PaymentOrder 支付订单
type PaymentOrder struct {
	OrderID      string `json:"order_id"`
	PaymentURL   string `json:"payment_url,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
}

func (s *PaymentService) CreateOrder(ctx context.Context, req *CreateOrderReq) (*PaymentOrder, error) {
	var pkg model.PaymentPackage
	if err := s.db.First(&pkg, req.PackageID).Error; err != nil {
		return nil, fmt.Errorf("package not found")
	}
	
	if !pkg.IsActive {
		return nil, fmt.Errorf("package is not available")
	}
	
	orderID := fmt.Sprintf("ORD_%d_%d", req.UserID, time.Now().Unix())
	finalPrice := pkg.Price * (1 - pkg.Discount)
	
	transaction := &model.PaymentTransaction{
		UserID:        req.UserID,
		OrderID:       orderID,
		Provider:      req.Provider,
		Amount:        finalPrice,
		Currency:      pkg.Currency,
		CreditsAmount: pkg.Credits,
		Status:        "pending",
		Description:   fmt.Sprintf("购买积分套餐：%s", pkg.Name),
	}
	
	if err := s.db.Create(transaction).Error; err != nil {
		return nil, err
	}
	
	if req.Provider == "stripe" {
		stripeParams := &stripe.CheckoutSessionParams{
			PaymentMethodTypes: stripe.StringSlice([]string{"card", "alipay"}),
			LineItems: []*stripe.CheckoutSessionLineItemParams{
				{
					PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
						Currency: stripe.String(pkg.Currency),
						ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
							Name: stripe.String(pkg.Name),
						},
						UnitAmount: stripe.Int64(int64(pkg.Price * 100)),
					},
					Quantity: stripe.Int64(1),
				},
			},
			Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
			SuccessURL: stripe.String(req.SuccessURL + "?session_id={CHECKOUT_SESSION_ID}"),
			CancelURL:  stripe.String(req.CancelURL),
			Metadata: map[string]string{
				"order_id": orderID,
				"user_id":  fmt.Sprintf("%d", req.UserID),
				"credits":  fmt.Sprintf("%d", pkg.Credits),
			},
		}
		
		stripeSession, err := session.New(stripeParams)
		if err != nil {
			return nil, err
		}
		
		return &PaymentOrder{
			OrderID:    orderID,
			PaymentURL: stripeSession.URL,
		}, nil
	}
	
	return nil, fmt.Errorf("unsupported payment provider")
}

func (s *PaymentService) VerifyStripePayment(sessionID string) (*model.PaymentTransaction, error) {
	stripeSession, err := session.Get(sessionID, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid session id")
	}
	
	if stripeSession.PaymentStatus != "paid" {
		return nil, fmt.Errorf("payment not completed")
	}
	
	orderID := stripeSession.Metadata["order_id"]
	if orderID == "" {
		return nil, fmt.Errorf("order id not found")
	}
	
	transaction, err := s.updateTransactionStatus(orderID, "success", stripeSession.PaymentIntent.ID)
	if err != nil {
		return nil, err
	}
	
	return transaction, nil
}

func (s *PaymentService) updateTransactionStatus(orderID, status, providerPaymentID string) (*model.PaymentTransaction, error) {
	var transaction *model.PaymentTransaction
	
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var txn model.PaymentTransaction
		if err := tx.Where("order_id = ?", orderID).First(&txn).Error; err != nil {
			return err
		}
		
		txn.Status = status
		txn.ProviderPaymentID = providerPaymentID
		
		if status == "success" {
			now := time.Now()
			txn.PaidAt = &now
			
			var user model.User
			if err := tx.First(&user, txn.UserID).Error; err != nil {
				return err
			}
			
			user.CreditBalance = int(float64(user.CreditBalance) + float64(txn.CreditsAmount))
			user.TotalEarned = float64(user.TotalEarned) + float64(txn.CreditsAmount)
			
			if err := tx.Save(&user).Error; err != nil {
				return err
			}
		}
		
		return tx.Save(&txn).Error
	})
	
	if err != nil {
		return nil, err
	}
	
	return transaction, nil
}

func (s *PaymentService) GetPaymentPackages() ([]model.PaymentPackage, error) {
	var packages []model.PaymentPackage
	err := s.db.Where("is_active = ?", true).Order("sort_order ASC").Find(&packages).Error
	return packages, err
}
