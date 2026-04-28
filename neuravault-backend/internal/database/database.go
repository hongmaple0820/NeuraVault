package database

import (
	"fmt"
	"log"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 数据库连接实例
type DB struct {
	*gorm.DB
}

// InitDatabase 初始化数据库连接
func InitDatabase(dsn string) (*DB, error) {
	if dsn == "" {
		dsn = "sqlite://./data/neuravault.db?_foreign_keys=on"
	}

	var dialector gorm.Dialector
	dbType := "sqlite"

	// 检测数据库类型
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		dialector = postgres.Open(dsn)
		dbType = "postgres"
		log.Println("Using PostgreSQL database")
	} else if strings.HasPrefix(dsn, "sqlite") {
		// SQLite: sqlite://./data.db 或 sqlite:./data.db
		sqlitePath := strings.TrimPrefix(dsn, "sqlite://")
		sqlitePath = strings.TrimPrefix(sqlitePath, "sqlite:")
		dialector = sqlite.Open(sqlitePath)
		log.Printf("Using SQLite database: %s", sqlitePath)
	} else {
		return nil, fmt.Errorf("unsupported database type: %s", dsn)
	}

	// 配置日志级别
	logLevel := logger.Info
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// 获取底层 SQL DB 并配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)
	if dbType == "postgres" {
		sqlDB.SetMaxOpenConns(100)
	} else {
		sqlDB.SetMaxOpenConns(1) // SQLite only supports one writer
	}

	log.Printf("Database initialized successfully (%s)", dbType)

	return &DB{DB: db}, nil
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// BeginTx 开始事务
func (db *DB) BeginTx() *gorm.DB {
	return db.Begin()
}
