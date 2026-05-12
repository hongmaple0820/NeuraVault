# NeuraVault 开发者指南

本指南旨在帮助开发者快速了解 NeuraVault 项目的代码结构、开发规范和最佳实践。

## 📁 项目结构

### 后端 (Go)

```
backend/
├── cmd/
│   └── server/
│       └── main.go           # 应用入口
├── internal/
│   ├── config/               # 配置管理
│   │   ├── config.go         # 配置加载与解析
│   │   └── config.yaml       # 配置文件模板
│   ├── handler/              # HTTP 处理器
│   │   ├── router.go         # 路由注册
│   │   ├── auth_handler.go   # 认证相关
│   │   ├── admin_handler.go  # 管理功能
│   │   ├── payment_handler.go# 支付功能
│   │   └── review_handler.go # 评论功能
│   ├── model/                # 数据模型
│   │   ├── user.go           # 用户模型
│   │   ├── asset.go          # 资源模型
│   │   ├── payment.go        # 支付模型
│   │   ├── review.go         # 评论模型
│   │   └── transaction.go    # 交易模型
│   ├── service/              # 业务逻辑层
│   │   ├── user_service.go   # 用户服务
│   │   ├── asset_service.go  # 资源服务
│   │   ├── payment_service.go# 支付服务
│   │   ├── review_service.go # 评论服务
│   │   └── service_test.go   # 服务层测试
│   ├── middleware/           # 中间件
│   │   ├── auth.go           # JWT 认证
│   │   ├── cors.go           # 跨域处理
│   │   └── ratelimit.go      # 限流
│   └── pkg/                  # 工具包
│       ├── storage/          # 文件存储
│       ├── validator/        # 文件验证
│       └── email/            # 邮件发送
├── pkg/                      # 公共库
├── go.mod                    # Go 模块定义
└── go.sum                    # 依赖锁定
```

### 前端 (Next.js)

```
frontend/
├── src/
│   ├── app/                  # Next.js 14 App Router
│   │   ├── layout.tsx        # 根布局
│   │   ├── page.tsx          # 首页
│   │   ├── login/            # 登录页面
│   │   ├── register/         # 注册页面
│   │   ├── assets/           # 资源浏览
│   │   ├── wallet/           # 钱包页面
│   │   ├── topup/            # 充值页面
│   │   └── dashboard/        # 用户后台
│   ├── components/           # React 组件
│   │   ├── layout/           # 布局组件
│   │   ├── asset/            # 资源相关组件
│   │   ├── wallet/           # 钱包组件
│   │   └── reviews/          # 评论组件
│   ├── stores/               # 状态管理 (Zustand)
│   │   ├── user.ts           # 用户状态
│   │   └── wallet.ts         # 钱包状态
│   ├── lib/                  # 工具函数
│   │   ├── api.ts            # API 客户端
│   │   └── utils.ts          # 通用工具
│   └── types/                # TypeScript 类型
├── public/                   # 静态资源
├── package.json              # 依赖定义
└── tsconfig.json             # TypeScript 配置
```

## 🛠 开发环境搭建

### 前置要求

- Go >= 1.21
- Node.js >= 18
- pnpm >= 8
- SQLite (开发环境) / PostgreSQL (生产环境)

### 后端开发环境

```bash
# 1. 进入后端目录
cd backend

# 2. 安装依赖
go mod download

# 3. 复制配置文件
cp internal/config/config.yaml.example internal/config/config.yaml

# 4. 运行开发服务器
go run cmd/server/main.go
```

**配置说明**：

```yaml
server:
  port: 8080

database:
  driver: sqlite
  sqlite:
    path: data/neuravault.db

jwt:
  secret_key: your-secret-key-change-in-production
  expire_hours: 24

storage:
  type: local
  local:
    base_dir: data/uploads
```

### 前端开发环境

```bash
# 1. 进入前端目录
cd frontend

# 2. 安装依赖 (使用全局安装模式)
pnpm install

# 3. 启动开发服务器
pnpm run dev
```

**环境变量** (.env.local):

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_SITE_URL=http://localhost:3000
```

## 🧪 测试

### 后端测试

```bash
# 运行所有测试
go test ./...

# 运行指定包测试
go test ./internal/service/...

# 运行测试并显示详细输出
go test ./... -v

# 运行测试并生成覆盖率报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

**测试规范**：

1. 测试文件命名：`{target}_test.go`
2. 测试函数命名：`Test{Target}_{Scenario}`
3. 使用 `table-driven tests` 测试多种场景
4. 使用内存数据库 (`file::memory:`) 进行测试

### 前端测试

```bash
# 运行单元测试
pnpm test

# 运行 E2E 测试
pnpm test:e2e

# 生成覆盖率报告
pnpm test --coverage
```

## 📝 编码规范

### Go 代码规范

1. **命名规范**
   - 包名：小写，无下划线（如 `user`, `payment`）
   - 类型：PascalCase（如 `UserService`, `PaymentRequest`）
   - 变量：camelCase（如 `userID`, `totalAmount`）
   - 常量：PascalCase 或全大写（如 `MaxRetries`, `API_VERSION`）

2. **错误处理**
   ```go
   // ✅ 正确：明确检查错误
   user, err := s.GetUserByID(id)
   if err != nil {
       if errors.Is(err, gorm.ErrRecordNotFound) {
           return nil, errors.New("user not found")
       }
       return nil, err
   }
   
   // ❌ 错误：忽略错误
   user, _ := s.GetUserByID(id)
   ```

3. **结构体组织**
   ```go
   type User struct {
       ID           int64     `gorm:"primaryKey" json:"id"`
       Username     string    `gorm:"size:50;uniqueIndex" json:"username"`
       Email        string    `gorm:"size:255;uniqueIndex" json:"email"`
       PasswordHash string    `gorm:"not null" json:"-"`  // 不导出到 JSON
       CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
   }
   ```

### TypeScript/React 规范

1. **组件命名**
   ```typescript
   // ✅ 组件：PascalCase
   export default function AssetCard() { }
   
   // ✅ Hook: camelCase 且以 use 开头
   export function useWallet() { }
   ```

2. **Props 类型定义**
   ```typescript
   interface AssetCardProps {
       id: number
       title: string
       price: number
       imageUrl?: string  // 可选属性
   }
   
   export default function AssetCard({ id, title, price }: AssetCardProps) { }
   ```

3. **状态管理**
   ```typescript
   // ✅ 使用 Zustand 管理全局状态
   export const useUserStore = create<UserState>()((set) => ({
       user: null,
       setUser: (user) => set({ user }),
       logout: () => set({ user: null }),
   }))
   ```

## 🗄 数据库

### 表结构

主要数据表：

1. **users** - 用户表
2. **assets** - 资源表
3. **categories** - 分类表
4. **transactions** - 交易记录
5. **downloads** - 下载记录
6. **payments** - 支付记录
7. **reviews** - 评论表
8. **notifications** - 通知表

### 迁移

使用 GORM 的 AutoMigrate：

```go
// 在 main.go 中
db.AutoMigrate(
    &model.User{},
    &model.Asset{},
    &model.Category{},
    &model.Payment{},
    &model.Review{},
)
```

**生产环境**建议使用迁移工具：

```bash
# 使用 golang-migrate
migrate create -ext sql -dir migrations create_users_table

# 执行迁移
migrate -path migrations -database "postgres://..." up
```

## 🔐 安全

### JWT 认证

所有需要认证的 API 端点都需要提供 JWT Token：

```go
// 在请求头中添加
Authorization: Bearer <your-token>
```

### 密码加密

使用 bcrypt 加密：

```go
// 加密
hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 验证
err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
```

### 文件上传验证

1. 检查 MIME 类型
2. 限制文件大小
3. 使用安全的文件名
4. 存储在非公开目录

## 📄 API 文档

完整 API 文档请参阅 [API.md](./API.md)

主要端点：

### 认证
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录
- `POST /api/v1/auth/logout` - 用户登出

### 资源
- `GET /api/v1/assets` - 获取资源列表
- `GET /api/v1/assets/:id` - 获取资源详情
- `POST /api/v1/assets` - 上传资源
- `DELETE /api/v1/assets/:id` - 删除资源

### 支付
- `GET /api/v1/packages` - 获取积分套餐
- `POST /api/v1/payments/create` - 创建支付订单
- `POST /api/v1/payments/webhook` - Stripe Webhook

### 评论
- `GET /api/v1/reviews/asset/:id` - 获取资源评论
- `POST /api/v1/reviews` - 创建评论
- `PUT /api/v1/reviews/:id` - 更新评论
- `DELETE /api/v1/reviews/:id` - 删除评论

## 🚀 部署

参考 [DEPLOYMENT.md](./DEPLOYMENT.md) 了解详细部署步骤。

### Docker 部署

```bash
# 构建生产镜像
docker build -f Dockerfile.prod -t neuravault:latest .

# 使用 docker-compose 启动
docker-compose -f docker-compose.prod.yaml up -d
```

### 手动部署

```bash
# 后端
go build -o neuravault cmd/server/main.go
./neuravault

# 前端
pnpm build
pnpm start
```

## 🤝 贡献指南

1. Fork 项目仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 📖 学习资源

- [Gin Web Framework](https://gin-gonic.com/docs/)
- [GORM](https://gorm.io/docs/)
- [Next.js Documentation](https://nextjs.org/docs)
- [Ant Design](https://ant.design/docs/react/introduce-cn)
- [Stripe API](https://stripe.com/docs/api)

## 💬 获取帮助

遇到问题？

1. 查看现有 Issues
2. 提交新 Issue
3. 联系开发团队

---

最后更新：2026-05-08
