'use client'

import Link from 'next/link'
import { WalletOutlined, RocketOutlined, ShoppingCartOutlined, StarOutlined, DollarOutlined } from '@ant-design/icons'

export default function HomePage() {
  return (
    <div className="min-h-screen bg-white">
      <nav className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between h-16">
            <div className="flex items-center">
              <Link href="/" className="text-2xl font-bold" style={{ color: '#1890ff' }}>
                NeuraVault
              </Link>
            </div>
            <div className="flex items-center space-x-4">
              <Link href="/assets" className="text-gray-700 hover:text-gray-900">
                资源市场
              </Link>
              <Link href="/topup" className="text-gray-700 hover:text-gray-900 flex items-center gap-1">
                <DollarOutlined />
                充值
              </Link>
              <Link href="/wallet" className="text-gray-700 hover:text-gray-900 flex items-center gap-1">
                <WalletOutlined />
                钱包
              </Link>
              <Link href="/login" className="text-gray-700 hover:text-gray-900">
                登录
              </Link>
              <Link href="/register" className="text-white px-4 py-2 rounded-md hover:opacity-90" style={{ backgroundColor: '#1890ff' }}>
                注册
              </Link>
            </div>
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
        {/* 充值引导卡片 */}
        <div className="bg-gradient-to-r from-blue-50 to-purple-50 rounded-2xl p-8 mb-12 border" style={{ borderColor: '#1890ff' }}>
          <div className="text-center max-w-3xl mx-auto">
            <h2 className="text-3xl font-bold mb-4" style={{ color: '#1890ff' }}>
              <DollarOutlined className="mr-2" /> 限时充值优惠
            </h2>
            <p className="text-gray-700 mb-6 text-lg">
              充值积分，畅享海量 AI 资源！新用户首充享额外 20% 赠送
            </p>
            <div className="flex justify-center gap-4">
              <Link
                href="/topup"
                className="text-white px-8 py-3 rounded-md text-lg font-semibold hover:opacity-90 transition-opacity flex items-center gap-2"
                style={{ backgroundColor: '#1890ff' }}
              >
                <RocketOutlined />
                立即充值
              </Link>
              <Link
                href="/wallet"
                className="px-8 py-3 rounded-md text-lg font-semibold border-2 hover:bg-gray-50 transition-colors"
                style={{ borderColor: '#1890ff', color: '#1890ff' }}
              >
                <WalletOutlined className="mr-2" />
                查看钱包
              </Link>
            </div>
            <div className="flex justify-center gap-8 mt-6 text-sm text-gray-600">
              <span className="flex items-center gap-1">
                <StarOutlined style={{ color: '#faad14' }} /> 积分永久有效
              </span>
              <span className="flex items-center gap-1">
                <StarOutlined style={{ color: '#faad14' }} /> 即时到账
              </span>
              <span className="flex items-center gap-1">
                <StarOutlined style={{ color: '#faad14' }} /> 支持所有资源
              </span>
            </div>
          </div>
        </div>
        <div className="text-center mb-12">
          <h1 className="text-5xl font-bold mb-4" style={{ color: '#1890ff' }}>
            AI 数字资产交易平台
          </h1>
          <p className="text-xl text-gray-600 mb-8">
            发现、交易和分享 AI 生成的图片、视频、音乐、3D 模型和提示词
          </p>
          <div className="flex justify-center gap-4">
            <Link
              href="/assets"
              className="text-white px-8 py-3 rounded-md text-lg font-semibold hover:opacity-90 transition-opacity flex items-center gap-2"
              style={{ backgroundColor: '#1890ff' }}
            >
              <ShoppingCartOutlined />
              探索资源
            </Link>
            <Link
              href="/register"
              className="px-8 py-3 rounded-md text-lg font-semibold border-2 hover:bg-gray-50 transition-colors"
              style={{ borderColor: '#1890ff', color: '#1890ff' }}
            >
              成为创作者
            </Link>
          </div>
        </div>

        <div className="mt-16">
          <h2 className="text-3xl font-bold text-gray-900 mb-8 text-center">
            资源类型
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-5 gap-6">
            {[
              { name: '图片', desc: 'AI 生成的高质量图片' },
              { name: '视频', desc: '动画短片和特效素材' },
              { name: '音乐', desc: '背景音乐和音效' },
              { name: '3D 模型', desc: '角色、场景和道具' },
              { name: '提示词', desc: 'AI 生成提示词包' },
            ].map((item) => (
              <div key={item.name} className="bg-gray-50 rounded-lg p-6 text-center hover:shadow-md transition-shadow">
                <h3 className="text-xl font-semibold text-gray-900 mb-2">{item.name}</h3>
                <p className="text-gray-600">{item.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </main>

      <footer className="bg-gray-50 mt-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
          <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
            <div>
              <h3 className="text-lg font-semibold text-gray-900 mb-4">关于</h3>
              <ul className="space-y-2 text-gray-600">
                <li><Link href="/about" className="hover:text-gray-900">关于我们</Link></li>
                <li><Link href="/careers" className="hover:text-gray-900">加入我们</Link></li>
                <li><Link href="/press" className="hover:text-gray-900">媒体报道</Link></li>
              </ul>
            </div>
            <div>
              <h3 className="text-lg font-semibold text-gray-900 mb-4">支持</h3>
              <ul className="space-y-2 text-gray-600">
                <li><Link href="/help" className="hover:text-gray-900">帮助中心</Link></li>
                <li><Link href="/contact" className="hover:text-gray-900">联系我们</Link></li>
                <li><Link href="/faq" className="hover:text-gray-900">常见问题</Link></li>
              </ul>
            </div>
            <div>
              <h3 className="text-lg font-semibold text-gray-900 mb-4">法律</h3>
              <ul className="space-y-2 text-gray-600">
                <li><Link href="/terms" className="hover:text-gray-900">服务条款</Link></li>
                <li><Link href="/privacy" className="hover:text-gray-900">隐私政策</Link></li>
                <li><Link href="/licenses" className="hover:text-gray-900">授权说明</Link></li>
              </ul>
            </div>
            <div>
              <h3 className="text-lg font-semibold text-gray-900 mb-4">创作者</h3>
              <ul className="space-y-2 text-gray-600">
                <li><Link href="/creator-guide" className="hover:text-gray-900">创作指南</Link></li>
                <li><Link href="/pricing" className="hover:text-gray-900">定价策略</Link></li>
                <li><Link href="/blog" className="hover:text-gray-900">官方博客</Link></li>
              </ul>
            </div>
          </div>
          <div className="mt-8 pt-8 border-t border-gray-200 text-center text-gray-600">
            <p>&copy; 2024 NeuraVault. All rights reserved.</p>
          </div>
        </div>
      </footer>
    </div>
  )
}
