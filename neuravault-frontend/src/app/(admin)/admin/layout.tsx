'use client';

import { useEffect, useState } from 'react';
import { Layout, Menu, Typography, Badge } from 'antd';
import {
  DashboardOutlined,
  AuditOutlined,
  WalletOutlined,
  UserOutlined,
  ShoppingOutlined,
} from '@ant-design/icons';
import AdminDashboard from './page';
import ReviewManagement from './reviews/page';
import WithdrawalManagement from './withdrawals/page';

const { Header, Sider, Content } = Layout;
const { Title } = Typography;

export default function AdminLayout() {
  const [selectedKey, setSelectedKey] = useState('dashboard');

  const menuItems = [
    {
      key: 'dashboard',
      label: '仪表盘',
      icon: <DashboardOutlined />,
    },
    {
      key: 'reviews',
      label: '审核管理',
      icon: <AuditOutlined />,
    },
    {
      key: 'withdrawals',
      label: '提现管理',
      icon: <WalletOutlined />,
    },
    {
      key: 'users',
      label: '用户管理',
      icon: <UserOutlined />,
    },
    {
      key: 'assets',
      label: '资源管理',
      icon: <ShoppingOutlined />,
    },
  ];

  const renderContent = () => {
    switch (selectedKey) {
      case 'dashboard':
        return <AdminDashboard />;
      case 'reviews':
        return <ReviewManagement />;
      case 'withdrawals':
        return <WithdrawalManagement />;
      case 'users':
        return <div className="p-6"><Title level={4}>用户管理</Title><p>待实现</p></div>;
      case 'assets':
        return <div className="p-6"><Title level={4}>资源管理</Title><p>待实现</p></div>;
      default:
        return <AdminDashboard />;
    }
  };

  return (
    <Layout className="min-h-screen">
      <Sider width={250} className="bg-white">
        <div className="p-4">
          <Title level={4} className="!mb-0">NeuraVault 管理后台</Title>
        </div>
        <Menu
          mode="vertical"
          items={menuItems}
          selectedKeys={[selectedKey]}
          onClick={({ key }) => setSelectedKey(key)}
          className="border-r-0"
        />
      </Sider>
      <Layout>
        <Header className="bg-white px-6 flex items-center justify-between shadow-sm">
          <Title level={5} className="!mb-0">管理员控制台</Title>
          <div className="flex items-center gap-2">
            <UserOutlined />
            <span>Admin</span>
          </div>
        </Header>
        <Content className="p-6 bg-gray-50">
          {renderContent()}
        </Content>
      </Layout>
    </Layout>
  );
}
