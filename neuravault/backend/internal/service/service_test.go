package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/neuravault/backend/internal/model"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var testDBCounter int

func setupTestDB() *gorm.DB {
	testDBCounter++
	dbName := fmt.Sprintf("file:test_%d?mode=memory&cache=shared", testDBCounter)
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(
		&model.User{},
		&model.Transaction{},
		&model.Download{},
		&model.Asset{},
		&model.Category{},
		&model.Review{},
		&model.ReviewVote{},
		&model.ReviewReport{},
		&model.PaymentPackage{},
		&model.PaymentTransaction{},
		&model.Notification{},
	)

	return db
}

func setupTestData(db *gorm.DB) (*model.User, *model.User, *model.Asset) {
	userSvc := NewUserService(db)
	buyer, _ := userSvc.CreateUser("buyer", "buyer@test.com", "password123")
	creator, _ := userSvc.CreateUser("creator", "creator@test.com", "password123")
	db.Model(&model.User{}).Where("id = ?", creator.ID).Updates(map[string]interface{}{
		"user_type":     "creator",
		"creator_level": 2,
	})

	category := &model.Category{Name: "Test"}
	db.Create(category)

	asset := &model.Asset{
		CreatorID:    creator.ID,
		Title:        "Test Asset",
		Description:  "A test asset",
		AssetType:    "image",
		CategoryID:   category.ID,
		FileURL:      "/test/file.png",
		FileSize:     1024,
		FileFormat:   "png",
		PriceCredits: 50,
		LicenseType:  "personal",
		Status:       "approved",
	}
	db.Omit("Tags").Create(asset)

	db.First(&creator, creator.ID)

	return buyer, creator, asset
}

func TestUserService_CreateUser(t *testing.T) {
	db := setupTestDB()
	service := NewUserService(db)

	t.Run("成功创建用户", func(t *testing.T) {
		user, err := service.CreateUser("testuser", "test@example.com", "password123")

		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "testuser", user.Username)
		assert.Equal(t, "test@example.com", user.Email)
		assert.Equal(t, 100, user.CreditBalance)
		assert.NotEmpty(t, user.PasswordHash)
	})
}

func TestUserService_GetUserByEmail(t *testing.T) {
	db := setupTestDB()
	service := NewUserService(db)

	createdUser, _ := service.CreateUser("finduser", "find@example.com", "password123")

	t.Run("找到用户", func(t *testing.T) {
		user, err := service.GetUserByEmail("find@example.com")

		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, createdUser.ID, user.ID)
	})

	t.Run("用户不存在", func(t *testing.T) {
		user, err := service.GetUserByEmail("nonexistent@example.com")

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "user not found")
	})
}

func TestUserService_VerifyPassword(t *testing.T) {
	db := setupTestDB()
	service := NewUserService(db)

	t.Run("密码验证成功", func(t *testing.T) {
		user, _ := service.CreateUser("verifyuser", "verify@example.com", "correctpassword")

		valid := service.VerifyPassword(user.PasswordHash, "correctpassword")
		assert.True(t, valid)
	})

	t.Run("密码验证失败", func(t *testing.T) {
		user, _ := service.CreateUser("verifyuser2", "verify2@example.com", "correctpassword")

		valid := service.VerifyPassword(user.PasswordHash, "wrongpassword")
		assert.False(t, valid)
	})
}

func TestUserService_AddCredits(t *testing.T) {
	db := setupTestDB()
	service := NewUserService(db)

	user, _ := service.CreateUser("credituser", "credit@example.com", "password123")

	t.Run("增加积分成功", func(t *testing.T) {
		err := service.AddCredits(user.ID, 50)
		assert.NoError(t, err)

		updatedUser, _ := service.GetUserByID(user.ID)
		assert.Equal(t, 150, updatedUser.CreditBalance)
	})

	t.Run("扣除积分成功", func(t *testing.T) {
		err := service.DeductCredits(user.ID, 30)
		assert.NoError(t, err)

		updatedUser, _ := service.GetUserByID(user.ID)
		assert.Equal(t, 120, updatedUser.CreditBalance)
	})

	t.Run("余额不足扣除失败", func(t *testing.T) {
		err := service.DeductCredits(user.ID, 10000)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient balance")
	})
}

func TestUserService_DuplicateUser(t *testing.T) {
	db := setupTestDB()
	service := NewUserService(db)

	_, _ = service.CreateUser("uniqueuser", "unique@example.com", "password123")

	t.Run("重复邮箱创建失败", func(t *testing.T) {
		_, err := service.CreateUser("anotheruser", "unique@example.com", "password123")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "email already exists")
	})

	t.Run("重复用户名创建失败", func(t *testing.T) {
		_, err := service.CreateUser("uniqueuser", "another@example.com", "password123")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "username already exists")
	})
}

func TestContentModerationService_ModerateText(t *testing.T) {
	db := setupTestDB()
	service := NewContentModerationService(db)

	t.Run("正常文本通过", func(t *testing.T) {
		issues, err := service.moderateText("这是一个正常的 AI 生成作品描述")
		assert.NoError(t, err)
		assert.Empty(t, issues)
	})
}

func TestTradeService_DownloadAsset(t *testing.T) {
	db := setupTestDB()
	tradeSvc := NewTradeService(db)

	buyer, creator, asset := setupTestData(db)

	t.Run("成功购买下载", func(t *testing.T) {
		info, err := tradeSvc.DownloadAsset(context.Background(), buyer.ID, asset.ID)

		assert.NoError(t, err)
		_ = info

		updatedBuyer, _ := NewUserService(db).GetUserByID(buyer.ID)
		assert.Equal(t, 50, updatedBuyer.CreditBalance)

		updatedCreator, _ := NewUserService(db).GetUserByID(creator.ID)
		assert.Equal(t, 130, updatedCreator.CreditBalance)

		var download model.Download
		db.Where("user_id = ? AND asset_id = ?", buyer.ID, asset.ID).First(&download)
		assert.Equal(t, asset.ID, download.AssetID)
		assert.Equal(t, 50, download.CreditsPaid)
	})

	t.Run("重复购买返回nil", func(t *testing.T) {
		info, err := tradeSvc.DownloadAsset(context.Background(), buyer.ID, asset.ID)
		assert.NoError(t, err)
		assert.Nil(t, info)
	})

	t.Run("资源不存在", func(t *testing.T) {
		_, err := tradeSvc.DownloadAsset(context.Background(), buyer.ID, 9999)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "asset not found")
	})

	t.Run("余额不足", func(t *testing.T) {
		poorUser, _ := NewUserService(db).CreateUser("pooruser", "poor@test.com", "password123")
		NewUserService(db).DeductCredits(poorUser.ID, 90)

		_, err := tradeSvc.DownloadAsset(context.Background(), poorUser.ID, asset.ID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient balance")
	})
}

func TestTradeService_CreatorSharePercent(t *testing.T) {
	t.Run("L1 创作者分成50%", func(t *testing.T) {
		assert.Equal(t, 0.50, getCreatorSharePercent(1))
	})
	t.Run("L2 创作者分成60%", func(t *testing.T) {
		assert.Equal(t, 0.60, getCreatorSharePercent(2))
	})
	t.Run("L3 创作者分成70%", func(t *testing.T) {
		assert.Equal(t, 0.70, getCreatorSharePercent(3))
	})
	t.Run("L4 创作者分成80%", func(t *testing.T) {
		assert.Equal(t, 0.80, getCreatorSharePercent(4))
	})
	t.Run("默认分成50%", func(t *testing.T) {
		assert.Equal(t, 0.50, getCreatorSharePercent(0))
	})
}

func TestModerationService_ApproveReject(t *testing.T) {
	db := setupTestDB()
	moderationSvc := NewContentModerationService(db)

	_, _, asset := setupTestData(db)
	asset.Status = "pending"
	db.Save(asset)

	t.Run("通过审核", func(t *testing.T) {
		err := moderationSvc.ApproveAsset(asset.ID)
		assert.NoError(t, err)

		var updated model.Asset
		db.First(&updated, asset.ID)
		assert.Equal(t, "approved", updated.Status)
		assert.NotNil(t, updated.PublishedAt)
	})

	t.Run("拒绝审核", func(t *testing.T) {
		asset2 := &model.Asset{
			CreatorID:    asset.CreatorID,
			Title:        "Pending Asset",
			Description:  "To be rejected",
			AssetType:    "image",
			FileURL:      "/test/file2.png",
			FileSize:     512,
			PriceCredits: 10,
			LicenseType:  "personal",
			Status:       "pending",
		}
		db.Omit("Tags").Create(asset2)

		err := moderationSvc.RejectAsset(asset2.ID, "inappropriate content")
		assert.NoError(t, err)

		var updated model.Asset
		db.First(&updated, asset2.ID)
		assert.Equal(t, "rejected", updated.Status)
	})

	t.Run("获取待审核列表", func(t *testing.T) {
		asset3 := &model.Asset{
			CreatorID:    asset.CreatorID,
			Title:        "Another Pending",
			Description:  "Waiting review",
			AssetType:    "image",
			FileURL:      "/test/file3.png",
			FileSize:     256,
			PriceCredits: 20,
			LicenseType:  "personal",
			Status:       "pending",
		}
		db.Omit("Tags").Create(asset3)

		result, err := moderationSvc.GetPendingAssets(1, 10)
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, result.Total, int64(1))
	})
}

func TestReviewService_CreateReview(t *testing.T) {
	db := setupTestDB()
	reviewSvc := NewReviewService(db)
	tradeSvc := NewTradeService(db)

	buyer, _, asset := setupTestData(db)

	_, _ = tradeSvc.DownloadAsset(context.Background(), buyer.ID, asset.ID)

	t.Run("成功创建评论", func(t *testing.T) {
		review, err := reviewSvc.CreateReview(context.Background(), &CreateReviewReq{
			UserID:  buyer.ID,
			AssetID: asset.ID,
			Rating:  5,
			Title:   "Great asset",
			Content: "Very useful",
		})

		assert.NoError(t, err)
		assert.NotNil(t, review)
		assert.Equal(t, 5, review.Rating)
		assert.Equal(t, "Great asset", review.Title)
	})

	t.Run("评分超出范围", func(t *testing.T) {
		_, err := reviewSvc.CreateReview(context.Background(), &CreateReviewReq{
			UserID:  buyer.ID,
			AssetID: asset.ID,
			Rating:  6,
			Title:   "Bad rating",
			Content: "Invalid",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "rating must be between 1 and 5")
	})

	t.Run("重复评论失败", func(t *testing.T) {
		_, err := reviewSvc.CreateReview(context.Background(), &CreateReviewReq{
			UserID:  buyer.ID,
			AssetID: asset.ID,
			Rating:  4,
			Title:   "Another review",
			Content: "Duplicate",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already reviewed")
	})
}

func TestReviewService_GetReviews(t *testing.T) {
	db := setupTestDB()
	reviewSvc := NewReviewService(db)
	tradeSvc := NewTradeService(db)

	buyer, _, asset := setupTestData(db)
	_, _ = tradeSvc.DownloadAsset(context.Background(), buyer.ID, asset.ID)

	_, _ = reviewSvc.CreateReview(context.Background(), &CreateReviewReq{
		UserID:  buyer.ID,
		AssetID: asset.ID,
		Rating:  4,
		Title:   "Good",
		Content: "Nice work",
	})

	t.Run("获取评论列表", func(t *testing.T) {
		result, err := reviewSvc.GetReviews(context.Background(), &GetReviewsReq{
			AssetID:  asset.ID,
			Page:     1,
			PageSize: 10,
		})

		assert.NoError(t, err)
		assert.GreaterOrEqual(t, result.Total, int64(1))
	})
}

func TestPaymentService_GetPaymentPackages(t *testing.T) {
	db := setupTestDB()
	paymentSvc := NewPaymentService(db)

	pkg := &model.PaymentPackage{
		Name:      "Starter",
		Credits:   100,
		Price:     9.99,
		Currency:  "usd",
		IsActive:  true,
		SortOrder: 1,
	}
	db.Create(pkg)

	t.Run("获取套餐列表", func(t *testing.T) {
		packages, err := paymentSvc.GetPaymentPackages()
		assert.NoError(t, err)
		assert.Len(t, packages, 1)
		assert.Equal(t, "Starter", packages[0].Name)
	})
}
