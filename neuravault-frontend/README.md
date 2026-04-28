# NeuraVault Frontend

NeuraVault 前端 - AI 数字资产交易与共享平台

## 技术栈

- **框架**: Next.js 14 (App Router)
- **语言**: TypeScript 5
- **UI 库**: Ant Design 5
- **样式**: TailwindCSS 3
- **状态管理**: Zustand
- **数据请求**: TanStack Query
- **表单**: React Hook Form + Zod
- **媒体播放**: Video.js / Three.js / Wavesurfer.js

## 快速开始

### 环境要求

- Node.js 18+
- npm 或 yarn

### 安装依赖

```bash
npm install
```

### 运行开发服务器

```bash
npm run dev
```

访问 http://localhost:3000

### 构建

```bash
npm run build
npm start
```

### 测试

单元测试：

```bash
npm test
```

E2E 测试：

```bash
npm run test:e2e
```

## 项目结构

```
neuravault-frontend/
├── public/              # 静态资源
├── src/
│   ├── app/            # Next.js App Router
│   │   ├── (auth)/     # 认证页面组
│   │   ├── (main)/     # 主站页面组
│   │   ├── (dashboard)/# 用户中心页面组
│   │   └── admin/      # 管理后台
│   ├── components/      # 组件
│   │   ├── ui/         # 基础 UI 组件
│   │   ├── business/   # 业务组件
│   │   ├── media/      # 媒体组件
│   │   └── layout/     # 布局组件
│   ├── stores/         # Zustand 状态管理
│   ├── hooks/          # 自定义 Hooks
│   ├── services/       # API 服务
│   ├── types/          # TypeScript 类型
│   ├── utils/          # 工具函数
│   └── styles/         # 样式
└── configs/            # 配置文件
```

## 开发规范

### 代码风格

```bash
npm run lint
```

### 格式化

```bash
npx prettier --write .
```

## 反向代理配置

开发环境下，API 请求会自动代理到后端服务 (http://localhost:8080)

在 `next.config.js` 中配置：

```javascript
async rewrites() {
  return [
    {
      source: '/api/:path*',
      destination: 'http://localhost:8080/api/:path*',
    },
  ]
}
```

## License

MIT
