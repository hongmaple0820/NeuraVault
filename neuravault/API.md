# NeuraVault API 文档

## 概述

本文档描述了 NeuraVault 平台的 RESTful API 接口。

**Base URL**: `/api/v1`

**认证方式**: JWT Bearer Token

## 认证

### 注册
```http
POST /auth/register
Content-Type: application/json

{
  "username": "string (3-50 字符)",
  "email": "string",
  "password": "string (最小 6 位)"
}
```

**响应**:
```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "token": "JWT Token",
    "user": {
      "id": 1,
      "username": "testuser",
      "email": "test@example.com",
      "user_type": "user",
      "creator_level": 1,
      "credit_balance": 100,
      "verification_status": "unverified"
    }
  }
}
```

### 登录
```http
POST /auth/login
Content-Type: application/json

{
  "email": "string",
  "password": "string"
}
```

### 登出
```http
POST /auth/logout
Authorization: Bearer {token}
```

## 资源管理

### 获取资源列表
```http
GET /assets?asset_type=image&page=1&page_size=20&sort_by=created_at&sort_order=desc
```

**查询参数**:
- `asset_type`: 资源类型 (image/video/audio/3d/prompt)
- `category_id`: 分类 ID
- `search`: 搜索关键词
- `min_price`: 最低价格
- `max_price`: 最高价格
- `sort_by`: 排序字段 (created_at/download_count/price_credits)
- `sort_order`: 排序方向 (asc/desc)
- `page`: 页码 (默认 1)
- `page_size`: 每页数量 (默认 20, 最大 100)

### 获取资源详情
```http
GET /assets/{id}
```

### 上传资源
```http
POST /assets
Authorization: Bearer {token}
Content-Type: multipart/form-data

file: File
asset_type: string (必填)
title: string (5-100 字符，必填)
description: string (10-1000 字符，必填)
tags: string[] (至少 3 个，必填)
price_credits: number (必填)
license_type: string (personal/commercial/exclusive/free)
ai_model_used: string (可选)
prompt_used: string (可选)
```

### 更新资源
```http
PUT /assets/{id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "title": "string",
  "description": "string",
  "price_credits": number
}
```

### 删除资源
```http
DELETE /assets/{id}
Authorization: Bearer {token}
```

### 下载资源
```http
POST /assets/{id}/download
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "download_url": "https://...",
    "expires_at": "2024-01-01T12:00:00Z"
  }
}
```

## 搜索

### 搜索资源
```http
GET /assets/search?q=keyword&asset_type=image
```

### 获取搜索建议
```http
GET /assets/suggestions?q=key&limit=10
```

### 获取热门搜索
```http
GET /assets/hot-searches?limit=10
```

## 通知

### 获取通知列表
```http
GET /notifications?page=1&page_size=20
Authorization: Bearer {token}
```

### 标记为已读
```http
POST /notifications/{id}/read
Authorization: Bearer {token}
```

### 全部已读
```http
POST /notifications/read-all
Authorization: Bearer {token}
```

### 获取未读数量
```http
GET /notifications/unread-count
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "unread_count": 5
  }
}
```

## 评论和评分

### 创建评论
```http
POST /api/v1/reviews/assets/{asset_id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "rating": 5,
  "title": "很棒的资源",
  "content": "这个 AI 模型质量很高，细节处理得很好",
  "parent_id": null
}
```

### 获取评论列表
```http
GET /api/v1/reviews/assets/{asset_id}?page=1&page_size=20&sort_by=created_at&sort_order=desc
```

### 获取评论统计
```http
GET /api/v1/reviews/assets/{asset_id}/stats
```

**响应**:
```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "total_reviews": 15,
    "average_rating": 4.5,
    "rating_distribution": [
      {"rating": 5, "count": 10},
      {"rating": 4, "count": 3},
      {"rating": 3, "count": 2}
    ]
  }
}
```

### 删除评论
```http
DELETE /api/v1/reviews/{review_id}
Authorization: Bearer {token}
```

### 投票评论
```http
POST /api/v1/reviews/{review_id}/vote
Authorization: Bearer {token}
Content-Type: application/json

{
  "value": 1
}
```

### 举报评论
```http
POST /api/v1/reviews/{review_id}/report
Authorization: Bearer {token}
Content-Type: application/json

{
  "reason": "包含不当内容"
}
```

## 支付系统

### 获取积分套餐
```http
GET /api/v1/payments/packages
```

**响应**:
```json
{
  "code": "OK",
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": "新手套餐",
      "description": "适合初次体验的用户",
      "credits": 100,
      "price": 9.99,
      "currency": "USD",
      "discount": 0,
      "is_active": true
    }
  ]
}
```

### 创建支付订单
```http
POST /api/v1/payments/order
Authorization: Bearer {token}
Content-Type: application/json

{
  "package_id": 1,
  "provider": "stripe",
  "success_url": "https://yourapp.com/payment/success",
  "cancel_url": "https://yourapp.com/payment/cancel"
}
```

**响应**:
```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "order_id": "ORD_123_1234567890",
    "payment_url": "https://checkout.stripe.com/...",
    "client_secret": "pi_xxx_secret_xxx"
  }
}
```

### 验证支付结果
```http
GET /api/v1/payments/verify?session_id={CHECKOUT_SESSION_ID}
Authorization: Bearer {token}
```

### 获取支付历史
```http
GET /api/v1/payments/history?page=1&page_size=20
Authorization: Bearer {token}
```

### Stripe Webhook
```http
POST /api/v1/payments/stripe/webhook
Content-Type: application/json
Stripe-Signature: {signature}
```

### 支付宝回调
```http
POST /api/v1/payments/alipay/callback
Content-Type: application/x-www-form-urlencoded
```

## 审核管理（管理员）

### 获取待审核列表
```http
GET /review/pending?page=1&page_size=20
Authorization: Bearer {token}
```

### 通过审核
```http
POST /review/{id}/approve
Authorization: Bearer {token}
```

### 拒绝审核
```http
POST /review/{id}/reject
Authorization: Bearer {token}
Content-Type: application/json

{
  "reason": "拒绝原因"
}
```

## 管理后台（管理员）

### 获取仪表盘数据
```http
GET /admin/dashboard
Authorization: Bearer {token}
```

### 获取用户列表
```http
GET /admin/users?page=1&page_size=20
Authorization: Bearer {token}
```

### 管理用户
```http
PUT /admin/users/{id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "status": "active/disabled/banned",
  "user_type": "user/creator/vip",
  "creator_level": 1
}
```

### 调整用户积分
```http
POST /admin/users/{id}/credits
Authorization: Bearer {token}
Content-Type: application/json

{
  "amount": 100,  // 正数增加，负数扣除
  "reason": "奖励/惩罚原因"
}
```

## 用户中心

### 获取个人信息
```http
GET /users/profile
Authorization: Bearer {token}
```

### 更新个人信息
```http
PUT /users/profile
Authorization: Bearer {token}
Content-Type: application/json

{
  "username": "string",
  "avatar_url": "string",
  "bio": "string"
}
```

### 获取我的资源
```http
GET /users/assets?page=1&page_size=20
Authorization: Bearer {token}
```

## 错误响应

### 通用错误格式
```json
{
  "code": "ERROR_CODE",
  "message": "错误描述",
  "details": {},
  "request_id": "请求 ID",
  "timestamp": 1234567890
}
```

### 常见错误码

| 错误码 | 说明 | HTTP 状态码 |
|--------|------|-----------|
| BAD_REQUEST | 请求参数错误 | 400 |
| UNAUTHORIZED | 未认证/Token 无效 | 401 |
| FORBIDDEN | 权限不足 | 403 |
| NOT_FOUND | 资源不存在 | 404 |
| INSUFFICIENT_BALANCE | 积分余额不足 | 402 |
| INTERNAL_ERROR | 服务器内部错误 | 500 |

## 限流策略

- 未认证用户：100 请求/分钟
- 认证用户：1000 请求/分钟
- 管理员：不限

## 版本控制

API 版本通过 URL 路径控制：
- `/api/v1/...` - 当前版本
- `/api/v2/...` - 未来版本

## 健康检查

```http
GET /health
```

**响应**:
```json
{
  "status": "ok",
  "message": "NeuraVault API is running"
}
```
