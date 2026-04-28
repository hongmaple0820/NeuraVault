package database

import (
	"github.com/neuravault/backend/internal/models"
	"gorm.io/gorm"
)

// Migrate 运行数据库迁移
func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.User{},
		&models.Asset{},
		&models.Category{},
		&models.Transaction{},
		&models.Download{},
		&models.Withdrawal{},
		&models.Review{},
		&models.RefreshToken{},
	)
	if err != nil {
		return err
	}

	// 创建默认分类
	createDefaultCategories(db)

	return nil
}

// createDefaultCategories 创建默认分类
func createDefaultCategories(db *gorm.DB) {
	categories := []models.Category{
		{ID: 1, Name: "图片", ParentID: nil, SortOrder: 1},
		{ID: 2, Name: "视频", ParentID: nil, SortOrder: 2},
		{ID: 3, Name: "音乐", ParentID: nil, SortOrder: 3},
		{ID: 4, Name: "3D 模型", ParentID: nil, SortOrder: 4},
		{ID: 5, Name: "提示词", ParentID: nil, SortOrder: 5},
	}

	for _, cat := range categories {
		var count int64
		db.Model(&models.Category{}).Where("id = ?", cat.ID).Count(&count)
		if count == 0 {
			db.Create(&cat)
		}
	}
}
