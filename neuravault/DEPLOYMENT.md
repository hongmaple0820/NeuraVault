# NeuraVault 快速部署指南

## 开发环境部署

### 方式一：手动启动（推荐开发使用）

#### 1. 启动后端服务

```bash
cd backend

# 安装依赖
go mod download

# 创建必要目录
mkdir -p data logs uploads

# 启动服务
go run cmd/main.go
```

后端将在 `http://localhost:8080` 启动

#### 2. 启动前端服务

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端将在 `http://localhost:3000` 启动

### 方式二：Docker Compose（推荐生产使用）

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 生产环境部署

### 1. 服务器准备

推荐配置：
- **CPU**: 2 核+
- **内存**: 4GB+
- **存储**: 20GB+
- **系统**: Ubuntu 20.04+

### 2. 安装依赖

```bash
# 安装 Docker
curl -fsSL https://get.docker.com | sh

# 安装 Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
```

### 3. 部署应用

```bash
# 克隆项目
git clone <repository-url> neuravault
cd neuravault

# 配置环境变量
cp .env.example .env
# 编辑 .env 文件，设置生产环境配置

# 构建并启动
docker-compose -f docker-compose.prod.yaml up -d
```

### 4. 配置 Nginx 反向代理

```nginx
server {
    listen 80;
    server_name your-domain.com;
    
    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
    
    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 5. 配置 SSL 证书（推荐）

```bash
# 使用 Let's Encrypt
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d your-domain.com
```

## 环境变量配置

### 后端环境变量

```bash
# .env
SERVER_PORT=8080
DATABASE_URL=sqlite://./data/neuravault.db
REDIS_URL=redis://redis:6379
JWT_SECRET=your-super-secret-key-change-in-production
STORAGE_TYPE=local
LOG_LEVEL=info
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=neuravault
```

### 前端环境变量

```bash
# .env.local
NEXT_PUBLIC_API_URL=/api/v1
NEXT_PUBLIC_APP_URL=https://your-domain.com
```

## 数据库迁移

### SQLite → PostgreSQL

1. **安装 PostgreSQL**

```bash
sudo apt install postgresql postgresql-contrib
```

2. **创建数据库**

```bash
sudo -u postgres psql
CREATE DATABASE neuravault;
CREATE USER neuravault WITH PASSWORD 'your-password';
GRANT ALL PRIVILEGES ON DATABASE neuravault TO neuravault;
\q
```

3. **更新配置**

```bash
# 修改 .env
DATABASE_URL=postgres://neuravault:your-password@localhost:5432/neuravault
```

4. **数据迁移**

```bash
# 导出 SQLite 数据
sqlite3 data/neuravault.db ".dump" > dump.sql

# 导入 PostgreSQL
psql -U neuravault -d neuravault < dump.sql
```

## 性能优化

### 1. 启用 Redis 缓存

```bash
# docker-compose.yaml 已包含 Redis 服务
# 确保后端配置中 REDIS_URL 正确
```

### 2. 配置 MinIO 对象存储

```bash
# 修改 STORAGE_TYPE=minio
# 配置 MinIO 连接信息
```

### 3. 启用 CDN

将静态资源（图片、视频等）托管到 CDN：

- Cloudflare（免费）
- AWS CloudFront
- 阿里云 CDN

### 4. 数据库优化

```sql
-- 添加索引
CREATE INDEX idx_assets_status ON assets(status);
CREATE INDEX idx_assets_created_at ON assets(created_at);
CREATE INDEX idx_downloads_user_id ON downloads(user_id);
CREATE INDEX idx_downloads_asset_id ON downloads(asset_id);
```

## 监控和日志

### 1. 查看应用日志

```bash
# 后端日志
docker-compose logs backend

# 前端日志
docker-compose logs frontend
```

### 2. 配置监控（可选）

```bash
# Prometheus + Grafana 监控
docker-compose -f docker-compose.monitoring.yaml up -d
```

访问 `http://localhost:3000` 查看 Grafana 仪表盘

## 常见问题

### Q: 后端启动失败

A: 检查端口是否被占用
```bash
lsof -i :8080
kill -9 <PID>
```

### Q: 前端无法连接后端

A: 检查反向代理配置和 CORS 设置

### Q: 文件上传失败

A: 检查 uploads 目录权限
```bash
chmod -R 755 uploads
```

### Q: 数据库迁移错误

A: 确保 SQLite 和 PostgreSQL 版本兼容

## 备份和恢复

### 备份数据库

```bash
# SQLite
cp data/neuravault.db backup-$(date +%Y%m%d).db

# PostgreSQL
pg_dump -U neuravault neuravault > backup-$(date +%Y%m%d).sql
```

### 恢复数据库

```bash
# SQLite
cp backup-20240101.db data/neuravault.db

# PostgreSQL
psql -U neuravault neuravault < backup-20240101.sql
```

## 更新部署

```bash
# 拉取最新代码
git pull

# 重新构建
docker-compose build

# 重启服务
docker-compose restart
```

## 安全建议

1. **修改默认密码**: MinIO、数据库、JWT Secret
2. **启用 HTTPS**: 使用 Let's Encrypt 免费证书
3. **配置防火墙**: 只开放必要端口
4. **定期备份**: 每天自动备份数据库
5. **更新依赖**: 定期检查安全更新

## 技术支持

如遇到部署问题，请查阅：
- 项目文档：`README.md`
- 技术设计：`.monkeycode/specs/neuravault-prov1.0.0/design.md`
- 提交 Issue: GitHub Issues
