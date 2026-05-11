# NeuraVault 测试指南

本指南介绍 NeuraVault 项目的测试策略、测试框架和最佳实践。

## 📋 测试策略

### 测试金字塔

NeuraVault 遵循经典的测试金字塔模型：

```
         /\
        /  \        E2E Tests (少量)
       /----\
      /      \      Integration Tests (适量)
     /--------\
    /          \    Unit Tests (大量)
   /------------\
```

1. **单元测试** (Unit Tests) - 基础，数量最多
2. **集成测试** (Integration Tests) - 验证模块间交互
3. **E2E 测试** (End-to-End Tests) - 验证完整用户流程

### 测试覆盖目标

| 模块 | 覆盖率目标 | 优先级 |
|------|-----------|--------|
| Service 层 | >= 80% | 🔴 高 |
| Handler 层 | >= 70% | 🔴 高 |
| Model 层 | >= 90% | 🟡 中 |
| 前端组件 | >= 60% | 🟡 中 |
| E2E 流程 | 核心流程 | 🔴 高 |

## 🔧 后端测试 (Go)

### 测试框架

使用 `testing` + `testify/assert`：

```go
package service

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestUserService_CreateUser(t *testing.T) {
    // Arrange
    db := setupTestDB()
    service := NewUserService(db)
    
    // Act
    user, err := service.CreateUser("testuser", "test@example.com", "password123")
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, user)
    assert.Equal(t, "testuser", user.Username)
}
```

### 测试数据库

使用内存 SQLite：

```go
func setupTestDB() *gorm.DB {
    db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
    if err != nil {
        panic("failed to connect database")
    }
    
    // 自动迁移所有需要的表
    db.AutoMigrate(&model.User{}, &model.Asset{}, &model.Transaction{})
    
    return db
}
```

### 测试最佳实践

#### 1. Table-Driven Tests（表格驱动测试）

测试多种场景：

```go
func TestUserService_CreateUser(t *testing.T) {
    db := setupTestDB()
    service := NewUserService(db)
    
    tests := []struct {
        name        string
        username    string
        email       string
        password    string
        expectErr   bool
        errContains string
    }{
        {"成功创建", "user1", "u1@test.com", "pass123", false, ""},
        {"重复邮箱", "user2", "u1@test.com", "pass123", true, "email already exists"},
        {"重复用户名", "user1", "u2@test.com", "pass123", true, "username already exists"},
        {"密码太短", "user3", "u3@test.com", "123", true, "password too short"},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            user, err := service.CreateUser(tt.username, tt.email, tt.password)
            
            if tt.expectErr {
                assert.Error(t, err)
                if tt.errContains != "" {
                    assert.Contains(t, err.Error(), tt.errContains)
                }
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, user)
            }
        })
    }
}
```

#### 2. Mock 外部依赖

Mock 文件存储：

```go
type mockStorage struct {
    files map[string][]byte
}

func (m *mockStorage) Upload(file multipart.File, path string) (string, error) {
    content, _ := io.ReadAll(file)
    m.files[path] = content
    return "https://test.storage/" + path, nil
}

func TestAssetService_CreateAsset(t *testing.T) {
    db := setupTestDB()
    storage := &mockStorage{files: make(map[string][]byte)}
    service := NewAssetService(db, storage)
    
    // 测试逻辑...
}
```

#### 3. 测试清理

使用 `t.Cleanup`：

```go
func TestSomething(t *testing.T) {
    db := setupTestDB()
    
    t.Cleanup(func() {
        // 清理测试数据
        db.Exec("DELETE FROM users")
        db.Exec("DELETE FROM assets")
    })
    
    // 测试逻辑...
}
```

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行指定包测试
go test ./internal/service/...

# 详细输出
go test ./... -v

# 只运行匹配的测试
go test ./... -run TestUserService

# 显示覆盖率
go test ./... -cover

# 生成覆盖率报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## 🎨 前端测试 (TypeScript/React)

### 测试框架

使用 `Jest` + `React Testing Library`：

```typescript
import { render, screen, fireEvent } from '@testing-library/react'
import TopupPage from '@/app/topup/page'

describe('TopupPage', () => {
    it('渲染充值套餐列表', async () => {
        render(<TopupPage />)
        
        // 等待数据加载
        await screen.findByText('积分充值')
        
        // 验证套餐显示
        expect(screen.getByText('基础套餐')).toBeInTheDocument()
        expect(screen.getByText('专业套餐')).toBeInTheDocument()
    })
    
    it('用户可以充值套餐', async () => {
        render(<TopupPage />)
        
        await screen.findByText('积分充值')
        
        // 点击充值按钮
        const buyButton = screen.getByText('立即购买')
        fireEvent.click(buyButton)
        
        // 验证跳转或弹窗
        expect(window.location.pathname).toBe('/payment/result')
    })
})
```

### Mock API 请求

```typescript
// __mocks__/axios.ts
export default {
    get: jest.fn(() => Promise.resolve({ data: {} })),
    post: jest.fn(() => Promise.resolve({ data: {} })),
}

// 在测试中使用
import api from '@/lib/api'

jest.mock('axios')

it('获取充值套餐', async () => {
    const mockPackages = [
        { id: 1, name: '基础套餐', price: 9.99 }
    ]
    
    ;(api.get as jest.Mock).mockResolvedValue({ data: mockPackages })
    
    render(<TopupPage />)
    
    await screen.findByText('基础套餐')
    expect(api.get).toHaveBeenCalledWith('/packages')
})
```

### 测试自定义 Hooks

```typescript
import { renderHook, act } from '@testing-library/react'
import { useWallet } from '@/hooks/useWallet'

describe('useWallet', () => {
    it('初始化钱包状态', () => {
        const { result } = renderHook(() => useWallet())
        
        expect(result.current.balance).toBe(0)
        expect(result.current.loading).toBe(false)
    })
    
    it('充值更新余额', async () => {
        const { result } = renderHook(() => useWallet())
        
        await act(async () => {
            await result.current.topup(100)
        })
        
        expect(result.current.balance).toBe(100)
    })
})
```

### E2E 测试 (Playwright)

```typescript
import { test, expect } from '@playwright/test'

test.describe('充值流程', () => {
    test('完整充值流程', async ({ page }) => {
        // 1. 访问首页
        await page.goto('http://localhost:3000')
        
        // 2. 点击充值按钮
        await page.click('text=充值')
        await expect(page).toHaveURL('http://localhost:3000/topup')
        
        // 3. 选择套餐
        await page.click('text=基础套餐')
        await page.click('text=立即购买')
        
        // 4. 完成支付（模拟）
        await page.fill('[name=card-number]', '4242424242424242')
        await page.click('text=支付')
        
        // 5. 验证结果
        await expect(page.locator('text=支付成功')).toBeVisible()
    })
    
    test('未登录用户跳转登录', async ({ page }) => {
        await page.goto('http://localhost:3000/wallet')
        
        // 应该跳转到登录页
        await expect(page).toHaveURL('http://localhost:3000/login')
    })
})
```

### 运行前端测试

```bash
# 单元测试
pnpm test

# 监听模式
pnpm test --watch

# E2E 测试
pnpm test:e2e

# E2E 带 UI
pnpm test:e2e --ui

# 生成覆盖率
pnpm test --coverage
```

## 📊 测试报告

### 后端覆盖率报告

```bash
# 生成 HTML 报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# 在浏览器打开
open coverage.html
```

### 前端覆盖率报告

```bash
# 运行测试并生成报告
pnpm test --coverage

# 查看报告
open coverage/lcov-report/index.html
```

## ✅ 测试检查清单

### 单元测试检查

- [ ] 测试正常场景
- [ ] 测试边界条件（最小值、最大值、空值）
- [ ] 测试错误处理
- [ ] 测试边界情况（负数、0、特殊字符）
- [ ] Mock 外部依赖
- [ ] 不依赖真实网络/数据库（集成测试除外）

### 集成测试检查

- [ ] 测试模块间交互
- [ ] 测试数据库操作
- [ ] 测试文件上传/下载
- [ ] 测试支付流程
- [ ] 测试第三方服务集成

### E2E 测试检查

- [ ] 用户注册登录流程
- [ ] 资源上传流程
- [ ] 购买支付流程
- [ ] 评论发布流程
- [ ] 钱包充值流程

## 🐛 调试测试

### Go 测试调试

```bash
# 只运行一个测试
go test ./... -run ^TestUserService_CreateUser$ -v

# 打印日志
go test ./... -v -args -test.v

# 跳过特定测试
go test ./... -skip TestSlow
```

### 前端测试调试

```typescript
// 在测试中添加调试信息
it('something', () => {
    console.log('Debug: state =', state)
    debugger // 在 Jest 中使用 --inspect-brk
    
    // 或使用 testing-library 的 debug
    const { container } = render(<Component />)
    container.debug()
})
```

## 📝 测试命名规范

### Go 测试命名

```go
// 格式：Test{Target}_{Scenario}
func TestUserService_CreateUser_Success(t *testing.T) {}
func TestUserService_CreateUser_DuplicateEmail(t *testing.T) {}
func TestUserService_CreateUser_InvalidPassword(t *testing.T) {}

// 子测试命名
t.Run("成功创建用户", func(t *testing.T) {})
t.Run("邮箱重复返回错误", func(t *testing.T) {})
```

### TypeScript 测试命名

```typescript
describe('UserService', () => {
    describe('createUser', () => {
        it('应该成功创建用户', async () => {})
        it('应该拒绝重复邮箱', async () => {})
        it('应该拒绝弱密码', async () => {})
    })
})
```

## 🎯 测试优先级

### P0 - 必须测试（核心业务逻辑）

- 用户认证（注册、登录）
- 支付流程
- 资源购买
- 积分变动

### P1 - 应该测试（重要功能）

- 资源上传
- 评论发布
- 钱包管理
- 搜索筛选

### P2 - 可以测试（辅助功能）

- UI 样式
- 错误消息文本
- 日志记录
- 邮件发送

## 🔗 相关文档

- [开发者指南](./DEVELOPER_GUIDE.md)
- [API 文档](./API.md)
- [部署指南](./DEPLOYMENT.md)

---

最后更新：2026-05-08
