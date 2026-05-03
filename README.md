# NeuraVault（智创金库）

NeuraVault 是一个 AI 生成数字资产交易平台，支持图片、视频、音乐、3D 模型、提示词等多模态资源的上传、交易和共享。

![Version](https://img.shields.io/badge/version-PROV1.0.0-blue)
![License](https://img.shields.io/badge/license-MIT-green)

## 项目概述

### 核心功能

- **资源管理**：支持图片、视频、音频、3D 模型、AI 提示词的上传和展示
- **交易商城**：积分充值、资源购买、下载交易
- **创作者平台**：资源上传、收益管理、提现申请
- **审核系统**：自动审核 + 人工审核双重保障
- **管理后台**：用户管理、资源审核、提现审批

### 技术栈

| 层级 | 技术选型 |
|------|---------|
| **后端** | Go 1.21 + Gin + GORM |
| **前端** | Next.js 14 + TypeScript + Ant Design |
| **数据库** | SQLite（开发）/ PostgreSQL（生产） |
| **对象存储** | MinIO / Local Storage |
| **缓存** | Redis |
| **部署** | Docker + Docker Compose |

---

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- Docker & Docker Compose（可选）

### 方式一：Docker 部署（推荐）

```bash
# 1. 克隆项目
git clone https://github.com/hongmaple0820/NeuraVault.git
cd NeuraVault

# 2. 启动所有服务
docker-compose up -d

# 3. 查看服务状态
docker-compose ps

# 4. 访问应用
# 前端：http://localhost
# 后端 API: http://localhost:8080
# 管理后台：http://localhost/admin
```

### 方式二：本地开发

#### 后端启动

```bash
# 1. 进入后端目录
cd neuravault-backend

# 2. 安装依赖
go mod download

# 3. 创建数据目录
mkdir -p data

# 4. 启动服务
go run cmd/server/main.go

# 后端服务运行在 http://localhost:8080
```

#### 前端启动

```bash
# 1. 进入前端目录
cd neuravault-frontend

# 2. 安装依赖
npm install

# 3. 启动开发服务器
npm run dev

# 前端服务运行在 http://localhost:3000
```

---

## 项目结构

```
NeuraVault/
├── neuravault-backend/        # 后端项目
│   ├── cmd/server/           # 应用入口
│   ├── internal/             # 内部包
│   │   ├── config/          # 配置管理
│   │   ├── database/        # 数据库连接
│   │   ├── handlers/        # HTTP Handler
│   │   ├── middleware/      # 中间件
│   │   ├── models/          # 数据模型
│   │   └── services/        # 业务服务
│   ├── pkg/api/             # API 响应格式
│   ├── configs/             # 配置文件
│   └── Makefile             # 构建脚本
├── neuravault-frontend/      # 前端项目
│   ├── src/
│   │   ├── app/             # Next.js 页面
│   │   ├── components/      # React 组件
│   │   ├── services/        # API 服务
│   │   ├── stores/          # 状态管理
│   │   └── types/           # TypeScript 类型
│   ├── package.json
│   └── next.config.js
├── docker-compose.yaml       # Docker 编排
├── nginx.conf               # Nginx 配置
└── README.md                # 项目文档
```

---

## API 文档

### 认证接口

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/v1/auth/register` | 用户注册 | ❌ |
| POST | `/api/v1/auth/login` | 用户登录 | ❌ |
| POST | `/api/v1/auth/refresh` | 刷新 Token | ❌ |
| GET | `/api/v1/users/profile` | 获取个人信息 | ✅ |
| PUT | `/api/v1/users/profile` | 更新个人信息 | ✅ |

### 资源接口

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/assets` | 获取资源列表 | ❌ |
| GET | `/api/v1/assets/:id` | 获取资源详情 | ❌ |
| POST | `/api/v1/assets` | 创建资源 | ✅ |
| PUT | `/api/v1/assets/:id` | 更新资源 | ✅ |
| DELETE | `/api/v1/assets/:id` | 删除资源 | ✅ |
| POST | `/api/v1/assets/:id/download` | 下载资源 | ✅ |

### 交易接口

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/transactions` | 交易记录 | ✅ |
| GET | `/api/v1/earnings` | 收益统计 | ✅ |
| POST | `/api/v1/withdrawals` | 申请提现 | ✅ |
| GET | `/api/v1/withdrawals` | 提现记录 | ✅ |

### 管理后台接口

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/admin/dashboard` | 仪表盘数据 | ✅ Admin |
| GET | `/api/v1/admin/withdrawals` | 提现申请列表 | ✅ Admin |
| POST | `/api/v1/admin/withdrawals/:id/approve` | 批准提现 | ✅ Admin |
| POST | `/api/v1/admin/withdrawals/:id/reject` | 拒绝提现 | ✅ Admin |
| GET | `/api/v1/admin/reviews/pending` | 待审核列表 | ✅ Admin |
| POST | `/api/v1/admin/reviews/:id/approve` | 审核通过 | ✅ Admin |
| POST | `/api/v1/admin/reviews/:id/reject` | 审核拒绝 | ✅ Admin |

---

## 测试方案

### 后端测试

```bash
cd neuravault-backend

# 运行单元测试
go test ./... -v

# 运行测试并生成覆盖率报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# 运行特定包的测试
go test ./internal/handlers -v
go test ./internal/services -v
```

#### 测试覆盖率目标

| 模块 | 目标覆盖率 |
|------|-----------|
| Handlers | >80% |
| Services | >85% |
| Models | >70% |
| 整体 | >80% |

### 前端测试

```bash
cd neuravault-frontend

# 运行单元测试
npm test

# 运行 E2E 测试（需要启动服务）
npm run test:e2e

# 生成测试报告
npm run test:coverage
```

### API 测试

使用 Postman 或 curl 测试 API：

#### 1. 用户注册

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

#### 2. 用户登录

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

#### 3. 获取资源列表

```bash
curl http://localhost:8080/api/v1/assets
```

#### 4. 下载资源（需要认证）

```bash
curl -X POST http://localhost:8080/api/v1/assets/1/download \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

---

## 配置说明

### 后端配置

配置文件位于 `configs/config.yaml`：

```yaml
server:
  port: "8080"
  mode: "debug"  # debug, release, test

database:
  url: "sqlite://./data/neuravault.db"
  # 生产环境使用 PostgreSQL:
  # url: "postgresql://user:password@localhost:5432/neuravault"

redis:
  url: "redis://localhost:6379"

storage:
  type: "local"  # local, minio
  local:
    base_dir: "./uploads"
    base_url: "http://localhost:8080/uploads"
  minio:
    endpoint: "localhost:9000"
    access_key: "minioadmin"
    secret_key: "minioadmin"
    bucket: "neuravault"

jwt:
  secret_key: "your-secret-key"
  access_expiry: 15  # minutes
  refresh_expiry: 10080  # minutes (7 days)
```

### 前端配置

环境变量文件 `.env.local`：

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_APP_URL=http://localhost:3000
```

---

## 部署指南

### 生产环境部署

#### 1. 编译后端

```bash
cd neuravault-backend

# 编译二进制文件
go build -o server cmd/server/main.go

# 设置环境变量
export GIN_MODE=release
export DATABASE_URL="postgresql://user:pass@host:5432/neuravault"

# 启动服务
./server
```

#### 2. 构建前端

```bash
cd neuravault-frontend

# 设置环境变量
export NEXT_PUBLIC_API_URL=https://api.yourdomain.com

# 构建生产版本
npm run build

# 启动生产服务器
npm start
```

#### 3. Nginx 配置

示例 Nginx 配置：

```nginx
server {
    listen 80;
    server_name yourdomain.com;

    # 前端静态文件
    location / {
        root /path/to/neuravault-frontend/out;
        try_files $uri $uri/ /index.html;
    }

    # 后端 API 代理
    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # 静态资源
    location /uploads/ {
        alias /path/to/uploads/;
    }
}
```

### Docker 部署

```bash
# 使用 Docker Compose 一键部署
docker-compose -p neuravault up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

---

## 故障排查

### 常见问题

#### 后端启动失败

1. **端口被占用**
   ```bash
   lsof -i :8080
   kill -9 <PID>
   ```

2. **数据库连接失败**
   ```bash
   # 检查 SQLite 文件权限
   ls -la data/
   chmod 755 data/
   ```

#### 前端构建失败

1. **清理缓存**
   ```bash
   rm -rf node_modules .next
   npm install
   ```

2. **版本检查**
   ```bash
   node -v  # 需要 >= 18
   npm -v
   ```

### 日志查看

```bash
# 后端日志
tail -f neuravault-backend/logs/app.log

# Docker 日志
docker-compose logs backend
docker-compose logs frontend
```

---

## 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

---

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

---

## 联系方式

- 项目地址：https://github.com/hongmaple0820/NeuraVault
- 问题反馈：https://github.com/hongmaple0820/NeuraVault/issues

---

**版本号**: PROV1.0.0  
**最后更新**: 2026-04-29
