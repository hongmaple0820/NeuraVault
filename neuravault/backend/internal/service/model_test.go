package service

import (
	"testing"

	"github.com/neuravault/backend/internal/model"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestModelDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	
	err = db.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Review{},
		&model.ReviewVote{},
		&model.ReviewReport{},
		&model.PaymentTransaction{},
		&model.PaymentPackage{},
	)
	if err != nil {
		panic("failed to migrate database")
	}
	
	return db
}

func TestReviewModel_Create(t *testing.T) {
	db := setupTestModelDB()
	userService := NewUserService(db)

	buyer, _ := userService.CreateUser("reviewer", "review@test.com", "password123")

	t.Run("成功创建评价", func(t *testing.T) {
		review := model.Review{
			UserID:  buyer.ID,
			AssetID: 1,
			Rating:  5,
			Content: "很好的资源！",
			Title:   "非常满意",
		}
		
		err := db.Create(&review).Error
		assert.NoError(t, err)
		assert.NotZero(t, review.ID)
		assert.Equal(t, 5, review.Rating)
		assert.Equal(t, "visible", review.Status)
	})
}

func TestPaymentTransactionModel_Create(t *testing.T) {
	db := setupTestModelDB()
	userService := NewUserService(db)

	user, _ := userService.CreateUser("payer", "pay@test.com", "password123")

	t.Run("成功创建支付记录", func(t *testing.T) {
		payment := model.PaymentTransaction{
			UserID:        user.ID,
			OrderID:       "order_123456",
			Amount:        9.99,
			Currency:      "usd",
			Status:        "pending",
			CreditsAmount: 1000,
			Provider:      "stripe",
		}
		
		err := db.Create(&payment).Error
		assert.NoError(t, err)
		assert.NotZero(t, payment.ID)
		assert.Equal(t, "pending", payment.Status)
		assert.Equal(t, int64(1000), payment.CreditsAmount)
	})
}

func TestPaymentPackageModel_Create(t *testing.T) {
	db := setupTestModelDB()

	t.Run("成功创建积分套餐", func(t *testing.T) {
		pkg := model.PaymentPackage{
			Name:        "基础套餐",
			Description: "100 积分",
			Credits:     100,
			Price:       9.99,
			Currency:    "USD",
			IsActive:    true,
		}
		
		err := db.Create(&pkg).Error
		assert.NoError(t, err)
		assert.NotZero(t, pkg.ID)
		assert.Equal(t, "基础套餐", pkg.Name)
	})
}

func TestCategoryModel_Create(t *testing.T) {
	db := setupTestModelDB()

	t.Run("成功创建分类", func(t *testing.T) {
		category := model.Category{
			Name:      "图片分类",
			SortOrder: 1,
			ParentID:  0,
		}
		
		err := db.Create(&category).Error
		assert.NoError(t, err)
		assert.NotZero(t, category.ID)
		assert.Equal(t, "图片分类", category.Name)
	})
}
