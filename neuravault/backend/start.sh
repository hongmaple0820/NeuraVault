#!/bin/bash

# NeuraVault 后端启动脚本

# 设置环境变量
export SERVER_PORT=${SERVER_PORT:-8080}
export DATABASE_URL=${DATABASE_URL:-sqlite://./data/neuravault.db}
export LOG_LEVEL=${LOG_LEVEL:-info}

# 创建必要的目录
mkdir -p data logs uploads

# 运行服务
echo "Starting NeuraVault backend server..."
go run cmd/main.go
