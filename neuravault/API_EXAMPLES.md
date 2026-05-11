# NeuraVault API 使用示例

本文档提供 NeuraVault API 的完整使用示例，包括 cURL、JavaScript 和 Go 三种语言的调用方式。

## 基础配置

### Base URL

```
开发环境: http://localhost:8080/api/v1
生产环境: https://your-domain.com/api/v1
```

### 认证方式

所有需要认证的接口使用 JWT Bearer Token：

```
Authorization: Bearer <your-jwt-token>
```

---

## 1. 用户认证

### 1.1 注册

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "email": "john@example.com",
    "password": "secure123"
  }'
```

**响应**：
```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": 1,
      "username": "johndoe",
      "email": "john@example.com",
      "credit_balance": 100,
      "user_type": "user"
    }
  }
}
```

**JavaScript**：
```typescript
const response = await fetch('/api/v1/auth/register', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    username: 'johndoe',
    email: 'john@example.com',
    password: 'secure123',
  }),
});

const { data } = await response.json();
localStorage.setItem('token', data.token);
```

### 1.2 登录

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "secure123"
  }'
```

### 1.3 刷新 Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "<your-refresh-token>"
  }'
```

---

## 2. 资源管理

### 2.1 获取资源列表

```bash
curl "http://localhost:8080/api/v1/assets?page=1&page_size=10&asset_type=image"
```

**带筛选参数**：
```bash
curl "http://localhost:8080/api/v1/assets?page=1&page_size=10&asset_type=image&min_price=10&max_price=100"
```

**JavaScript**：
```typescript
const params = new URLSearchParams({
  page: '1',
  page_size: '10',
  asset_type: 'image',
});

const response = await fetch(`/api/v1/assets?${params}`);
const { data } = await response.json();
```

### 2.2 获取资源详情

```bash
curl http://localhost:8080/api/v1/assets/1
```

### 2.3 搜索资源

```bash
curl "http://localhost:8080/api/v1/assets/search?q=AI+landscape"
```

### 2.4 上传资源

```bash
curl -X POST http://localhost:8080/api/v1/assets/upload \
  -H "Authorization: Bearer <token>" \
  -F "file=@/path/to/your/image.png" \
  -F "title=AI Landscape" \
  -F "description=A beautiful AI-generated landscape" \
  -F "asset_type=image" \
  -F "price_credits=50" \
  -F "license_type=standard" \
  -F 'tags=["AI","landscape","nature"]'
```

**JavaScript**：
```typescript
const formData = new FormData();
formData.append('file', fileInput.files[0]);
formData.append('title', 'AI Landscape');
formData.append('description', 'A beautiful AI-generated landscape');
formData.append('asset_type', 'image');
formData.append('price_credits', '50');
formData.append('license_type', 'standard');
formData.append('tags', JSON.stringify(['AI', 'landscape']));

const response = await fetch('/api/v1/assets/upload', {
  method: 'POST',
  headers: { Authorization: `Bearer ${token}` },
  body: formData,
});
```

### 2.5 下载资源

```bash
curl -X POST http://localhost:8080/api/v1/assets/1/download \
  -H "Authorization: Bearer <token>"
```

---

## 3. 支付与充值

### 3.1 获取积分套餐

```bash
curl http://localhost:8080/api/v1/payments/packages
```

**响应**：
```json
{
  "code": "OK",
  "data": [
    {
      "id": 1,
      "name": "基础套餐",
      "credits": 500,
      "price": 4.99,
      "currency": "USD",
      "discount": 0
    },
    {
      "id": 2,
      "name": "专业套餐",
      "credits": 2000,
      "price": 14.99,
      "currency": "USD",
      "discount": 0.1
    }
  ]
}
```

### 3.2 创建支付订单

```bash
curl -X POST http://localhost:8080/api/v1/payments/order \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "package_id": 1,
    "success_url": "http://localhost:3000/payment/success",
    "cancel_url": "http://localhost:3000/payment/cancel"
  }'
```

### 3.3 验证支付状态

```bash
curl "http://localhost:8080/api/v1/payments/verify?order_id=order_abc123" \
  -H "Authorization: Bearer <token>"
```

---

## 4. 评论系统

### 4.1 获取资源评论

```bash
curl "http://localhost:8080/api/v1/reviews/assets/1?page=1&page_size=10" \
  -H "Authorization: Bearer <token>"
```

### 4.2 创建评论

```bash
curl -X POST http://localhost:8080/api/v1/reviews/assets/1 \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "rating": 5,
    "title": "Very satisfied",
    "content": "Great quality AI asset!"
  }'
```

### 4.3 评论投票（有用/无用）

```bash
curl -X POST http://localhost:8080/api/v1/reviews/1/vote \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "value": 1
  }'
```

### 4.4 举报评论

```bash
curl -X POST http://localhost:8080/api/v1/reviews/1/report \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "This review contains inappropriate content"
  }'
```

---

## 5. 通知系统

### 5.1 获取通知列表

```bash
curl http://localhost:8080/api/v1/notifications \
  -H "Authorization: Bearer <token>"
```

### 5.2 标记已读

```bash
curl -X POST http://localhost:8080/api/v1/notifications/1/read \
  -H "Authorization: Bearer <token>"
```

### 5.3 全部标记已读

```bash
curl -X POST http://localhost:8080/api/v1/notifications/read-all \
  -H "Authorization: Bearer <token>"
```

### 5.4 获取未读数量

```bash
curl http://localhost:8080/api/v1/notifications/unread-count \
  -H "Authorization: Bearer <token>"
```

---

## 6. 管理后台（需要管理员权限）

### 6.1 获取仪表盘数据

```bash
curl http://localhost:8080/api/v1/admin/dashboard \
  -H "Authorization: Bearer <admin-token>"
```

### 6.2 获取用户列表

```bash
curl "http://localhost:8080/api/v1/admin/users?page=1&page_size=20" \
  -H "Authorization: Bearer <admin-token>"
```

### 6.3 调整用户积分

```bash
curl -X POST http://localhost:8080/api/v1/admin/users/1/credits \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 100,
    "action": "add",
    "reason": "Promotion bonus"
  }'
```

---

## 7. Go SDK 示例

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

type Client struct {
    BaseURL    string
    Token      string
    HTTPClient *http.Client
}

func NewClient(baseURL, token string) *Client {
    return &Client{
        BaseURL:    baseURL,
        Token:      token,
        HTTPClient: &http.Client{},
    }
}

func (c *Client) Register(username, email, password string) (map[string]interface{}, error) {
    body, _ := json.Marshal(map[string]string{
        "username": username,
        "email":    email,
        "password": password,
    })
    
    req, _ := http.NewRequest("POST", c.BaseURL+"/auth/register", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := c.HTTPClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    
    return result, nil
}

func (c *Client) GetAssets(page, pageSize int) (map[string]interface{}, error) {
    url := fmt.Sprintf("%s/assets?page=%d&page_size=%d", c.BaseURL, page, pageSize)
    
    req, _ := http.NewRequest("GET", url, nil)
    if c.Token != "" {
        req.Header.Set("Authorization", "Bearer "+c.Token)
    }
    
    resp, err := c.HTTPClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    
    return result, nil
}

func main() {
    client := NewClient("http://localhost:8080/api/v1", "")
    
    result, err := client.Register("testuser", "test@example.com", "password123")
    if err != nil {
        panic(err)
    }
    fmt.Printf("Register result: %v\n", result)
}
```

---

## 8. 错误处理

### 常见错误码

| HTTP 状态码 | code | 说明 |
|------------|------|------|
| 400 | BAD_REQUEST | 请求参数错误 |
| 401 | UNAUTHORIZED | 未认证或 Token 无效 |
| 403 | FORBIDDEN | 权限不足 |
| 404 | NOT_FOUND | 资源不存在 |
| 500 | INTERNAL_ERROR | 服务器内部错误 |

### 错误响应格式

```json
{
  "code": "BAD_REQUEST",
  "message": "Key: 'RegisterRequest.Password' Error:Field validation for 'Password' failed on the 'min' tag"
}
```

### JavaScript 错误处理

```typescript
async function apiCall(url: string, options?: RequestInit) {
  const response = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${getToken()}`,
      ...options?.headers,
    },
  });

  const data = await response.json();

  if (data.code !== 'OK') {
    throw new Error(`API Error: ${data.code} - ${data.message}`);
  }

  return data.data;
}

// 使用示例
try {
  const assets = await apiCall('/api/v1/assets?page=1&page_size=10');
  console.log(assets);
} catch (error) {
  console.error('Failed to fetch assets:', error.message);
}
```

---

## 9. 完整工作流示例

### 用户注册 -> 浏览 -> 购买 -> 评论

```bash
# 1. 注册
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"buyer","email":"buyer@test.com","password":"password123"}' \
  | jq -r '.data.token')

# 2. 浏览资源
curl -s http://localhost:8080/api/v1/assets | jq '.data.list[0]'

# 3. 购买资源
curl -s -X POST http://localhost:8080/api/v1/assets/1/download \
  -H "Authorization: Bearer $TOKEN" | jq '.'

# 4. 发表评论
curl -s -X POST http://localhost:8080/api/v1/reviews/assets/1 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"rating":5,"title":"Great!","content":"Amazing quality"}' | jq '.'

# 5. 查看通知
curl -s http://localhost:8080/api/v1/notifications \
  -H "Authorization: Bearer $TOKEN" | jq '.'
```

---

最后更新：2026-05-10
