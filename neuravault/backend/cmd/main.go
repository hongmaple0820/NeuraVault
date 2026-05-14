package main

import (
	"log"

	"github.com/neuravault/backend/internal/config"
	"github.com/neuravault/backend/internal/database"
	"github.com/neuravault/backend/internal/handler"
	"github.com/neuravault/backend/internal/middleware"
	"github.com/neuravault/backend/internal/utils"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化 JWT Secret
	utils.InitJWTSecret(cfg.JWTSecret)

	// 初始化日志
	if err := config.InitLogger(cfg); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}

	// 连接数据库
	_, err = database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// 自动迁移
	db, _ := database.Connect(cfg.DatabaseURL)
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化 Gin 引擎
	r := handler.NewRouter(cfg)

	// 应用中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// 启动服务器
	addr := ":" + cfg.ServerPort
	log.Printf("Starting server on %s", addr)
	
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}