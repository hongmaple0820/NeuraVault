# NeuraVault

AI 生成数字资产交易与共享平台

> **项目状态**: ✅ 已完成 Phase 1-10 (完整功能版本)
>
> **最新**: Phase 10 - 邮件通知、评论系统、Stripe 支付集成
>
> **下一个**: Phase 11 - 性能优化与监控

## 📖 文档导航

- 📘 [开发者指南](DEVELOPER_GUIDE.md) - 开发环境搭建、编码规范
- 📗 [测试指南](TESTING_GUIDE.md) - 测试策略、最佳实践
- 📙 [部署指南](DEPLOYMENT.md) - 生产环境部署
- 📄 [API 文档](API.md) - 完整 API 接口文档
- 📋 [API 使用示例](API_EXAMPLES.md) - cURL/JS/Go 调用示例
- 📊 [Phase 10 功能文档](PHASE10_FEATURES.md) - 新功能详细说明

## 📁 项目结构

```
neuravault/
├── backend/                  # Go 后端 (Gin 框架)
│   ├── cmd/server/          # 应用入口
│   ├── internal/            # 内部包
│   │   ├── config/          # 配置管理
│   │   ├── handler/         # HTTP 处理器
│   │   ├── model/           # 数据模型
│   │   ├── service/         # 业务逻辑层
│   │   ├── middleware/      # 中间件
│   │   └── pkg/             # 工具包
│   ├── pkg/                 # 公共库
│   └── data/                # 本地存储（SQLite + 上传文件）
├── frontend/                # Next.js 14 前端
│   ├── src/
│   │   ├── app/             # Next.js 14 App Router
│   │   ├── components/      # React 组件
│   │   ├── stores/          # 状态管理 (Zustand)
│   │   ├── lib/             # 工具函数
│   │   └── types/           # TypeScript 类型
│   ├── public/              # 静态资源
│   └── e2e/                 # E2E 测试
├── docker-compose.yaml         # 开发环境
├── docker-compose.prod.yaml    # 生产环境
├── Dockerfile.prod             # 生产构建
├── nginx/                      # Nginx 配置
└── docs/                       # 项目文档
    ├── DEVELOPER_GUIDE.md      # 开发者指南
    ├── TESTING_GUIDE.md        # 测试指南
    ├── DEPLOYMENT.md           # 部署指南
    ├── API.md                  # API 文档
    └── PHASE10_FEATURES.md     # Phase 10 功能文档
```

## 🚀 快速开始

### 方式一：手动启动（推荐用于开发）

**1. 启动后端**

```bash
cd backend

# 安装依赖
go mod download

# 复制配置文件
cp internal/config/config.yaml.example internal/config/config.yaml

# 运行开发服务器
go run cmd/server/main.go
```

后端服务运行在 http://localhost:8080

**2. 启动前端**

```bash
cd frontend

# 安装依赖
pnpm install

# 创建环境变量文件
cp .env.local.example .env.local

# 运行开发服务器
pnpm run dev
```

前端服务运行在 http://localhost:3000

### 方式二：Docker Compose（完整环境）

```bash
# 启动所有服务（PostgreSQL + Redis + 应用）
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

### 访问地址

| 服务 | 地址 | 说明 |
|------|------|------|
| 前端 | http://localhost:3000 | 用户界面 |
| 后端 API | http://localhost:8080 | RESTful API |
| Swagger | http://localhost:8080/swagger/index.html | API 文档 |
| PostgreSQL | localhost:5432 | 数据库 |
| Redis | localhost:6379 | 缓存服务 |

## 💻 技术栈

### 后端 (Go)
- **语言**: Go 1.21
- **框架**: Gin (HTTP Web 框架)
- **数据库**: SQLite (开发) / PostgreSQL (生产)
- **ORM**: GORM
- **认证**: JWT (go-jose)
- **加密**: bcrypt
- **验证**: validator
- **日志**: Zap
- **测试**: testing + testify/assert
- **文档**: Swagger

### 前端 (TypeScript/React)
- **框架**: Next.js 14
- **语言**: TypeScript
- **UI 库**: Ant Design
- **状态管理**: Zustand
- **数据请求**: Axios + TanStack Query
- **样式**: TailwindCSS
- **测试**: Jest + Testing Library
- **E2E**: Playwright

### 基础设施
- **容器化**: Docker + Docker Compose
- **Web 服务器**: Nginx
- **缓存**: Redis
- **对象存储**: MinIO (本地) / AWS S3 (生产)
- **支付**: Stripe
- **邮件**: SMTP (SendGrid/SES)

## ✅ 已完成功能

### Phase 1: 项目初始化
- [x] 后端项目骨架 (Go + Gin)
- [x] 前端项目骨架 (Next.js 14)
- [x] 数据库设计 (用户、资源、交易等模型)
- [x] Docker 开发环境

### Phase 2: 用户系统
- [x] 用户注册/登录 (JWT 认证)
- [x] 密码加密存储 (bcrypt)
- [x] 用户状态管理 (Zustand)
- [x] 登录/注册页面

### Phase 3: 资源管理系统
- [x] 文件存储 (本地/MinIO 策略模式)
- [x] 资源 CRUD 操作
- [x] 文件上传验证
- [x] 资源列表/详情页
- [x] 资源上传页面

### Phase 4: 审核系统
- [x] 自动内容审核 (框架)
- [x] 人工审核后端接口
- [x] 审核管理页面

### Phase 5: 交易系统
- [x] 积分账户管理
- [x] 下载购买流程 (事务一致性)
- [x] 创作者分成计算
- [x] 交易记录

### Phase 6: 搜索与通知
- [x] 全文搜索服务
- [x] 搜索缓存与热门搜索
- [x] 通知系统 (系统/交易/互动)
- [x] 通知中心页面

### Phase 7: 管理后台
- [x] 仪表盘数据统计
- [x] 用户管理功能
- [x] 通知中心

### Phase 8: 测试与优化
- [x] 后端单元测试
- [x] 性能优化与缓存
- [x] 前端错误处理
- [x] API 文档
- [x] E2E 测试配置

### Phase 9: 生产部署
- [x] 生产 Docker 配置
- [x] Nginx 反向代理
- [x] 环境变量管理
- [x] 日志优化

### Phase 10: 增强功能
- [x] 邮件通知服务
- [x] 评论和评分系统
- [x] Stripe 支付集成
- [x] 钱包和充值功能
- [x] 品牌色统一

## API 接口

详细 API 文档请参考：[API.md](API.md)

### 核心接口

#### 认证
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录
- `POST /api/v1/auth/logout` - 用户登出

#### 资源
- `GET /api/v1/assets` - 资源列表
- `GET /api/v1/assets/:id` - 资源详情
- `POST /api/v1/assets` - 上传资源 (需认证)
- `POST /api/v1/assets/:id/download` - 下载资源 (需认证)

#### 搜索
- `GET /api/v1/assets/search?q=keyword` - 搜索资源
- `GET /api/v1/assets/suggestions?q=keyword` - 搜索建议
- `GET /api/v1/assets/hot-searches` - 热门搜索

#### 通知
- `GET /api/v1/notifications` - 通知列表
- `POST /api/v1/notifications/:id/read` - 标记已读
- `GET /api/v1/notifications/unread-count` - 未读数量

#### 审核（管理员）
- `GET /api/v1/review/pending` - 待审核列表
- `POST /api/v1/review/:id/approve` - 通过审核
- `POST /api/v1/review/:id/reject` - 拒绝审核

#### 管理后台（管理员）
- `GET /api/v1/admin/dashboard` - 仪表盘数据
- `GET /api/v1/admin/users` - 用户列表
- `PUT /api/v1/admin/users/:id` - 管理用户
- `POST /api/v1/admin/users/:id/credits` - 调整积分

## 快速开始

### 开发环境

**方式一：手动启动**

```bash
# 启动后端
cd backend
go mod download
go run cmd/main.go

# 启动前端
cd frontend
npm install
npm run dev
```

**方式二：Docker Compose**

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

### 生产环境

详细部署指南请参考：[DEPLOYMENT.md](DEPLOYMENT.md)

```bash
# 1. 配置环境变量
cp .env.production.example .env
# 编辑 .env 设置实际值

# 2. 启动所有服务
docker-compose -f docker-compose.prod.yaml up -d

# 3. 访问应用
# http://localhost
```

## 环境变量

详细配置参考：`.env.production.example`

### 后端核心配置
```bash
SERVER_PORT=8080
DATABASE_URL=postgres://user:password@localhost:5432/neuravault
REDIS_URL=redis://localhost:6379
JWT_SECRET=your-secret-key-change-in-production
STORAGE_TYPE=minio
LOG_LEVEL=info
```

### 前端核心配置
```bash
NEXT_PUBLIC_API_URL=/api/v1
NEXT_PUBLIC_APP_URL=https://your-domain.com
```

## 测试

```bash
# 后端单元测试
cd backend && go test -v ./...

# 前端 E2E 测试
cd frontend && npm run test:e2e
```
cd frontend && npm test
```

## License

Copyright © 2024 NeuraVault
