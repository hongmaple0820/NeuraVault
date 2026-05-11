package database

import (
	"github.com/neuravault/backend/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database interface {
	Close() error
	AutoMigrate(models ...interface{}) error
}

type SQLiteDB struct {
	db *gorm.DB
}

func Connect(dsn string) (*gorm.DB, error) {
	// 解析 SQLite DSN - 移除 sqlite:// 前缀
	path := dsn
	if len(path) > 10 && path[:10] == "sqlite://" {
		path = path[10:]
	}
	
	// 如果是相对路径，添加 ./ 前缀
	if path[0] != '/' && path[0] != '.' {
		path = "./" + path
	}
	
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func (s *SQLiteDB) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (s *SQLiteDB) AutoMigrate(models ...interface{}) error {
	return s.db.AutoMigrate(models...)
}

func Migrate(db *gorm.DB) error {
	// 导入所有模型并迁移
	models := getModels()
	
	for _, model := range models {
		if err := db.AutoMigrate(model); err != nil {
			return err
		}
	}
	
	return nil
}

func getModels() []interface{} {
	return []interface{}{
		&model.User{},
		&model.Asset{},
		&model.Category{},
		&model.Transaction{},
		&model.Download{},
		&model.Withdrawal{},
		&model.PaymentTransaction{},
		&model.PaymentPackage{},
		&model.WithdrawalRequest{},
		&model.Review{},
		&model.ReviewVote{},
		&model.ReviewReport{},
		&model.Notification{},
	}
}
