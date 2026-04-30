'use client';

import { useState, useEffect } from 'react';
import { Card, Row, Col, Statistic, Typography, Table, Tag, Button, Space } from 'antd';
import {
  ShoppingOutlined,
  UserOutlined,
  WalletOutlined,
  AuditOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
} from '@ant-design/icons';

const { Title } = Typography;

export default function AdminDashboardPage() {
  const [stats, setStats] = useState({
    total_users: 0,
    total_assets: 0,
    pending_reviews: 0,
    pending_withdrawals: 0,
  });

  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadDashboard();
  }, []);

  const loadDashboard = async () => {
    try {
      // TODO: 调用管理后台 dashboard API
      // const response = await apiClient.get('/admin/dashboard');
      // setStats(response.data.data);
      
      // Mock data
      setStats({
        total_users: 156,
        total_assets: 423,
        pending_reviews: 12,
        pending_withdrawals: 5,
      });
    } catch (error: any) {
      console.error('Failed to load dashboard:', error);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <Title level={4} className="mb-6">仪表盘概览</Title>

      <Row gutter={16} className="mb-6">
        <Col span={6}>
          <Card>
            <Statistic
              title="总用户数"
              value={stats.total_users}
              prefix={<UserOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="总资源数"
              value={stats.total_assets}
              prefix={<ShoppingOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="待审核资源"
              value={stats.pending_reviews}
              prefix={<AuditOutlined />}
              valueStyle={{ color: '#faad14' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="待处理提现"
              value={stats.pending_withdrawals}
              prefix={<WalletOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
      </Row>

      {/* 最近的审核申请 */}
      <Card title="最近审核申请" className="mb-6">
        <Table
          columns={[
            {
              title: '资源名称',
              dataIndex: 'title',
              key: 'title',
              render: (text: string) => text || '未命名资源',
            },
            {
              title: '创作者',
              dataIndex: ['creator', 'username'],
              key: 'creator',
            },
            {
              title: '类型',
              dataIndex: 'asset_type',
              key: 'asset_type',
              render: (type: string) => {
                const types: Record<string, string> = {
                  image: '图片',
                  video: '视频',
                  audio: '音频',
                  '3d': '3D 模型',
                  prompt: '提示词',
                };
                return types[type] || type;
              },
            },
            {
              title: '状态',
              dataIndex: 'status',
              key: 'status',
              render: (status: string) => {
                const colors: Record<string, string> = {
                  pending: 'orange',
                  approved: 'green',
                  rejected: 'red',
                };
                return <Tag color={colors[status as string] || ''}>{status}</Tag>;
              },
            },
            {
              title: '创建时间',
              dataIndex: 'created_at',
              key: 'created_at',
              render: (date: string) => new Date(date).toLocaleString('zh-CN'),
            },
            {
              title: '操作',
              key: 'action',
              render: () => (
                <Space>
                  <Button type="primary" size="small" icon={<CheckCircleOutlined />}>
                    通过
                  </Button>
                  <Button danger size="small" icon={<CloseCircleOutlined />}>
                    拒绝
                  </Button>
                </Space>
              ),
            },
          ]}
          dataSource={[]}
          rowKey="id"
          loading={loading}
          pagination={false}
          locale={{ emptyText: '暂无审核申请' }}
        />
      </Card>

      {/* 最近的提现申请 */}
      <Card title="最近提现申请">
        <Table
          columns={[
            {
              title: '用户',
              dataIndex: ['user', 'username'],
              key: 'user',
            },
            {
              title: '提现金额',
              dataIndex: 'amount',
              key: 'amount',
              render: (amount: number) => `¥${amount.toFixed(2)}`,
            },
            {
              title: '实际到账',
              dataIndex: 'actual_amount',
              key: 'actual_amount',
              render: (amount: number) => `¥${amount.toFixed(2)}`,
            },
            {
              title: '提现方式',
              dataIndex: 'payment_method',
              key: 'payment_method',
              render: (method: string) => {
                const methods: Record<string, string> = {
                  alipay: '支付宝',
                  wechat: '微信',
                  bank_transfer: '银行转账',
                  stripe: 'Stripe',
                };
                return methods[method] || method;
              },
            },
            {
              title: '状态',
              dataIndex: 'status',
              key: 'status',
              render: (status: string) => {
                const colors: Record<string, string> = {
                  pending: 'orange',
                  approved: 'green',
                  rejected: 'red',
                  processing: 'blue',
                  completed: 'green',
                };
                return <Tag color={colors[status as string] || ''}>{status}</Tag>;
              },
            },
            {
              title: '申请时间',
              dataIndex: 'created_at',
              key: 'created_at',
              render: (date: string) => new Date(date).toLocaleString('zh-CN'),
            },
          ]}
          dataSource={[]}
          rowKey="id"
          loading={loading}
          pagination={false}
          locale={{ emptyText: '暂无提现申请' }}
        />
      </Card>
    </div>
  );
}
