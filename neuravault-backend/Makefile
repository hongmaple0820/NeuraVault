.PHONY: build run test clean migrate dev

# 变量
BINARY_NAME=neuravault
GO=go
GOFMT=gofmt

# 默认目标
all: build

# 下载依赖
deps:
	$(GO) mod download
	$(GO) mod tidy

# 构建
build: deps
	$(GO) build -o bin/$(BINARY_NAME) ./cmd/server

# 运行
run:
	$(GO) run ./cmd/server

# 开发模式 (热重载)
dev: deps
	air ./cmd/server || $(GO) run ./cmd/server

# 测试
test:
	$(GO) test -v ./...

# 测试覆盖率
test-coverage:
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# 代码格式化
fmt:
	$(GOFMT) -s -w .
	golangci-lint run --fix

# 清理
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# 数据库迁移
migrate:
	$(GO) run ./scripts/migrate.go

# 种子数据
seed:
	$(GO) run ./scripts/seed.go

# 检查
check:
	golangci-lint run

# 帮助
help:
	@echo "NeuraVault Backend Makefile"
	@echo ""
	@echo "Targets:"
	@echo "  build        - 构建项目"
	@echo "  run          - 运行项目"
	@echo "  dev          - 开发模式运行"
	@echo "  test         - 运行测试"
	@echo "  test-coverage- 测试覆盖率报告"
	@echo "  fmt          - 格式化代码"
	@echo "  clean        - 清理构建文件"
	@echo "  migrate      - 运行数据库迁移"
	@echo "  seed         - 导入种子数据"
	@echo "  help         - 显示帮助信息"
