'use client';

import { Card, Row, Col, Statistic, Typography, Button, Menu } from 'antd';
import {
  WalletOutlined,
  ShoppingOutlined,
  UploadOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useUserStore, useCreditStore } from '@/stores';

const { Title } = Typography;

export default function DashboardPage() {
  const { user } = useUserStore();
  const { balance, totalEarned } = useCreditStore();

  const menuItems = [
    { key: 'overview', label: '概览', icon: <UserOutlined /> },
    { key: 'assets', label: '我的资源', icon: <ShoppingOutlined /> },
    { key: 'downloads', label: '下载记录', icon: <WalletOutlined /> },
    { key: 'earnings', label: '收益管理', icon: <WalletOutlined /> },
    { key: 'settings', label: '账户设置', icon: <UserOutlined /> },
  ];

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 py-4">
          <div className="flex justify-between items-center">
            <Title level={4} className="!mb-0">NeuraVault 创作者中心</Title>
            <div className="flex items-center gap-4">
              <span className="text-gray-600">{user?.username}</span>
              <Button type="primary" icon={<UploadOutlined />}>
                上传资源
              </Button>
            </div>
          </div>
        </div>
      </div>

      <div className="max-w-7xl mx-auto px-4 py-8">
        <Row gutter={16}>
          {/* Sidebar */}
          <Col span={6}>
            <Card>
              <Menu mode="vertical" items={menuItems} defaultSelectedKeys={['overview']} />
            </Card>
          </Col>

          {/* Main Content */}
          <Col span={18}>
            <Row gutter={16} className="mb-6">
              <Col span={8}>
                <Card>
                  <Statistic
                    title="积分余额"
                    value={user?.credit_balance || 0}
                    prefix="¥"
                    valueStyle={{ color: '#1890ff' }}
                  />
                </Card>
              </Col>
              <Col span={8}>
                <Card>
                  <Statistic
                    title="累计收益"
                    value={user?.total_earned || 0}
                    prefix="¥"
                    valueStyle={{ color: '#52c41a' }}
                  />
                </Card>
              </Col>
              <Col span={8}>
                <Card>
                  <Statistic
                    title="下载量"
                    value={user?.total_downloaded || 0}
                    valueStyle={{ color: '#722ed1' }}
                  />
                </Card>
              </Col>
            </Row>

            <Card title="最近活动">
              <p className="text-gray-500 text-center py-8">
                暂无活动记录
              </p>
            </Card>
          </Col>
        </Row>
      </div>
    </div>
  );
}
