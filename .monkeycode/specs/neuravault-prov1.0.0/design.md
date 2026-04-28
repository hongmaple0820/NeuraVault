# NeuraVault PROV1.0.0 - 技术设计方案

**文档版本**：V1.0  
**创建日期**：2026-04-28  
**更新日期**：2026-04-28  

---

## 一、概述

### 1.1 项目名称
**NeuraVault（智创金库）**

### 1.2 项目定位
全球领先的 AI 生成数字资产交易与共享平台，连接 AI 创作者与使用者，构建可持续发展的数字资产生态。

### 1.3 核心功能
- **资源类型**：AI 生成的图片、视频、音乐、3D 模型、提示词（Prompts）
- **交易模式**：积分制交易 + 创作者分成 + 增值服务
- **用户角色**：访客、注册用户、认证创作者、VIP 会员、管理员、审核员

### 1.4 技术选型决策

| 技术方向 | 选择 | 理由 |
|---------|------|------|
| **后端框架** | Go (Gin) | 高性能，适合高并发场景 |
| **数据库（初期）** | SQLite | 快速开发，降低初期运维成本 |
| **数据库（生产）** | PostgreSQL 14 | 支持平滑迁移，功能强大 |
| **前端框架** | Next.js 14 + React 18 + TypeScript | SSR/SSG 支持，SEO 友好，类型安全 |
| **UI 组件库** | Ant Design 5 + TailwindCSS | 丰富的组件库 + 灵活的样式系统 |
| **状态管理** | Zustand | 轻量级，易用，性能优秀 |
| **部署环境** | AWS | 全球化部署，服务丰富 |
| **对象存储** | MinIO (S3 协议) + 本地存储 | 支持策略模式，灵活扩展 |
| **支付渠道** | 支付宝 / 微信支付 / Stripe | 覆盖全球用户 |
| **内容审核** | 自建 | 自主可控，降低成本 |

---

## 二、系统架构

### 2.1 整体架构图

```mermaid
graph TB
    subgraph 用户层
        Web[Web 端 (Next.js)]
        Mobile[移动端 (H5)]
    end
    
    subgraph 接入层
        CDN[AWS CloudFront CDN]
        ALB[AWS Application Load Balancer]
        WAF[AWS WAF]
    end
    
    subgraph 应用层
        API[API Gateway (Gin)]
        Auth[认证服务]
        User[用户服务]
        Asset[资源服务]
        Trade[交易服务]
        Review[审核服务]
        Notify[通知服务]
        Search[搜索服务]
        Admin[后台管理服务]
    end
    
    subgraph 数据层
        SQLite[(SQLite → PostgreSQL)]
        Redis[(Redis 缓存)]
        MinIO[(MinIO 对象存储)]
        LocalFS[(本地文件存储)]
    end
    
    subgraph 消息队列
        Kafka[Kafka 消息队列]
    end
    
    Web --> CDN
    Mobile --> CDN
    CDN --> ALB
    ALB --> WAF
    WAF --> API
    
    API --> Auth
    API --> User
    API --> Asset
    API --> Trade
    API --> Review
    API --> Notify
    API --> Search
    API --> Admin
    
    Auth --> SQLite
    User --> SQLite
    Asset --> SQLite
    Trade --> SQLite
    Review --> SQLite
    
    Asset --> Redis
    Search --> Redis
    
    Asset --> StorageStrategy[存储策略]
    StorageStrategy --> MinIO
    StorageStrategy --> LocalFS
    
    Trade --> Kafka
    Notify --> Kafka
    Review --> Kafka
```

### 2.2 服务分层架构

```mermaid
graph LR
    subgraph 表现层
        Controller[Controller 层]
        Middleware[中间件]
    end
    
    subgraph 业务层
        Service[Service 层]
        Manager[Manager 层]
    end
    
    subgraph 数据层
        Repository[Repository 层]
        Model[Model 层]
    end
    
    Controller --> Middleware
    Middleware --> Service
    Service --> Manager
    Manager --> Repository
    Repository --> Model
```

### 2.3 部署架构

```mermaid
graph TB
    subgraph AWS 全球部署
        subgraph 可用区 A
            EC2_1[EC2 实例 1]
            EC2_2[EC2 实例 2]
        end
        
        subgraph 可用区 B
            EC2_3[EC2 实例 3]
            EC2_4[EC2 实例 4]
        end
        
        RDS[(RDS PostgreSQL)]
        Elasticache[(ElastiCache Redis)]
        S3[S3 兼容存储 (MinIO)]
    end
    
    ALB --> EC2_1
    ALB --> EC2_2
    ALB --> EC2_3
    ALB --> EC2_4
    
    EC2_1 --> RDS
    EC2_2 --> RDS
    EC2_3 --> RDS
    EC2_4 --> RDS
    
    EC2_1 --> Elasticache
    EC2_2 --> Elasticache
    EC2_3 --> Elasticache
    EC2_4 --> Elasticache
    
    EC2_1 --> S3
    EC2_2 --> S3
    EC2_3 --> S3
    EC2_4 --> S3
```

---

## 三、前端技术方案

### 3.1 前端架构

```mermaid
graph TB
    subgraph 用户层
        Web[Web 浏览器]
        Mobile[移动浏览器]
    end
    
    subgraph CDN 层
        CloudFront[AWS CloudFront]
        S3[S3 静态资源]
    end
    
    subgraph 应用层
        NextJS[Next.js 14 应用]
        SSR[SSR 渲染]
        SSG[SSG 静态生成]
        ISR[ISR 增量更新]
    end
    
    subgraph 组件层
        Pages[页面组件]
        Components[通用组件]
        Business[业务组件]
        Layouts[布局组件]
    end
    
    subgraph 状态管理
        Zustand[Zustand Store]
        Query[TanStack Query]
        Form[React Hook Form]
    end
    
    subgraph 服务层
        API[API 客户端]
        Auth[认证服务]
        Storage[上传服务]
        Utils[工具函数]
    end
    
    Web --> CloudFront
    Mobile --> CloudFront
    CloudFront --> NextJS
    
    NextJS --> SSR
    NextJS --> SSG
    NextJS --> ISR
    
    NextJS --> Pages
    Pages --> Components
    Pages --> Business
    Pages --> Layouts
    
    Pages --> Zustand
    Pages --> Query
    Pages --> Form
    
    Pages --> API
    API --> Auth
    API --> Storage
```

### 3.2 技术栈明细

| 类别 | 技术 | 版本 | 用途 |
|------|------|------|------|
| **框架** | Next.js | 14.x | React 全栈框架 |
| **语言** | TypeScript | 5.x | 类型安全 |
| **UI 库** | Ant Design | 5.x | 组件库 |
| **样式** | TailwindCSS | 3.x | 原子化 CSS |
| **状态管理** | Zustand | 4.x | 全局状态 |
| **数据请求** | TanStack Query | 5.x | 服务端状态管理 |
| **表单处理** | React Hook Form | 7.x | 表单验证 |
| **图表** | ECharts | 5.x | 数据可视化 |
| **播放器** | Video.js | 8.x | 视频播放 |
| **3D 渲染** | Three.js | r150+ | 3D 模型查看 |
| **音频** | Wavesurfer.js | 7.x | 音频波形展示 |
| **图标** | @ant-design/icons | 5.x | 图标库 |
| **日期处理** | Day.js | 1.x | 日期格式化 |
| **国际化** | next-intl | 3.x | 多语言支持 |

### 3.3 项目结构

```
neuravault-frontend/
├── public/                      # 静态资源
│   ├── images/
│   ├── fonts/
│   └── locales/                 # 国际化文件
│       ├── zh-CN.json
│       └── en-US.json
├── src/
│   ├── app/                     # Next.js 14 App Router
│   │   ├── (auth)/              # 认证相关页面组
│   │   │   ├── login/
│   │   │   ├── register/
│   │   │   └── forgot-password/
│   │   ├── (main)/              # 主站页面组
│   │   │   ├── page.tsx         # 首页
│   │   │   ├── assets/          # 资源列表
│   │   │   ├── assets/[id]/     # 资源详情
│   │   │   ├── categories/      # 分类页面
│   │   │   └── creators/        # 创作者页面
│   │   ├── (dashboard)/         # 用户中心页面组
│   │   │   ├── dashboard/
│   │   │   │   ├── page.tsx     # 概览
│   │   │   │   ├── assets/      # 我的资源
│   │   │   │   ├── downloads/   # 下载记录
│   │   │   │   ├── favorites/   # 收藏
│   │   │   │   ├── earnings/    # 收益管理
│   │   │   │   └── settings/    # 账户设置
│   │   │   └── layout.tsx       # 后台布局
│   │   ├── admin/               # 管理后台
│   │   │   ├── dashboard/
│   │   │   ├── users/
│   │   │   ├── assets/
│   │   │   ├── reviews/
│   │   │   ├── withdrawals/
│   │   │   └── analytics/
│   │   ├── layout.tsx           # 根布局
│   │   └── not-found.tsx        # 404 页面
│   │
│   ├── components/              # 组件
│   │   ├── ui/                  # 基础 UI 组件
│   │   │   ├── Button/
│   │   │   ├── Input/
│   │   │   ├── Modal/
│   │   │   ├── Table/
│   │   │   └── ...
│   │   ├── business/            # 业务组件
│   │   │   ├── AssetCard/       # 资源卡片
│   │   │   ├── AssetGrid/       # 资源网格
│   │   │   ├── AssetUploader/   # 资源上传器
│   │   │   ├── CreditDisplay/   # 积分展示
│   │   │   ├── CreatorCard/     # 创作者卡片
│   │   │   └── ...
│   │   ├── media/               # 媒体组件
│   │   │   ├── ImageViewer/     # 图片查看器
│   │   │   ├── VideoPlayer/     # 视频播放器
│   │   │   ├── AudioPlayer/     # 音频播放器
│   │   │   ├── Model3DViewer/   # 3D 模型查看器
│   │   │   └── ...
│   │   └── layout/              # 布局组件
│   │       ├── Header/
│   │       ├── Footer/
│   │       ├── Sidebar/
│   │       └── ...
│   │
│   ├── stores/                  # Zustand 状态管理
│   │   ├── user.ts              # 用户状态
│   │   ├── credit.ts            # 积分状态
│   │   ├── upload.ts            # 上传状态
│   │   └── index.ts
│   │
│   ├── hooks/                   # 自定义 Hooks
│   │   ├── useAuth.ts           # 认证 Hook
│   │   ├── useAssets.ts         # 资源相关 Hooks
│   │   ├── useUpload.ts         # 上传 Hook
│   │   ├── useCredit.ts         # 积分 Hook
│   │   └── ...
│   │
│   ├── services/                # API 服务
│   │   ├── api.ts               # API 客户端配置
│   │   ├── auth.ts              # 认证服务
│   │   ├── assets.ts            # 资源服务
│   │   ├── user.ts              # 用户服务
│   │   ├── trade.ts             # 交易服务
│   │   └── ...
│   │
│   ├── types/                   # TypeScript 类型定义
│   │   ├── user.ts
│   │   ├── asset.ts
│   │   ├── transaction.ts
│   │   └── index.ts
│   │
│   ├── utils/                   # 工具函数
│   │   ├── format.ts            # 格式化函数
│   │   ├── validator.ts         # 验证函数
│   │   ├── storage.ts           # 本地存储
│   │   └── ...
│   │
│   ├── constants/               # 常量定义
│   │   ├── routes.ts            # 路由常量
│   │   ├── assets.ts            # 资源常量
│   │   └── ...
│   │
│   └── styles/                  # 全局样式
│       ├── globals.css
│       ├── variables.css
│       └── ...
│
├── .env.local                   # 环境变量
├── next.config.js               # Next.js 配置
├── tailwind.config.js           # Tailwind 配置
├── tsconfig.json                # TypeScript 配置
├── package.json
└── README.md
```

### 3.4 核心页面设计

#### 3.4.1 首页布局

```mermaid
graph TB
    subgraph 首页
        Header[导航栏<br/>Logo/搜索/用户菜单]
        Banner[轮播 Banner<br/>推荐活动/精选资源]
        Categories[分类导航<br/>图片/视频/音乐/3D/提示词]
        Featured[精选推荐<br/>编辑精选/本周热门]
        NewAssets[最新上架]
        TopCreators[热门创作者]
        Footer[页脚<br/>链接/版权信息]
    end
    
    Header --> Banner
    Banner --> Categories
    Categories --> Featured
    Featured --> NewAssets
    NewAssets --> TopCreators
    TopCreators --> Footer
```

#### 3.4.2 资源详情页

```mermaid
graph TB
    subgraph 资源详情页
        Breadcrumb[面包屑导航]
        MediaViewer[媒体查看器<br/>图片/视频/3D/音频]
        AssetInfo[资源信息<br/>标题/作者/价格/标签]
        ActionButtons[操作按钮<br/>下载/收藏/点赞]
        Tabs[标签页<br/>描述/评论/相关推荐]
        Description[资源描述<br/>技术参数/AI 模型信息]
        Comments[评论区]
        Related[相关推荐]
    end
    
    Breadcrumb --> MediaViewer
    MediaViewer --> AssetInfo
    AssetInfo --> ActionButtons
    ActionButtons --> Tabs
    Tabs --> Description
    Tabs --> Comments
    Tabs --> Related
```

#### 3.4.3 创作者中心

```mermaid
graph TB
    subgraph 创作者中心
        DashboardLayout[后台布局<br/>侧边栏 + 内容区]
        Overview[概览卡片<br/>积分/收益/下载量统计]
        AssetList[资源列表<br/>状态/操作]
        UploadModal[上传弹窗<br/>分步表单]
        EarningsChart[收益图表<br/>日/周/月趋势]
    end
    
    DashboardLayout --> Overview
    DashboardLayout --> AssetList
    AssetList --> UploadModal
    DashboardLayout --> EarningsChart
```

### 3.5 状态管理设计

```typescript
// stores/user.ts - 用户状态
import { create } from 'zustand'
import { persist } from 'zustand/middleware'

interface User {
  id: number
  username: string
  email: string
  avatarUrl?: string
  userType: 'user' | 'creator' | 'vip'
  creatorLevel?: number
  creditBalance: number
  verificationStatus: 'unverified' | 'pending' | 'verified'
}

interface UserStore {
  user: User | null
  isAuthenticated: boolean
  login: (token: string, user: User) => void
  logout: () => void
  updateCreditBalance: (amount: number) => void
}

export const useUserStore = create<UserStore>()(
  persist(
    (set) => ({
      user: null,
      isAuthenticated: false,
      
      login: (token, user) => {
        localStorage.setItem('token', token)
        set({ user, isAuthenticated: true })
      },
      
      logout: () => {
        localStorage.removeItem('token')
        set({ user: null, isAuthenticated: false })
      },
      
      updateCreditBalance: (amount) =>
        set((state) => ({
          user: state.user
            ? { ...state.user, creditBalance: state.user.creditBalance + amount }
            : null,
        })),
    }),
    { name: 'user-storage' }
  )
)
```

### 3.6 API 客户端设计

```typescript
// services/api.ts
import axios from 'axios'

const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL || '/api/v1',
  timeout: 10000,
})

// 请求拦截器 - 添加 Token
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 响应拦截器 - 处理错误
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Token 过期，跳转登录
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default api
```

### 3.7 文件上传组件

```typescript
// components/business/AssetUploader.tsx
import { useState } from 'react'
import { Upload, message } from 'antd'
import { UploadOutlined } from '@ant-design/icons'

interface AssetUploaderProps {
  assetType: 'image' | 'video' | 'audio' | '3d' | 'prompt'
  onUploadComplete: (urls: string[]) => void
  maxCount?: number
}

export const AssetUploader: React.FC<AssetUploaderProps> = ({
  assetType,
  onUploadComplete,
  maxCount = 1,
}) => {
  const [uploading, setUploading] = useState(false)

  // 获取上传 URL
  const getUploadUrl = async (file: File) => {
    const response = await api.post('/assets/upload-url', {
      filename: file.name,
      contentType: file.type,
      assetType,
    })
    return response.data
  }

  // 直传文件到存储
  const uploadFile = async (file: File, uploadUrl: string) => {
    await fetch(uploadUrl, {
      method: 'PUT',
      body: file,
      headers: {
        'Content-Type': file.type,
      },
    })
  }

  const handleUpload = async (options: any) => {
    const { file, onSuccess, onError } = options
    setUploading(true)

    try {
      // 1. 获取预签名上传 URL
      const { uploadUrl, fileUrl } = await getUploadUrl(file)
      
      // 2. 直传文件到对象存储
      await uploadFile(file, uploadUrl)
      
      // 3. 回调成功
      onSuccess({ fileUrl })
      message.success(`${file.name} 上传成功`)
    } catch (error) {
      message.error(`${file.name} 上传失败`)
      onError(error)
    } finally {
      setUploading(false)
    }
  }

  return (
    <Upload
      accept={getAcceptTypes(assetType)}
      maxCount={maxCount}
      beforeUpload={() => false} // 阻止默认上传
      customRequest={handleUpload}
      progress={{ strokeColor: '#1890ff' }}
    >
      <Button icon={<UploadOutlined />} loading={uploading}>
        选择文件
      </Button>
    </Upload>
  )
}
```

### 3.8 媒体播放器组件

```typescript
// components/media/VideoPlayer.tsx
import { useEffect, useRef } from 'react'
import videojs from 'video.js'
import 'video.js/dist/video-js.css'

interface VideoPlayerProps {
  src: string
  thumbnail?: string
  autoplay?: boolean
}

export const VideoPlayer: React.FC<VideoPlayerProps> = ({
  src,
  thumbnail,
  autoplay = false,
}) => {
  const videoRef = useRef<HTMLDivElement>(null)
  const playerRef = useRef<videojs.Player | null>(null)

  useEffect(() => {
    if (!videoRef.current) return

    playerRef.current = videojs(videoRef.current, {
      autoplay,
      controls: true,
      responsive: true,
      fluid: true,
      poster: thumbnail,
      sources: [{
        src,
        type: 'video/mp4',
      }],
    })

    return () => {
      if (playerRef.current) {
        playerRef.current.dispose()
      }
    }
  }, [src, thumbnail, autoplay])

  return (
    <div data-vjs-player>
      <div ref={videoRef} className="video-js rounded-lg overflow-hidden" />
    </div>
  )
}
```

### 3.9 反向代理配置

由于在线预览环境只暴露单个端口，前端需要配置反向代理将 API 请求转发到后端：

```javascript
// next.config.js
/** @type {import('next').NextConfig} */
const nextConfig = {
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: 'http://localhost:8080/api/:path*',
      },
    ]
  },
  
  // 图片优化
  images: {
    domains: ['minio.neuravault.local', 'localhost'],
    formats: ['image/avif', 'image/webp'],
  },
  
  // 环境变量
  env: {
    NEXT_PUBLIC_API_URL: process.env.API_URL || '/api/v1',
    NEXT_PUBLIC_APP_URL: process.env.APP_URL || 'http://localhost:3000',
  },
}

module.exports = nextConfig
```

### 3.10 SSR/SSG 策略

| 页面类型 | 渲染方式 | 理由 |
|---------|---------|------|
| 首页 | ISR (增量静态) | 频繁更新，需要 SEO |
| 资源列表页 | ISR | 内容频繁变化，需要 SEO |
| 资源详情页 | SSR + ISR | 实时价格，SEO 友好 |
| 用户中心 | SSR | 个性化内容，需要认证 |
| 管理后台 | SSR | 实时数据，需要权限 |
| 登录注册页 | CSR | 纯交互，无需 SEO |

### 3.11 性能优化

**组件懒加载**：
```typescript
const Model3DViewer = dynamic(
  () => import('@/components/media/Model3DViewer'),
  { 
    ssr: false,
    loading: () => <div className="animate-pulse">加载中...</div>
  }
)
```

**图片优化**：
```typescript
import Image from 'next/image'

<Image
  src={asset.thumbnailUrl}
  alt={asset.title}
  width={400}
  height={300}
  loading="lazy"
  placeholder="blur"
  blurDataURL={asset.blurHash}
/>
```

**虚拟列表**：
```typescript
import { FixedSizeList } from 'react-window'

<FixedSizeList
  height={600}
  itemCount={assets.length}
  itemSize={300}
  width="100%"
>
  {({ index, style }) => (
    <div style={style}>
      <AssetCard asset={assets[index]} />
    </div>
  )}
</FixedSizeList>
```

### 3.12 SEO 优化

```typescript
// app/assets/[id]/page.tsx
import { Metadata } from 'next'

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const asset = await fetchAsset(params.id)
  
  return {
    title: `${asset.title} - NeuraVault`,
    description: asset.description,
    openGraph: {
      images: [asset.thumbnailUrl],
      type: 'website',
    },
  }
}
```

### 3.13 响应式设计

```css
/* TailwindCSS 响应式断言 */
/* sm: 640px, md: 768px, lg: 1024px, xl: 1280px, 2xl: 1536px */

/* 网格布局自适应 */
<div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
  <AssetCard />
</div>

/* 移动端隐藏侧边栏 */
<aside className="hidden md:block w-64">
  <Sidebar />
</aside>
```

---

## 四、组件与接口

| 服务 | 职责 | 主要接口 |
|------|------|---------|
| **认证服务** | 用户认证、权限控制 | `/api/v1/auth/*` |
| **用户服务** | 用户管理、积分账户 | `/api/v1/users/*` |
| **资源服务** | 资源 CRUD、文件上传 | `/api/v1/assets/*` |
| **交易服务** | 积分交易、提现 | `/api/v1/transactions/*` |
| **审核服务** | 自动审核、人工审核 | `/api/v1/review/*` |
| **通知服务** | 站内信、邮件、短信 | `/api/v1/notifications/*` |
| **搜索服务** | 全文搜索、筛选 | `/api/v1/search/*` |
| **后台服务** | 管理后台功能 | `/api/v1/admin/*` |

### 3.2 存储策略模式设计

```mermaid
classDiagram
    class StorageStrategy {
        <<interface>>
        +Upload(file File, path string) (string, error)
        +Download(path string) (File, error)
        +Delete(path string) error
        +GetURL(path string, expire time.Duration) (string, error)
    }
    
    class MinIOStorage {
        -client *minio.Client
        -bucket string
        +Upload(file File, path string) (string, error)
        +Download(path string) (File, error)
        +Delete(path string) error
        +GetURL(path string, expire time.Duration) (string, error)
    }
    
    class LocalStorage {
        -baseDir string
        +Upload(file File, path string) (string, error)
        +Download(path string) (File, error)
        +Delete(path string) error
        +GetURL(path string, expire time.Duration) (string, error)
    }
    
    class StorageContext {
        -strategy StorageStrategy
        +SetStrategy(strategy StorageStrategy)
        +Upload(file File, path string) (string, error)
        +Download(path string) (File, error)
        +Delete(path string) error
        +GetURL(path string, expire time.Duration) (string, error)
    }
    
    StorageStrategy <|.. MinIOStorage
    StorageStrategy <|.. LocalStorage
    StorageContext --> StorageStrategy
```

### 3.3 核心 API 设计

#### 3.3.1 认证接口
```
POST   /api/v1/auth/register           用户注册
POST   /api/v1/auth/login              用户登录
POST   /api/v1/auth/logout             用户登出
POST   /api/v1/auth/refresh            刷新 Token
POST   /api/v1/auth/password/reset     重置密码
GET    /api/v1/auth/oauth/:provider    第三方登录
```

#### 3.3.2 用户接口
```
GET    /api/v1/users/profile           获取个人信息
PUT    /api/v1/users/profile           更新个人信息
POST   /api/v1/users/verify            实名认证
GET    /api/v1/users/credits           获取积分余额
GET    /api/v1/users/transactions      交易记录
GET    /api/v1/users/assets            我的资源
GET    /api/v1/users/downloads         下载记录
GET    /api/v1/users/favorites         收藏列表
```

#### 3.3.3 资源接口
```
GET    /api/v1/assets                  资源列表（搜索/筛选）
GET    /api/v1/assets/:id              资源详情
POST   /api/v1/assets                  上传资源
PUT    /api/v1/assets/:id              更新资源
DELETE /api/v1/assets/:id              删除资源
POST   /api/v1/assets/:id/download     下载资源
POST   /api/v1/assets/:id/like         点赞资源
POST   /api/v1/assets/:id/rate         评分资源
GET    /api/v1/assets/:id/comments     获取评论
POST   /api/v1/assets/:id/comments     发表评论
POST   /api/v1/assets/upload-url       获取上传 URL
```

#### 3.3.4 交易接口
```
GET    /api/v1/transactions            交易记录
POST   /api/v1/credits/buy             购买积分
POST   /api/v1/withdrawals             申请提现
GET    /api/v1/withdrawals             提现记录
GET    /api/v1/earnings                收益统计
POST   /api/v1/payments/alipay         支付宝支付
POST   /api/v1/payments/wechat         微信支付
POST   /api/v1/payments/stripe         Stripe 支付
```

#### 3.3.5 审核接口
```
GET    /api/v1/review/pending          待审核资源
POST   /api/v1/review/:id/approve      通过审核
POST   /api/v1/review/:id/reject       拒绝审核
GET    /api/v1/review/statistics       审核统计
```

#### 3.3.6 后台管理接口
```
GET    /api/v1/admin/dashboard         仪表盘数据
GET    /api/v1/admin/users             用户列表
PUT    /api/v1/admin/users/:id         管理用户
GET    /api/v1/admin/assets            资源列表
PUT    /api/v1/admin/assets/:id        管理资源
GET    /api/v1/admin/withdrawals       提现申请
POST   /api/v1/admin/withdrawals/:id   审批提现
GET    /api/v1/admin/analytics         数据分析
```

### 3.4 中间件设计

```mermaid
graph LR
    Request[请求] --> CORS[CORS 中间件]
    CORS --> Logger[日志中间件]
    Logger --> Recovery[恢复中间件]
    Recovery --> RateLimit[限流中间件]
    RateLimit --> Auth[认证中间件]
    Auth --> RBAC[权限中间件]
    RBAC --> Handler[业务 Handler]
```

---

## 四、数据模型

### 4.1 数据库 ER 图

```mermaid
erDiagram
    USERS ||--o{ ASSETS : creates
    USERS ||--o{ TRANSACTIONS : has
    USERS ||--o{ DOWNLOADS : makes
    USERS ||--o{ WITHDRAWALS : requests
    USERS ||--o{ FAVORITES : has
    USERS ||--o{ COMMENTS : writes
    
    ASSETS ||--o{ DOWNLOADS : has
    ASSETS ||--o{ TRANSACTIONS : generates
    ASSETS ||--o{ COMMENTS : has
    ASSETS ||--o{ REVIEWS : has
    
    CATEGORIES ||--o{ ASSETS : contains
    
    TRANSACTIONS }o--|| USERS : relates
    TRANSACTIONS }o--o| ASSETS : relates
    
    DOWNLOADS }o--|| USERS : by
    DOWNLOADS }o--|| ASSETS : of
    
    WITHDRAWALS }o--|| USERS : by
    
    FAVORITES }o--|| USERS : by
    FAVORITES }o--|| ASSETS : of
    
    COMMENTS }o--|| USERS : by
    COMMENTS }o--|| ASSETS : about
    
    REVIEWS }o--|| USERS : by
    REVIEWS }o--|| ASSETS : about
    
    USERS {
        bigint id PK
        string username UK
        string email UK
        string phone UK
        string password_hash
        string avatar_url
        text bio
        string user_type
        int creator_level
        int credit_balance
        decimal total_earned
        int total_downloaded
        string verification_status
        string status
        datetime last_login_at
        datetime created_at
        datetime updated_at
    }
    
    ASSETS {
        bigint id PK
        bigint creator_id FK
        string title
        text description
        string asset_type
        bigint category_id FK
        json tags
        string file_url
        string thumbnail_url
        string preview_url
        int file_size
        string file_format
        int price_credits
        string license_type
        string ai_model_used
        text prompt_used
        int download_count
        int view_count
        decimal rating_avg
        int rating_count
        string status
        string reject_reason
        datetime published_at
        datetime created_at
        datetime updated_at
    }
    
    TRANSACTIONS {
        bigint id PK
        bigint user_id FK
        string type
        int amount
        int balance_before
        int balance_after
        bigint related_asset_id FK
        bigint related_user_id FK
        string description
        string status
        datetime created_at
    }
    
    DOWNLOADS {
        bigint id PK
        bigint user_id FK
        bigint asset_id FK
        int credits_paid
        int creator_earnings
        int platform_fee
        string download_url
        datetime url_expires_at
        datetime downloaded_at
    }
    
    WITHDRAWALS {
        bigint id PK
        bigint user_id FK
        decimal amount
        decimal fee
        decimal actual_amount
        string payment_method
        json account_info
        string status
        bigint processed_by FK
        datetime processed_at
        string reject_reason
        string transaction_id
        datetime created_at
        datetime updated_at
    }
    
    FAVORITES {
        bigint id PK
        bigint user_id FK
        bigint asset_id FK
        string collection_name
        datetime created_at
    }
    
    COMMENTS {
        bigint id PK
        bigint user_id FK
        bigint asset_id FK
        text content
        int parent_id FK
        int likes_count
        string status
        datetime created_at
        datetime updated_at
    }
    
    REVIEWS {
        bigint id PK
        bigint user_id FK
        bigint asset_id FK
        int rating
        text comment
        json images
        int likes_count
        datetime created_at
        datetime updated_at
    }
    
    CATEGORIES {
        int id PK
        string name
        int parent_id FK
        string icon_url
        int sort_order
    }
```

### 4.2 核心表结构

#### 4.2.1 用户表 (users)
```sql
CREATE TABLE users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    phone VARCHAR(20) UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    avatar_url VARCHAR(500),
    bio TEXT,
    user_type ENUM('visitor', 'user', 'creator', 'vip', 'admin', 'moderator') DEFAULT 'user',
    creator_level TINYINT DEFAULT 1,
    credit_balance INT DEFAULT 100,
    total_earned DECIMAL(10,2) DEFAULT 0,
    total_downloaded INT DEFAULT 0,
    verification_status ENUM('unverified', 'pending', 'verified') DEFAULT 'unverified',
    status ENUM('active', 'disabled', 'banned') DEFAULT 'active',
    last_login_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_email (email),
    INDEX idx_username (username),
    INDEX idx_created_at (created_at)
);
```

#### 4.2.2 资源表 (assets)
```sql
CREATE TABLE assets (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    creator_id BIGINT NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    asset_type ENUM('image', 'video', 'audio', '3d', 'prompt') NOT NULL,
    category_id INT,
    tags JSON,
    file_url VARCHAR(500) NOT NULL,
    thumbnail_url VARCHAR(500),
    preview_url VARCHAR(500),
    file_size INT NOT NULL,
    file_format VARCHAR(20),
    price_credits INT NOT NULL,
    license_type ENUM('personal', 'commercial', 'exclusive', 'free') DEFAULT 'personal',
    ai_model_used VARCHAR(100),
    prompt_used TEXT,
    download_count INT DEFAULT 0,
    view_count INT DEFAULT 0,
    rating_avg DECIMAL(2,1) DEFAULT 0,
    rating_count INT DEFAULT 0,
    status ENUM('pending', 'approved', 'rejected', 'disabled') DEFAULT 'pending',
    reject_reason VARCHAR(500),
    published_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (creator_id) REFERENCES users(id),
    INDEX idx_creator_id (creator_id),
    INDEX idx_asset_type (asset_type),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    FULLTEXT idx_search (title, description)
);
```

#### 4.2.3 交易记录表 (transactions)
```sql
CREATE TABLE transactions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    type ENUM('earn', 'spend', 'withdraw', 'deposit', 'refund') NOT NULL,
    amount INT NOT NULL,
    balance_before INT NOT NULL,
    balance_after INT NOT NULL,
    related_asset_id BIGINT,
    related_user_id BIGINT,
    description VARCHAR(500),
    status ENUM('pending', 'completed', 'failed') DEFAULT 'pending',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    INDEX idx_user_id (user_id),
    INDEX idx_type (type),
    INDEX idx_created_at (created_at)
);
```

#### 4.2.4 下载记录表 (downloads)
```sql
CREATE TABLE downloads (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    asset_id BIGINT NOT NULL,
    credits_paid INT NOT NULL,
    creator_earnings INT NOT NULL,
    platform_fee INT NOT NULL,
    download_url VARCHAR(500),
    url_expires_at DATETIME,
    downloaded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (asset_id) REFERENCES assets(id),
    INDEX idx_user_id (user_id),
    INDEX idx_asset_id (asset_id),
    INDEX idx_downloaded_at (downloaded_at)
);
```

#### 4.2.5 提现申请表 (withdrawals)
```sql
CREATE TABLE withdrawals (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    fee DECIMAL(10,2) NOT NULL,
    actual_amount DECIMAL(10,2) NOT NULL,
    payment_method ENUM('alipay', 'wechat', 'bank_transfer', 'stripe') NOT NULL,
    account_info JSON NOT NULL,
    status ENUM('pending', 'approved', 'rejected', 'processing', 'completed') DEFAULT 'pending',
    processed_by BIGINT,
    processed_at DATETIME,
    reject_reason VARCHAR(500),
    transaction_id VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    INDEX idx_user_id (user_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
);
```

### 4.3 SQLite 到 PostgreSQL 迁移策略

```go
// 数据库接口抽象
type Database interface {
    Connect(dsn string) error
    Close() error
    Migrate() error
    // ... 其他方法
}

// SQLite 实现
type SQLiteDB struct {
    // SQLite 特定实现
}

// PostgreSQL 实现
type PostgreSQLDB struct {
    // PostgreSQL 特定实现
}

// 迁移脚本
// 1. 导出 SQLite 数据
// 2. 转换 schema
// 3. 导入 PostgreSQL
// 4. 数据校验
```

---

## 五、核心业务流程

### 5.1 资源上传与审核流程

```mermaid
sequenceDiagram
    participant C as 创作者
    participant API as API 服务
    participant Storage as 存储服务
    participant Detect as 检测服务
    participant Queue as 审核队列
    participant M as 审核员
    participant DB as 数据库
    
    C->>API: 1. 请求上传 URL
    API->>Storage: 2. 生成预签名 URL
    Storage-->>API: 3. 返回上传 URL
    API-->>C: 4. 返回上传 URL
    
    C->>Storage: 5. 直传文件
    Storage-->>C: 6. 上传成功
    
    C->>API: 7. 提交资源信息
    API->>DB: 8. 创建资源记录 (pending)
    
    API->>Detect: 9. 异步触发检测
    Detect->>Detect: 10. 病毒扫描
    Detect->>Detect: 11. 敏感内容检测
    Detect->>Detect: 12. 相似度检测
    
    alt 检测异常
        Detect->>DB: 13. 标记可疑
        API->>Queue: 14. 加入人工审核队列
    else 检测通过
        API->>Queue: 14. 加入审核队列
    end
    
    M->>API: 15. 获取待审核列表
    API->>DB: 16. 查询待审核资源
    DB-->>API: 17. 返回结果
    API-->>M: 18. 展示审核界面
    
    M->>API: 19. 提交审核结果
    API->>DB: 20. 更新资源状态
    
    alt 审核通过
        DB->>DB: 21. 发放上传奖励
        API->>C: 22. 通知审核通过
    else 审核拒绝
        API->>C: 22. 通知拒绝原因
    end
```

### 5.2 资源下载与交易流程

```mermaid
sequenceDiagram
    participant U as 用户
    participant API as API 服务
    participant DB as 数据库
    participant Tx as 交易服务
    participant Notify as 通知服务
    participant Storage as 存储服务
    
    U->>API: 1. 请求下载资源
    API->>DB: 2. 查询资源信息
    DB-->>API: 3. 返回价格和作者 ID
    API->>DB: 4. 查询用户积分余额
    
    alt 余额不足
        API-->>U: 5. 返回余额不足错误
        API->>U: 6. 引导充值
    else 余额充足
        API->>Tx: 7. 发起交易
        
        Tx->>DB: 8. 扣除用户积分 (原子操作)
        Tx->>DB: 9. 计算创作者分成
        Tx->>DB: 10. 记录待结算收益
        Tx->>DB: 11. 记录交易流水
        Tx->>DB: 12. 增加下载计数
        
        DB-->>Tx: 13. 交易成功
        
        Tx->>Storage: 14. 生成下载链接
        Storage-->>Tx: 15. 返回临时下载 URL
        Tx-->>API: 16. 返回下载信息
        
        API->>Notify: 17. 异步发送通知
        Notify->>U: 18. 下载成功通知
        Notify->>DB: 19. 记录通知
        
        API-->>U: 20. 返回下载链接
    end
```

### 5.3 提现流程

```mermaid
sequenceDiagram
    participant C as 创作者
    participant API as API 服务
    participant DB as 数据库
    participant Finance as 财务服务
    participant Payment as 支付网关
    participant Notify as 通知服务
    
    C->>API: 1. 申请提现
    API->>DB: 2. 查询可提现余额
    API->>DB: 3. 校验最低金额
    
    alt 校验失败
        API-->>C: 4. 返回错误原因
    else 校验通过
        API->>DB: 5. 冻结余额
        DB->>DB: 6. 创建提现记录 (pending)
        API-->>C: 7. 申请成功
        
        API->>Finance: 8. 异步通知审核
        
        Finance->>DB: 9. 查询历史记录 (风控)
        
        alt 自动审核通过
            Finance->>Payment: 10. 调用支付接口打款
            Payment-->>Finance: 11. 打款结果
            Finance->>DB: 12. 更新状态 (completed)
        else 转人工审核
            Finance->>DB: 12. 更新状态 (manual_review)
        end
        
        Finance->>Notify: 13. 发送提现结果通知
        Notify->>C: 14. 通知到账信息
    end
```

---

## 六、正确性属性

### 6.1 数据一致性

1. **积分交易一致性**
   - 使用数据库事务保证积分扣减和增加同时成功或失败
   - 采用乐观锁防止并发下的积分超扣
   - 所有交易记录必须包含 `balance_before` 和 `balance_after`

2. **资源状态一致性**
   - 资源状态流转：pending → approved/rejected
   - 已审核通过的资源不允许直接删除，只能软禁用
   - 上下架操作需要记录操作日志

3. **提现状态一致性**
   - 状态流转：pending → approved/rejected → processing → completed
   - 冻结的积分在提现拒绝或失败时必须解冻

### 6.2 并发控制

```go
// 乐观锁示例
type User struct {
    ID            int64
    CreditBalance int
    Version       int  // 乐观锁版本号
}

// 更新积分时检查版本号
UPDATE users 
SET credit_balance = ?, version = version + 1 
WHERE id = ? AND version = ?
```

### 6.3 幂等性保证

1. **支付回调**：使用唯一订单号保证重复回调不重复入账
2. **提现申请**：同一用户短时间内相同金额申请视为同一请求
3. **资源下载**：已购买的资源重复下载不重复扣费

### 6.4 事务边界

```go
// 交易服务伪代码
func (s *TradeService) DownloadAsset(ctx context.Context, userID, assetID int64) error {
    tx := s.db.BeginTx(ctx, nil)
    defer tx.Rollback()
    
    // 1. 查询资源信息
    asset, err := s.assetRepo.GetByID(tx, assetID)
    if err != nil {
        return err
    }
    
    // 2. 查询用户余额（加锁）
    user, err := s.userRepo.LockAndGet(tx, userID)
    if err != nil {
        return err
    }
    
    // 3. 余额校验
    if user.CreditBalance < asset.PriceCredits {
        return ErrInsufficientBalance
    }
    
    // 4. 扣减用户积分
    err = s.userRepo.DeductCredits(tx, userID, asset.PriceCredits)
    if err != nil {
        return err
    }
    
    // 5. 计算分成
    creatorShare := CalculateCreatorShare(asset.PriceCredits, user.CreatorLevel)
    platformFee := asset.PriceCredits - creatorShare
    
    // 6. 记录创作者待结算收益
    err = s.earningsRepo.Add(tx, asset.CreatorID, creatorShare, assetID)
    if err != nil {
        return err
    }
    
    // 7. 记录交易流水
    err = s.transactionRepo.Create(tx, &Transaction{...})
    if err != nil {
        return err
    }
    
    // 8. 增加下载计数
    err = s.assetRepo.IncrementDownloadCount(tx, assetID)
    if err != nil {
        return err
    }
    
    return tx.Commit()
}
```

---

## 七、错误处理

### 7.1 错误分类

```mermaid
graph TD
    Error[错误] --> ClientErr[客户端错误 4xx]
    Error --> ServerErr[服务端错误 5xx]
    
    ClientErr --> ValidationError[参数校验错误]
    ClientErr --> AuthError[认证错误]
    ClientErr --> PermissionError[权限错误]
    ClientErr --> ResourceNotFoundError[资源不存在]
    
    ServerErr --> DatabaseError[数据库错误]
    ServerErr --> ExternalServiceError[外部服务错误]
    ServerErr --> InternalError[内部错误]
```

### 7.2 统一错误响应格式

```go
type ErrorResponse struct {
    Code       string      `json:"code"`
    Message    string      `json:"message"`
    Details    interface{} `json:"details,omitempty"`
    RequestID  string      `json:"request_id"`
    Timestamp  int64       `json:"timestamp"`
}

// 错误码定义
const (
    // 通用错误
    ErrCodeOK                  = "OK"
    ErrCodeBadRequest          = "BAD_REQUEST"
    ErrCodeUnauthorized        = "UNAUTHORIZED"
    ErrCodeForbidden           = "FORBIDDEN"
    ErrCodeNotFound            = "NOT_FOUND"
    ErrCodeInternalServer      = "INTERNAL_SERVER"
    
    // 业务错误
    ErrCodeInsufficientBalance = "INSUFFICIENT_BALANCE"
    ErrCodeAssetNotFound       = "ASSET_NOT_FOUND"
    ErrCodeReviewPending       = "REVIEW_PENDING"
    ErrCodeWithdrawalLimit     = "WITHDRAWAL_LIMIT"
)
```

### 7.3 重试与降级策略

```go
// 重试中间件
func RetryMiddleware(maxRetries int, backoff time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        var err error
        for i := 0; i < maxRetries; i++ {
            c.Next()
            if c.Writer.Status() < 500 {
                return
            }
            time.Sleep(backoff * time.Duration(i+1))
        }
    }
}

// 降级策略：搜索服务不可用时返回缓存结果
func (s *SearchService) SearchWithFallback(ctx context.Context, query string) (*SearchResult, error) {
    result, err := s.elasticsearch.Search(ctx, query)
    if err != nil {
        // 降级到 Redis 缓存的热门搜索
        log.Warn("Elasticsearch unavailable, using cached results")
        return s.redis.GetCachedSearch(query)
    }
    return result, nil
}
```

---

## 八、测试策略

### 8.1 测试分层

```mermaid
graph TB
    subgraph 金字塔顶层
        E2E[E2E 测试<br/>10%]
    end
    
    subgraph 金字塔中层
        Integration[集成测试<br/>20%]
    end
    
    subgraph 金字塔底层
        Unit[单元测试<br/>70%]
    end
```

### 8.2 单元测试

```go
// 交易服务单元测试示例
func TestTradeService_DownloadAsset_InsufficientBalance(t *testing.T) {
    // 准备测试数据
    mockDB := &MockDatabase{}
    mockDB.On("LockAndGet", int64(1)).Return(&User{CreditBalance: 50}, nil)
    
    service := NewTradeService(mockDB)
    
    // 执行测试
    err := service.DownloadAsset(context.Background(), 1, 100)
    
    // 断言
    assert.Error(t, err)
    assert.Equal(t, ErrInsufficientBalance, err)
    mockDB.AssertNotCalled(t, "DeductCredits")
}
```

### 8.3 集成测试

```go
// API 集成测试
func TestAssetsAPI_UploadAndDownload(t *testing.T) {
    // 启动测试服务器
    server := setupTestServer()
    defer server.Close()
    
    // 1. 用户登录
    token := login(server, "testuser", "password")
    
    // 2. 上传资源
    assetID := uploadAsset(server, token, "test-image.jpg")
    
    // 3. 模拟审核通过
    approveAsset(server, "admin-token", assetID)
    
    // 4. 下载资源
    downloadURL := downloadAsset(server, token, assetID)
    
    // 5. 验证下载链接有效
    resp, err := http.Get(downloadURL)
    assert.NoError(t, err)
    assert.Equal(t, 200, resp.StatusCode)
}
```

### 8.4 E2E 测试

```gherkin
# 资源上传与审核流程
Feature: 资源上传与审核
  
  Scenario: 创作者成功上传资源并通过审核
    Given 创作者已登录
    When 上传图片资源
    And 填写资源信息
    And 提交审核
    Then 资源状态为"待审核"
    
    When 审核员审核通过
    Then 资源状态为"已发布"
    And 创作者获得上传奖励
    And 资源可被搜索到
```

### 8.5 性能测试

```go
// 并发下载测试
func BenchmarkConcurrentDownload(b *testing.B) {
    setupTestEnvironment()
    
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            // 模拟下载请求
            client := newTestClient()
            response := client.DownloadAsset(validToken, assetID)
            
            if response.StatusCode != 200 {
                b.Fatalf("Download failed: %d", response.StatusCode)
            }
        }
    })
}
```

### 8.6 测试覆盖率要求

| 服务类型 | 覆盖率要求 |
|---------|-----------|
| 核心业务服务 | ≥85% |
| 通用工具 | ≥90% |
| API Handler | ≥70% |
| 数据访问层 | ≥80% |

---

## 九、部署与运维

### 9.1 Docker 部署配置

```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o neuravault ./cmd/server

FROM alpine:3.18
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /app/neuravault .
COPY --from=builder /app/config/config.yaml ./config/

EXPOSE 8080
CMD ["./neuravault"]
```

### 9.2 Docker Compose（开发环境）

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=sqlite://./data/neuravault.db
      - REDIS_URL=redis://redis:6379
      - STORAGE_TYPE=minio
      - MINIO_ENDPOINT=minio:9000
      - MINIO_ACCESS_KEY=minioadmin
      - MINIO_SECRET_KEY=minioadmin
    volumes:
      - ./data:/app/data
      - ./uploads:/app/uploads
    depends_on:
      - redis
      - minio
    
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    
  minio:
    image: minio/minio:latest
    ports:
      - "9000:9000"
      - "9001:9001"
    environment:
      - MINIO_ROOT_USER=minioadmin
      - MINIO_ROOT_PASSWORD=minioadmin
    volumes:
      - minio_data:/data
    command: server /data --console-address ":9001"
    
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
    depends_on:
      - app

volumes:
  redis_data:
  minio_data:
```

### 9.3 生产环境部署（AWS）

```yaml
# Kubernetes Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: neuravault-api
spec:
  replicas: 4
  selector:
    matchLabels:
      app: neuravault-api
  template:
    metadata:
      labels:
        app: neuravault-api
    spec:
      containers:
        - name: api
          image: neuravault/api:latest
          ports:
            - containerPort: 8080
          env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: db-secret
                  key: postgres-url
            - name: REDIS_URL
              value: "redis://elasticache-endpoint:6379"
            - name: STORAGE_TYPE
              value: "minio"
            - name: MINIO_ENDPOINT
              value: "minio.neuravault.internal:9000"
          resources:
            requests:
              memory: "256Mi"
              cpu: "250m"
            limits:
              memory: "512Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 30
            periodSeconds: 10
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
```

### 9.4 监控与告警

```yaml
# Prometheus 监控配置
scrape_configs:
  - job_name: 'neuravault-api'
    static_configs:
      - targets: ['neuravault-api:8080']
    metrics_path: /metrics
    
# Grafana 仪表盘指标
# - 请求 QPS
# - 响应延迟 (p50, p95, p99)
# - 错误率
# - 数据库连接数
# - Redis 命中率
# - 存储空间使用率
# - 活跃用户数
# - 交易成功率
```

---

## 十、安全设计

### 10.1 认证与授权

```mermaid
graph LR
    User[用户] -->|1. 登录请求 | API[API 服务]
    API -->|2. 验证凭据 | Auth[认证服务]
    Auth -->|3. 生成 Token| JWT[JWT]
    JWT -->|4. 返回| User
    User -->|5. 携带 Token 请求| API
    API -->|6. 验证 Token| Middleware[认证中间件]
    Middleware -->|7. 解析用户信息| RBAC[RBAC 权限]
    RBAC -->|8. 授权检查 | Handler[业务 Handler]
```

### 10.2 JWT Token 设计

```go
type Claims struct {
    jwt.RegisteredClaims
    UserID       int64  `json:"user_id"`
    Username     string `json:"username"`
    UserType     string `json:"user_type"`
    CreatorLevel int    `json:"creator_level"`
}

// Token 有效期
// Access Token: 15 分钟
// Refresh Token: 7 天
```

### 10.3 权限矩阵

| 角色 | 资源上传 | 资源下载 | 审核 | 用户管理 | 财务审批 | 系统配置 |
|------|---------|---------|------|---------|---------|---------|
| 访客 | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ |
| 用户 | ✗ | ✓ | ✗ | ✗ | ✗ | ✗ |
| 创作者 | ✓ | ✓ | ✗ | ✗ | ✗ | ✗ |
| VIP | ✓ | ✓ (折扣) | ✗ | ✗ | ✗ | ✗ |
| 审核员 | ✓ | ✓ | ✓ | ✗ | ✗ | ✗ |
| 财务 | ✓ | ✓ | ✗ | ✗ | ✓ | ✗ |
| 管理员 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |

### 10.4 文件安全

```go
// 文件校验
type FileValidator struct {
    allowedTypes map[string][]string  // MIME 类型白名单
    maxSize      int64
}

func (v *FileValidator) Validate(file multipart.File) error {
    // 1. 检查文件大小
    stat, err := file.Stat()
    if err != nil {
        return err
    }
    if stat.Size() > v.maxSize {
        return ErrFileTooLarge
    }
    
    // 2. 检查 MIME 类型
    header := make([]byte, 512)
    _, err = file.Read(header)
    if err != nil {
        return err
    }
    mimeType := http.DetectContentType(header)
    
    if !v.isAllowed(mimeType) {
        return ErrFileTypeNotAllowed
    }
    
    // 3. 病毒扫描（异步）
    go virusScan(file)
    
    return nil
}
```

### 10.5 自建内容审核系统

```go
type ContentModerationService struct {
    nsfwDetector  *NSFWDetector
    violenceDetector *ViolenceDetector
    textModerator *TextModerator
}

// 图片审核
func (s *ContentModerationService) ModerateImage(imagePath string) (*ModerationResult, error) {
    result := &ModerationResult{}
    
    // NSFW 检测
    nsfwScore, err := s.nsfwDetector.Predict(imagePath)
    if err != nil {
        return nil, err
    }
    result.NSFW = nsfwScore
    
    // 暴力内容检测
    violenceScore, err := s.violenceDetector.Predict(imagePath)
    if err != nil {
        return nil, err
    }
    result.Violence = violenceScore
    
    // 综合判断
    if nsfwScore > 0.6 || violenceScore > 0.6 {
        result.Recommendation = MODERATION_REJECT
    } else if nsfwScore > 0.3 || violenceScore > 0.3 {
        result.Recommendation = MODERATION_REVIEW
    } else {
        result.Recommendation = MODERATION_PASS
    }
    
    return result, nil
}

// 文本审核
func (s *ContentModerationService) ModerateText(text string) (*TextModerationResult, error) {
    // 1. 敏感词过滤
    sensitiveWords := s.sensitiveWordFilter.Filter(text)
    
    // 2. 语义分析（基于预训练模型）
    sentimentScore := s.textModerator.Analyze(text)
    
    // 3. 广告检测
    isAd := s.adDetector.Detect(text)
    
    return &TextModerationResult{
        SensitiveWords: sensitiveWords,
        SentimentScore: sentimentScore,
        IsAdvertisement: isAd,
    }, nil
}
```

---

## 十一、项目结构

```
neuravault/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── config/                  # 配置管理
│   │   └── config.go
│   ├── database/                # 数据库连接
│   │   ├── database.go
│   │   ├── sqlite.go
│   │   └── postgres.go
│   ├── handlers/                # HTTP Handlers
│   │   ├── auth.go
│   │   ├── user.go
│   │   ├── asset.go
│   │   ├── trade.go
│   │   ├── review.go
│   │   └── admin.go
│   ├── middleware/              # 中间件
│   │   ├── auth.go
│   │   ├── rbcac.go
│   │   ├── ratelimit.go
│   │   └── logger.go
│   ├── models/                  # 数据模型
│   │   ├── user.go
│   │   ├── asset.go
│   │   ├── transaction.go
│   │   └── withdrawal.go
│   ├── repository/              # 数据访问层
│   │   ├── user.go
│   │   ├── asset.go
│   │   └── transaction.go
│   ├── services/                # 业务服务层
│   │   ├── auth.go
│   │   ├── user.go
│   │   ├── asset.go
│   │   ├── trade.go
│   │   ├── review.go
│   │   └── storage.go
│   ├── storage/                 # 存储服务
│   │   ├── strategy.go
│   │   ├── minio.go
│   │   └── local.go
│   ├── moderation/              # 内容审核
│   │   ├── image.go
│   │   └── text.go
│   └── utils/                   # 工具函数
│       ├── jwt.go
│       ├── password.go
│       └── response.go
├── migrations/                  # 数据库迁移
│   ├── 001_create_users.sql
│   ├── 002_create_assets.sql
│   └── ...
├── pkg/                         # 公共包
│   ├── api/                     # API 响应结构
│   └── errors/                  # 错误定义
├── configs/                     # 配置文件
│   ├── development.yaml
│   └── production.yaml
├── scripts/                     # 脚本
│   ├── migrate.go
│   └── seed.go
├── tests/                       # 测试文件
│   ├── unit/
│   ├── integration/
│   └── e2e/
├── Makefile                     # 构建脚本
├── go.mod                       # Go 模块定义
├── go.sum                       # Go 依赖校验
├── docker-compose.yaml          # Docker Compose
├── Dockerfile                   # Docker 镜像
└── README.md
```

---

## 十二、开发计划

### 12.1 里程碑

| 里程碑 | 时间 | 交付物 |
|--------|------|--------|
| M1：项目初始化 | Week 1 | 项目骨架、基础设施配置 |
| M2：用户系统 | Week 2-3 | 注册登录、用户中心、积分系统 |
| M3：资源管理 | Week 4-6 | 上传下载、审核流程、存储服务 |
| M4：交易系统 | Week 7-8 | 积分交易、提现、支付集成 |
| M5：后台管理 | Week 9-10 | 管理后台、数据分析 |
| M6：测试优化 | Week 11-12 | 性能测试、安全审计、Bug 修复 |
| M7：上线部署 | Week 13 | 生产环境部署、监控配置 |

### 12.2 开发优先级

**P0（必须）**：
- 用户注册登录
- 资源上传下载
- 基础审核流程
- 积分系统
- 基础后台管理

**P1（重要）**：
- 第三方支付集成
- 提现系统
- 搜索优化
- 通知系统
- 数据分析

**P2（可选）**：
- 社区功能
- 推荐算法
- VIP 会员
- 活动系统

---

## 十三、引用链接

[^1]: Go 官方文档 - https://golang.org/doc/
[^2]: Gin Web Framework - https://gin-gonic.com/docs/
[^3]: MinIO 官方文档 - https://min.io/docs/minio/linux/index.html
[^4]: AWS 全球基础设施 - https://aws.amazon.com/about-aws/global-infrastructure/
[^5]: PostgreSQL 官方文档 - https://www.postgresql.org/docs/
[^6]: SQLite 官方文档 - https://www.sqlite.org/docs.html

---

**文档审批**：
- 产品经理：_____________
- 技术负责人：_____________
- 日期：2026-04-28
