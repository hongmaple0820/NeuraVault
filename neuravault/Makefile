.PHONY: help dev build test clean

# 默认目标
help:
	@echo "NeuraVault Makefile"
	@echo ""
	@echo "可用命令:"
	@echo "  make dev      - 启动开发环境"
	@echo "  make build    - 构建生产镜像"
	@echo "  make test     - 运行测试"
	@echo "  make clean    - 清理构建文件"
	@echo ""

# 启动开发环境
dev:
	@echo "启动开发环境..."
	docker-compose up -d redis minio
	@echo "等待服务启动..."
	@sleep 2
	cd backend && go run cmd/main.go &
	cd frontend && npm run dev

# 构建生产镜像
build:
	@echo "构建 Docker 镜像..."
	docker-compose build

# 运行测试
test:
	@echo "运行后端测试..."
	cd backend && go test -v ./...
	@echo "运行前端测试..."
	cd frontend && npm test

# 清理
clean:
	@echo "清理构建文件..."
	docker-compose down -v
	rm -rf backend/data/*
	rm -rf backend/uploads/*
	rm -rf backend/logs/*

# 数据库迁移
migrate:
	@echo "执行数据库迁移..."
	cd backend && go run cmd/migrate/main.go

# 生成 API 文档
docs:
	@echo "生成 API 文档..."
	swag init -g cmd/main.go -o ./backend/docs
