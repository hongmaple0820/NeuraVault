# NeuraVault Phase 10 增强功能文档

## 概览

Phase 10 实现了三个核心增强功能：
1. ✅ 邮件通知系统
2. ✅ 评论和评分系统
3. ✅ 支付网关集成（Stripe/支付宝）

---

## 1. 邮件通知系统

### 功能特性

- **SMTP 集成**: 支持标准 SMTP 协议
- **HTML 模板**: 精美的邮件模板
- **多种通知类型**:
  - 欢迎邮件
  - 购买通知
  - 审核结果通知
  - 密码重置

### 配置方式

在 `.env` 文件中配置：

```bash
# 邮件配置
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=NeuraVault <noreply@neuravault.com>
```

### 使用示例

```go
// 初始化邮件服务
emailService := mail.NewEmailService()

// 发送欢迎邮件
err := emailService.SendWelcomeEmail(
    "user@example.com",
    "username",
)

// 发送购买通知
err = emailService.SendPurchaseNotification(
    "creator@example.com",
    "AI Generated Art #123",
    "John Doe",
    50, // 获得的积分
)

// 发送审核结果通知
err = emailService.SendReviewNotification(
    "creator@example.com",
    "AI Generated Art #123",
    "approved", // 或 "rejected"
    "", // 拒绝原因（如果拒绝）
)
```

### 注意事项

- Gmail 需要使用"应用专用密码"
- SMTP 未配置时，邮件发送会静默跳过（不影响业务流程）
- 生产环境建议使用专业的邮件服务提供商（SendGrid, Mailgun 等）

---

## 2. 评论和评分系统

### 功能特性

- **5 星评分**: 标准的 5 星评级系统
- **评论回复**: 支持嵌套回复（一级）
- **购买验证**: 只有购买过资源的用户才能评论
- **防刷机制**: 
  - 每个用户每个资源只能评论一次
  - IP 地址记录
  - 评论举报功能
- **有用投票**: 用户可以对评论投"有用"或"无用"票
- **自动统计**: 自动计算平均评分和评分分布
- **评论管理**: 支持软删除和举报处理

### API 接口

#### 创建评论
```bash
POST /api/v1/reviews/assets/{asset_id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "rating": 5,
  "title": "很棒的资源",
  "content": "这个 AI 模型质量很高",
  "parent_id": null
}
```

#### 获取评论列表
```bash
GET /api/v1/reviews/assets/{asset_id}?page=1&page_size=20&sort_by=created_at&sort_order=desc
```

#### 获取评论统计
```bash
GET /api/v1/reviews/assets/{asset_id}/stats
```

#### 投票评论
```bash
POST /api/v1/reviews/{review_id}/vote
Authorization: Bearer {token}
Content-Type: application/json

{
  "value": 1  // 1: 有用，-1: 无用
}
```

#### 举报评论
```bash
POST /api/v1/reviews/{review_id}/report
Authorization: Bearer {token}
Content-Type: application/json

{
  "reason": "包含不当内容"
}
```

### 数据库表

- `reviews`: 评论主表
- `review_votes`: 评论投票
- `review_reports`: 评论举报

### 业务规则

1. **评论资格**: 只有下载/购买过资源的用户才能评论
2. **唯一性**: 每个用户每个资源只能发表一条主评论（可以回复多条评论）
3. **评分更新**: 新评论自动更新资源的平均评分
4. **审核机制**: 支持举报，管理员可删除不当评论

---

## 3. 支付网关集成

### 支持渠道

- **Stripe**: 完整的信用卡和支付宝国际版支持
- **支付宝**: 预留接口（需要企业资质）

### 功能特性

- **积分套餐**: 多种预设套餐，支持折扣
- **自动发货**: 支付成功后自动添加积分
- **订单管理**: 完整的订单状态追踪
- **Webhook 支持**: 异步处理支付结果
- **防重复**: 防止重复支付和订单篡改

### 配置方式

```bash
# Stripe 配置
STRIPE_SECRET_KEY=sk_test_...
STRIPE_PUBLISHABLE_KEY=pk_test_...

# 支付回调 URL
PAYMENT_SUCCESS_URL=https://yourapp.com/payment/success
PAYMENT_CANCEL_URL=https://yourapp.com/payment/cancel
```

### 初始化套餐

运行种子脚本创建默认积分套餐：

```bash
cd backend
go run cmd/seed/payment_packages.go
```

默认套餐：
- **新手套餐**: 100 积分 - $9.99
- **进阶套餐**: 500 积分 - $39.99 (9 折)
- **专业套餐**: 1200 积分 - $79.99 (85 折)
- **企业套餐**: 5000 积分 - $299.99 (8 折)

### API 接口

#### 获取积分套餐列表
```bash
GET /api/v1/payments/packages
```

#### 创建支付订单
```bash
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
    "payment_url": "https://checkout.stripe.com/c/pay/...",
    "client_secret": "pi_xxx_secret_xxx"
  }
}
```

#### 验证支付结果
```bash
GET /api/v1/payments/verify?session_id={CHECKOUT_SESSION_ID}
Authorization: Bearer {token}
```

#### 获取支付历史
```bash
GET /api/v1/payments/history?page=1&page_size=20
Authorization: Bearer {token}
```

### Stripe Webhook

配置 Webhook 端点处理异步通知：

1. 在 Stripe Dashboard 添加 Webhook:
   - Endpoint: `https://yourapp.com/api/v1/payments/stripe/webhook`
   - Events: `checkout.session.completed`, `payment_intent.succeeded`

2. Webhook 处理流程:
   - 验证签名
   - 解析事件
   - 更新订单状态
   - 添加积分
   - 发送通知邮件

### 提现系统（预留）

为创作者提供积分提现功能：

```bash
POST /api/v1/payments/withdraw
Authorization: Bearer {token}
Content-Type: application/json

{
  "amount": 1000,
  "method": "alipay",
  "alipay_account": "user@example.com"
}
```

**业务规则**:
- 最低提现：1000 积分
- 汇率：100 积分 = 1 USD
- 审核时间：1-3 个工作日

---

## 集成测试

### 测试邮件通知

```bash
# 配置测试邮箱后，注册新用户
# 检查是否收到欢迎邮件
```

### 测试评论系统

```bash
# 1. 购买资源
# 2. 创建评论
# 3. 验证评论统计
# 4. 投票评论
```

### 测试支付（使用 Stripe 测试卡）

```bash
# 1. 获取套餐列表
# 2. 创建订单
# 3. 使用测试卡支付：4242 4242 4242 4242
# 4. 验证积分到账
```

---

## 数据库迁移

运行以下命令创建新表：

```bash
cd backend
go run cmd/main.go  # 会自动迁移数据库
```

或手动迁移：

```bash
go run -tags migrate cmd/migrate.go
```

新创建的表：
- `payment_transactions` - 支付交易
- `payment_packages` - 积分套餐
- `reviews` - 评论
- `review_votes` - 评论投票
- `review_reports` - 评论举报
- `withdrawal_requests` - 提现申请

---

## 前端集成指南

### 评论组件

```tsx
// 在资源详情页添加
import ReviewSection from '@/components/reviews/ReviewSection';

<ReviewSection assetId={asset.id} />
```

### 支付套餐选择

```tsx
// 积分充值页面
import PaymentPackages from '@/components/payment/PaymentPackages';

<PaymentPackages onSuccess={(credits) => {
  // 更新用户积分
}} />
```

---

## 安全建议

1. **Stripe Webhook 验证**: 必须验证签名，防止伪造请求
2. **评论审核**: 建议接入内容审核 API
3. **防刷限制**: 
   - 限制评论频率
   - 限制投票频率
   - 检测异常支付行为
4. **数据备份**: 定期备份支付相关数据

---

## 下一步优化

- [ ] 接入第三方内容审核（评论）
- [ ] 完善支付宝集成
- [ ] 实现订阅制付费（月费/年费）
- [ ] 添加优惠券系统
- [ ] 实现退款流程
- [ ] 评论图片上传
- [ ] 创作者数据中心（收入统计）

---

## 相关文档

- [API 文档](./API.md) - 完整 API 接口说明
- [部署指南](./DEPLOYMENT.md) - 生产环境部署
- [README](./README.md) - 项目概览
