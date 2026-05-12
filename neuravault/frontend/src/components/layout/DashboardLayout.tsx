'use client'

import { useState } from 'react'
import { Layout, Menu, Avatar, Dropdown, Badge, Button } from 'antd'
import { 
  HomeOutlined, 
  ShoppingOutlined, 
  UploadOutlined, 
  UserOutlined, 
  AppstoreOutlined,
  CheckSquareOutlined,
  SettingOutlined,
  BellOutlined,
  WalletOutlined,
  CreditCardOutlined,
  DollarOutlined,
} from '@ant-design/icons'
import { usePathname, useRouter } from 'next/navigation'
import { useUserStore } from '@/stores/user'
import Link from 'next/link'

const { Header, Sider, Content, Footer } = Layout

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const [collapsed, setCollapsed] = useState(false)
  const pathname = usePathname()
  const router = useRouter()
  const { user, logout, isAuthenticated } = useUserStore()

  const menuItems = [
    {
      key: '/dashboard',
      icon: <HomeOutlined />,
      label: <Link href="/dashboard">概览</Link>,
    },
    {
      key: '/dashboard/assets',
      icon: <AppstoreOutlined />,
      label: <Link href="/dashboard/assets">我的资源</Link>,
    },
    {
      key: '/dashboard/assets/upload',
      icon: <UploadOutlined />,
      label: <Link href="/dashboard/assets/upload">上传资源</Link>,
    },
    {
      key: '/dashboard/downloads',
      icon: <ShoppingOutlined />,
      label: <Link href="/dashboard/downloads">下载记录</Link>,
    },
    {
      key: '/dashboard/earnings',
      icon: <UserOutlined />,
      label: <Link href="/dashboard/earnings">收益管理</Link>,
    },
    {
      key: '/dashboard/withdraw',
      icon: <DollarOutlined />,
      label: <Link href="/dashboard/withdraw">提现申请</Link>,
    },
    {
      key: '/wallet',
      icon: <WalletOutlined />,
      label: <Link href="/wallet">我的钱包</Link>,
    },
    {
      key: '/topup',
      icon: <CreditCardOutlined />,
      label: <Link href="/topup">充值积分</Link>,
    },
    {
      type: 'divider',
    },
    {
      key: '/dashboard/review',
      icon: <CheckSquareOutlined />,
      label: <Link href="/dashboard/review">审核管理</Link>,
    },
    {
      key: '/dashboard/settings',
      icon: <SettingOutlined />,
      label: <Link href="/dashboard/settings">账户设置</Link>,
    },
  ]

  const userMenuItems = [
    {
      key: 'profile',
      label: <Link href="/dashboard/settings">个人中心</Link>,
    },
    {
      key: 'logout',
      label: '退出登录',
      onClick: () => {
        logout()
        router.push('/login')
      },
    },
  ]

  return (
    <Layout className="min-h-screen">
      <Sider collapsible collapsed={collapsed} onCollapse={(value) => setCollapsed(value)}>
        <div className="h-16 flex items-center justify-center">
          <h1 className={`text-white text-xl font-bold ${collapsed ? 'text-sm' : ''}`}>
            {collapsed ? 'NV' : 'NeuraVault'}
          </h1>
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[pathname]}
          items={menuItems}
        />
      </Sider>
      
      <Layout>
        <Header className="bg-white px-6 flex items-center justify-between shadow-sm">
          <div className="flex items-center gap-4">
            <Button
              type="text"
              icon={collapsed ? <AppstoreOutlined /> : <AppstoreOutlined />}
              onClick={() => setCollapsed(!collapsed)}
            />
            <Link href="/" className="text-lg font-semibold text-gray-800 hover:text-blue-600">
              返回主页
            </Link>
          </div>
          
          <div className="flex items-center gap-4">
            <Badge count={3} size="small">
              <Button type="text" icon={<BellOutlined />} />
            </Badge>
            
            {isAuthenticated && user && (
              <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
                <div className="flex items-center gap-2 cursor-pointer hover:bg-gray-100 p-2 rounded-lg">
                  <Avatar size="small" src={user.avatar_url}>
                    {user.username?.[0]?.toUpperCase()}
                  </Avatar>
                  <div className="text-sm">
                    <div className="font-medium">{user.username}</div>
                    <div className="text-gray-500 text-xs">
                      {user.credit_balance} 积分
                    </div>
                  </div>
                </div>
              </Dropdown>
            )}
          </div>
        </Header>
        
        <Content className="m-4">
          {children}
        </Content>
        
        <Footer className="text-center text-gray-500">
          NeuraVault AI 数字资产交易平台 ©2024
        </Footer>
      </Layout>
    </Layout>
  )
}
