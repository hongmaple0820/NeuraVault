# NeuraVault 部署与测试方案

## 目录

1. [环境配置](#1-环境配置)
2. [部署流程](#2-部署流程)
3. [测试方案](#3-测试方案)
4. [CI/CD 配置](#4-cicd-配置)
5. [监控与告警](#5-监控与告警)
6. [回滚方案](#6-回滚方案)

---

## 1. 环境配置

### 1.1 开发环境

| 组件 | 版本要求 | 安装命令 |
|------|---------|---------|
| Go | 1.21+ | `brew install go@1.21` |
| Node.js | 18+ | `brew install node@18` |
| Docker | 20+ | `brew install --cask docker` |
| SQLite | 3.39+ | `brew install sqlite` |

### 1.2 生产环境

| 服务器 | 配置要求 | 数量 | 用途 |
|--------|---------|------|------|
| 应用服务器 | 4 核 8GB | 2 | 后端 API + 前端 |
| 数据库 | 4 核 16GB | 1 | PostgreSQL |
| 缓存 | 2 核 4GB | 1 | Redis |
| 对象存储 | - | 1 | MinIO 集群 |

### 1.3 环境变量

#### 后端环境变量

```bash
# .env.production
GIN_MODE=release
DATABASE_URL=postgresql://user:pass@db-host:5432/neuravault
REDIS_URL=redis://redis-host:6379
JWT_SECRET=your-production-secret-key
STORAGE_TYPE=minio
MINIO_ENDPOINT=minio-host:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=neuravault
```

#### 前端环境变量

```bash
# .env.production
NEXT_PUBLIC_API_URL=https://api.neuravault.com
NEXT_PUBLIC_APP_URL=https://neuravault.com
```

---

## 2. 部署流程

### 2.1 Docker 部署（推荐）

#### 步骤 1：准备环境

```bash
# 克隆项目
git clone https://github.com/hongmaple0820/NeuraVault.git
cd NeuraVault

# 创建必要的目录
mkdir -p data/uploads data/logs

# 设置权限
chmod 755 data/
```

#### 步骤 2：配置环境变量

```bash
# 复制环境变量文件
cp .env.example .env

# 编辑环境变量
vim .env
```

#### 步骤 3：启动服务

```bash
# 一键启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

#### 步骤 4：验证部署

```bash
# 检查健康状态
curl http://localhost/health

# 测试 API
curl http://localhost:8080/api/v1/assets

# 访问前端
open http://localhost
```

### 2.2 二进制部署

#### 后端部署

```bash
#!/bin/bash
# deploy-backend.sh

# 1. 编译
cd neuravault-backend
go build -o server cmd/server/main.go

# 2. 传输到服务器
scp server user@server:/opt/neuravault/backend/

# 3. 配置 systemd 服务
sudo tee /etc/systemd/system/neuravault-backend.service > /dev/null <<'SERVICE'
[Unit]
Description=NeuraVault Backend Service
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=neuravault
WorkingDirectory=/opt/neuravault/backend
ExecStart=/opt/neuravault/backend/server
Restart=always
RestartSec=5
Environment="GIN_MODE=release"
Environment="DATABASE_URL=postgresql://..."

[Install]
WantedBy=multi-user.target
SERVICE

# 4. 启动服务
sudo systemctl daemon-reload
sudo systemctl enable neuravault-backend
sudo systemctl start neuravault-backend

# 5. 检查状态
sudo systemctl status neuravault-backend
```

#### 前端部署

```bash
#!/bin/bash
# deploy-frontend.sh

# 1. 编译
cd neuravault-frontend
npm ci
npm run build

# 2. 复制到 Nginx 目录
sudo cp -r out/* /var/www/neuravault/

# 3. 设置权限
sudo chown -R www-data:www-data /var/www/neuravault/
sudo chmod -R 755 /var/www/neuravault/

# 4. 重载 Nginx
sudo nginx -t
sudo systemctl reload nginx
```

### 2.3 健康检查

```bash
#!/bin/bash
# health-check.sh

echo "=== 后端健康检查 ==="
curl -s http://localhost:8080/health | jq .

echo -e "\n=== 数据库连接检查 ==="
docker-compose exec backend pg_isready -h db -U neuravault

echo -e "\n=== Redis 连接检查 ==="
docker-compose exec redis redis-cli ping

echo -e "\n=== MinIO 健康检查 ==="
docker-compose exec minio mc admin info local

echo -e "\n=== 前端页面检查 ==="
curl -s -o /dev/null -w "%{http_code}" http://localhost
```

---

## 3. 测试方案

### 3.1 单元测试

#### 后端测试

```bash
cd neuravault-backend

# 运行所有测试
go test ./... -v -race

# 生成覆盖率报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# 运行特定模块测试
go test ./internal/handlers -v -run TestDownloadAsset
go test ./internal/services -v -run TestWithdrawal
```

#### 测试用例示例

```go
// internal/handlers/trade_test.go
package handlers

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestDownloadAsset(t *testing.T) {
    // 1. 准备测试数据
    db := setupTestDB()
    handler := NewTradeHandler(db, nil)
    
    // 2. 创建测试用户和资源
    user := createUser(t, db, 1000)
    asset := createAsset(t, db, 100)
    
    // 3. 执行下载
    response := downloadAsset(handler, user, asset)
    
    // 4. 验证结果
    assert.Equal(t, 200, response.Code)
    assert.Equal(t, "OK", response.Data.Code)
    
    // 5. 验证数据库状态
    verifyUserBalance(t, db, user.ID, 900)
    verifyTransactionRecord(t, db, user.ID, asset.ID)
}
```

### 3.2 集成测试

#### API 集成测试脚本

```bash
#!/bin/bash
# api-integration-test.sh

BASE_URL="http://localhost:8080/api/v1"

echo "=== 1. 用户注册测试 ==="
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "test_user",
    "email": "test@example.com",
    "password": "password123"
  }')
echo "$REGISTER_RESPONSE" | jq .

echo -e "\n=== 2. 用户登录测试 ==="
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }')
TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.data.tokens.access_token')
echo "获取到 Token: $TOKEN"

echo -e "\n=== 3. 获取资源列表测试 ==="
curl -s "$BASE_URL/assets" | jq .

echo -e "\n=== 4. 下载资源测试（需要认证）==="
curl -s -X POST "$BASE_URL/assets/1/download" \
  -H "Authorization: Bearer $TOKEN" | jq .

echo -e "\n=== 5. 获取收益统计测试 ==="
curl -s "$BASE_URL/earnings" \
  -H "Authorization: Bearer $TOKEN" | jq .

echo -e "\n=== 6. 申请提现测试 ==="
curl -s -X POST "$BASE_URL/withdrawals" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 100,
    "payment_method": "alipay",
    "account_info": "{\"alipay_account\": \"test@example.com\", \"alipay_name\": \"测试用户\"}"
  }' | jq .

echo -e "\n=== 集成测试完成 ==="
```

### 3.3 端到端测试（E2E）

```bash
cd neuravault-frontend

# 安装 Playwright
npm install -D @playwright/test

# 运行 E2E 测试
npx playwright test

# 生成 HTML 报告
npx playwright test --reporter=html
```

#### E2E 测试用例

```typescript
// tests/e2e/download-flow.spec.ts
import { test, expect } from '@playwright/test';

test('完整的下载交易流程', async ({ page }) => {
  // 1. 访问首页
  await page.goto('http://localhost:3000');
  await expect(page).toHaveTitle(/NeuraVault/);

  // 2. 用户登录
  await page.click('text=登录');
  await page.fill('input[name="email"]', 'test@example.com');
  await page.fill('input[name="password"]', 'password123');
  await page.click('button[type="submit"]');
  await expect(page).toHaveURL(/\/dashboard/);

  // 3. 浏览资源
  await page.click('text=资源广场');
  await expect(page).toHaveURL(/\/assets/);

  // 4. 查看资源详情
  await page.click('.asset-card:first-child');
  await expect(page).toHaveURL(/\/assets\/\d+/);

  // 5. 下载资源
  await page.click('text=立即下载');
  await expect(page.locator('.ant-message-success')).toBeVisible();

  // 6. 验证下载记录
  await page.click('text=下载记录');
  await expect(page.locator('table')).toContainText('资源下载');
});
```

### 3.4 性能测试

#### 使用 k6 进行压力测试

```javascript
// performance-test.js
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 100 },   // 预热到 100 用户
    { duration: '1m', target: 100 },    // 保持 100 用户
    { duration: '30s', target: 500 },   // 增加到 500 用户
    { duration: '1m', target: 500 },    // 保持 500 用户
    { duration: '30s', target: 0 },     // 冷却
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],   // 95% 请求 < 500ms
    http_req_failed: ['rate<0.01'],     // 错误率 < 1%
  },
};

export default function () {
  // 模拟用户浏览资源
  const assets = http.get('http://localhost:8080/api/v1/assets');
  check(assets, { 'status was 200': (r) => r.status == 200 });
  
  sleep(1);
}
```

```bash
# 运行性能测试
k6 run performance-test.js

# 查看详细报告
k6 run --out json=results.json performance-test.js
```

### 3.5 安全测试

```bash
# SQL 注入测试
sqlmap -u "http://localhost:8080/api/v1/assets?id=1" --batch

# XSS 测试
xsstrike -u "http://localhost:3000/search?q=test" --batch

# 漏洞扫描
nmap --script http-vuln-* localhost:8080
```

---

## 4. CI/CD 配置

### 4.1 GitHub Actions

```yaml
# .github/workflows/ci-cd.yml
name: CI/CD Pipeline

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

jobs:
  # 后端测试
  backend-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Install dependencies
        working-directory: ./neuravault-backend
        run: go mod download
      
      - name: Run tests
        working-directory: ./neuravault-backend
        run: go test ./... -v -race -coverprofile=coverage.out
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          file: ./neuravault-backend/coverage.out

  # 前端测试
  frontend-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
      
      - name: Install dependencies
        working-directory: ./neuravault-frontend
        run: npm ci
      
      - name: Run tests
        working-directory: ./neuravault-frontend
        run: npm test
      
      - name: Build
        working-directory: ./neuravault-frontend
        run: npm run build

  # 部署到生产环境
  deploy-production:
    needs: [backend-test, frontend-test]
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Deploy to server
        uses: easingthemes/ssh-deploy@v3
        with:
          SSH_PRIVATE_KEY: ${{ secrets.SSH_PRIVATE_KEY }}
          REMOTE_HOST: ${{ secrets.PROD_HOST }}
          REMOTE_USER: deploy
          SOURCE: "."
          TARGET: /var/www/neuravault
      
      - name: Restart services
        run: |
          ssh -o StrictHostKeyChecking=no deploy@${{ secrets.PROD_HOST }} << 'ENDSSH'
            sudo systemctl restart neuravault-backend
            sudo systemctl restart nginx
          ENDSSH
```

---

## 5. 监控与告警

### 5.1 Prometheus 监控配置

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'neuravault-backend'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: /metrics
```

### 5.2 Grafana 仪表盘

关键监控指标：
- API 响应时间（P95 < 500ms）
- 错误率（< 1%）
- 并发用户数
- 数据库连接池使用率
- 磁盘使用率（< 80%）
- 内存使用率（< 85%）

### 5.3 告警规则

```yaml
# alert_rules.yml
groups:
  - name: neuravault
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.05
        for: 2m
        annotations:
          summary: "错误率过高"
      
      - alert: HighResponseTime
        expr: http_request_duration_seconds{quantile="0.95"} > 0.5
        for: 5m
        annotations:
          summary: "API 响应时间过长"
```

---

## 6. 回滚方案

### 6.1 回滚检查清单

在回滚前确认：
- [ ] 新版本存在严重 Bug
- [ ] 无法通过热修复解决
- [ ] 已通知相关人员
- [ ] 已备份当前数据库
- [ ] 已准备好上一个稳定版本的代码

### 6.2 回滚流程

```bash
#!/bin/bash
# rollback.sh

VERSION=$1  # 要回滚的版本号

echo "=== 开始回滚到版本 $VERSION ==="

# 1. 备份当前状态
git stash
git checkout main
COMMIT_HASH=$(git rev-parse HEAD)
echo "当前版本：$COMMIT_HASH"

# 2. 回滚代码
git fetch origin
git checkout $VERSION

# 3. 后端回滚
cd neuravault-backend
go build -o server cmd/server/main.go
sudo systemctl restart neuravault-backend

# 4. 前端回滚
cd ../neuravault-frontend
npm ci
npm run build
sudo cp -r out/* /var/www/neuravault/
sudo systemctl reload nginx

# 5. 验证服务
sleep 5
curl -s http://localhost/health | jq .

# 6. 通知团队
echo "回滚完成！版本：$VERSION"
```

### 6.3 数据库回滚

```bash
#!/bin/bash
# database-rollback.sh

# 1. 备份当前数据库
pg_dump neuravault > backup_$(date +%Y%m%d_%H%M%S).sql

# 2. 恢复到最后已知良好状态
psql neuravault < backup_20260428_120000.sql

# 3. 验证数据
psql neuravault -c "SELECT COUNT(*) FROM users;"
psql neuravault -c "SELECT COUNT(*) FROM transactions;"
```

---

## 附录

### A. 常用命令速查

```bash
# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f backend

# 重启服务
docker-compose restart backend

# 清理并重建
docker-compose down -v
docker-compose up -d

# 进入容器
docker-compose exec backend bash

# 数据库备份
docker-compose exec db pg_dump -U neuravault neuravault > backup.sql

# 性能分析
go tool pprof http://localhost:8080/debug/pprof/heap
```

### B. 故障排查指南

| 问题 | 可能原因 | 解决方案 |
|------|---------|---------|
| API 返回 500 | 数据库连接失败 | 检查 DATABASE_URL 配置 |
| 前端空白 | 静态资源 404 | 检查 Nginx 配置和构建输出 |
| 登录失败 | JWT Secret 不匹配 | 检查后端配置一致性 |
| 上传失败 | 磁盘空间不足 | `df -h` 检查磁盘使用 |

---

**文档版本**: V1.0  
**更新日期**: 2026-04-29  
**维护者**: NeuraVault Team
