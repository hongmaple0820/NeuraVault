# NeuraVault Backend

NeuraVault 后端服务 - AI 数字资产交易与共享平台

## 技术栈

- **语言**: Go 1.21
- **框架**: Gin
- **数据库**: SQLite (开发) / PostgreSQL (生产)
- **ORM**: GORM
- **缓存**: Redis
- **存储**: MinIO / 本地存储

## 快速开始

### 环境要求

- Go 1.21+
- Redis (可选)
- MinIO (可选，用于对象存储)

### 安装依赖

```bash
make deps
```

### 配置

复制环境变量文件并修改配置：

```bash
cp .env.example .env
```

### 运行

开发模式：

```bash
make dev
```

生产构建：

```bash
make build
./bin/neuravault
```

### 测试

```bash
make test
```

查看测试覆盖率：

```bash
make test-coverage
```

## 项目结构

```
neuravault-backend/
├── cmd/
│   └── server/          # 应用入口
├── internal/
│   ├── config/          # 配置管理
│   ├── database/        # 数据库连接
│   ├── handlers/        # HTTP Handlers
│   ├── middleware/      # 中间件
│   ├── models/          # 数据模型
│   ├── repository/      # 数据访问层
│   ├── services/        # 业务服务层
│   ├── storage/         # 存储服务
│   ├── moderation/      # 内容审核
│   └── utils/           # 工具函数
├── pkg/
│   ├── api/             # API 响应结构
│   └── errors/          # 错误定义
├── migrations/          # 数据库迁移
├── configs/             # 配置文件
├── scripts/             # 脚本
└── tests/               # 测试文件
```

## API 文档

启动服务后访问：`http://localhost:8080/swagger`

## 开发规范

### 代码风格

```bash
make fmt
```

### 代码检查

```bash
make check
```

## License

MIT
