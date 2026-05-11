package main

import (
	"fmt"
	"log"

	"github.com/neuravault/backend/internal/config"
	"github.com/neuravault/backend/internal/database"
	"github.com/neuravault/backend/internal/model"
	"github.com/neuravault/backend/internal/service"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	db.AutoMigrate(
		&model.User{},
		&model.Asset{},
		&model.Category{},
		&model.Transaction{},
		&model.Download{},
		&model.PaymentTransaction{},
		&model.PaymentPackage{},
		&model.WithdrawalRequest{},
		&model.Review{},
		&model.ReviewVote{},
		&model.ReviewReport{},
		&model.Notification{},
	)

	seedCategories(db)
	seedAdminUser(db)
	seedPaymentPackages(db)

	fmt.Println("Seed completed successfully!")
}

func seedCategories(db *gorm.DB) {
	categories := []model.Category{
		{Name: "AI 图片", ParentID: 0, SortOrder: 1},
		{Name: "AI 视频", ParentID: 0, SortOrder: 2},
		{Name: "AI 音乐", ParentID: 0, SortOrder: 3},
		{Name: "3D 模型", ParentID: 0, SortOrder: 4},
		{Name: "提示词包", ParentID: 0, SortOrder: 5},
		{Name: "风景", ParentID: 1, SortOrder: 1},
		{Name: "人物", ParentID: 1, SortOrder: 2},
		{Name: "动物", ParentID: 1, SortOrder: 3},
		{Name: "抽象", ParentID: 1, SortOrder: 4},
		{Name: "动画短片", ParentID: 2, SortOrder: 1},
		{Name: "特效素材", ParentID: 2, SortOrder: 2},
		{Name: "背景音乐", ParentID: 3, SortOrder: 1},
		{Name: "音效", ParentID: 3, SortOrder: 2},
		{Name: "角色", ParentID: 4, SortOrder: 1},
		{Name: "场景", ParentID: 4, SortOrder: 2},
		{Name: "Midjourney", ParentID: 5, SortOrder: 1},
		{Name: "Stable Diffusion", ParentID: 5, SortOrder: 2},
		{Name: "DALL-E", ParentID: 5, SortOrder: 3},
	}

	for _, cat := range categories {
		var existing model.Category
		result := db.Where("name = ?", cat.Name).First(&existing)
		if result.Error == gorm.ErrRecordNotFound {
			if err := db.Create(&cat).Error; err != nil {
				log.Printf("Failed to create category %s: %v", cat.Name, err)
			} else {
				fmt.Printf("Created category: %s\n", cat.Name)
			}
		}
	}
}

func seedAdminUser(db *gorm.DB) {
	userService := service.NewUserService(db)

	var existing model.User
	result := db.Where("user_type = ?", "admin").First(&existing)
	if result.Error == gorm.ErrRecordNotFound {
		user, err := userService.CreateUser("admin", "admin@neuravault.com", "admin123456")
		if err != nil {
			log.Fatalf("Failed to create admin user: %v", err)
		}

		db.Model(user).Updates(map[string]interface{}{
			"user_type": "admin",
			"status":    "active",
		})

		fmt.Printf("Created admin user: %s (email: admin@neuravault.com, password: admin123456)\n", user.Username)
	} else {
		fmt.Println("Admin user already exists")
	}
}

func seedPaymentPackages(db *gorm.DB) {
	packages := []model.PaymentPackage{
		{Name: "新手套餐", Description: "适合初次体验的用户", Credits: 100, Price: 9.99, Currency: "USD", Discount: 0, IsActive: true, SortOrder: 1},
		{Name: "进阶套餐", Description: "适合日常使用的用户", Credits: 500, Price: 39.99, Currency: "USD", Discount: 0.2, IsActive: true, SortOrder: 2},
		{Name: "专业套餐", Description: "适合专业创作者", Credits: 1200, Price: 79.99, Currency: "USD", Discount: 0.25, IsActive: true, SortOrder: 3},
		{Name: "企业套餐", Description: "适合团队和企业用户", Credits: 5000, Price: 299.99, Currency: "USD", Discount: 0.3, IsActive: true, SortOrder: 4},
	}

	for _, pkg := range packages {
		var existing model.PaymentPackage
		result := db.Where("name = ?", pkg.Name).First(&existing)
		if result.Error == gorm.ErrRecordNotFound {
			if err := db.Create(&pkg).Error; err != nil {
				log.Printf("Failed to create package %s: %v", pkg.Name, err)
			} else {
				fmt.Printf("Created package: %s\n", pkg.Name)
			}
		} else {
			db.Model(&existing).Updates(map[string]interface{}{
				"credits":    pkg.Credits,
				"price":      pkg.Price,
				"discount":   pkg.Discount,
				"sort_order": pkg.SortOrder,
			})
			fmt.Printf("Updated package: %s\n", pkg.Name)
		}
	}
}
