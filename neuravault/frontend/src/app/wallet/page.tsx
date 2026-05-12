'use client';

import React, { useState, useEffect } from 'react';
import { Card, Row, Col, Button, Table, Typography, Tabs, Statistic, Tag, Space, Badge } from 'antd';
import {
  WalletOutlined,
  ArrowUpOutlined,
  ArrowDownOutlined,
  HistoryOutlined,
  CreditCardOutlined,
} from '@ant-design/icons';
import { api } from '@/lib/api';
import { useRouter } from 'next/navigation';

const { Title, Text } = Typography;

const brandColor = '#1890ff';
const brandGold = '#faad14';

interface Transaction {
  id: number;
  type: 'spend' | 'earn' | 'deposit';
  amount: number;
  balance_before: number;
  balance_after: number;
  description: string;
  status: string;
  created_at: string;
}

interface PaymentHistory {
  id: number;
  order_id: string;
  amount: number;
  credits_amount: number;
  status: string;
  created_at: string;
}

export default function WalletPage() {
  const router = useRouter();
  const [balance, setBalance] = useState(0);
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [payments, setPayments] = useState<PaymentHistory[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    loadWalletData();
  }, []);

  const loadWalletData = async () => {
    try {
      setLoading(true);
      
      // 获取用户信息（包含余额）
      const profileRes = await api.get('/users/profile');
      setBalance(profileRes.data?.credit_balance || 0);
      
      // TODO: 获取交易历史和支付历史
      // setTransactions(profileRes.data?.transactions || []);
      // const paymentsRes = await api.get('/payments/history');
      // setPayments(paymentsRes.data?.transactions || []);
    } catch (error: any) {
      console.error('加载钱包数据失败:', error);
    } finally {
      setLoading(false);
    }
  };

  const columns = [
    {
      title: '类型',
      dataIndex: 'type',
      key: 'type',
      render: (type: string) => {
        const config = {
          spend: { text: '支出', color: 'red' },
          earn: { text: '收入', color: 'green' },
          deposit: { text: '充值', color: 'blue' },
        };
        const item = config[type as keyof typeof config];
        return <Tag color={item.color}>{item.text}</Tag>;
      },
    },
    {
      title: '金额',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number, record: Transaction) => (
        <Text strong style={{ color: record.type === 'spend' ? '#ff4d4f' : '#52c41a' }}>
          {record.type === 'spend' ? '-' : '+'}{amount}
        </Text>
      ),
    },
    {
      title: '余额',
      dataIndex: 'balance_after',
      key: 'balance_after',
      render: (val: number) => `${val} 积分`,
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: '时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (val: string) => new Date(val).toLocaleString('zh-CN'),
    },
  ];

  return (
    <div style={{ maxWidth: 1200, margin: '0 auto', padding: '24px' }}>
      <Title level={2} style={{ marginBottom: 24 }}>
        <WalletOutlined /> 我的钱包
      </Title>

      {/* 余额卡片 */}
      <Row gutter={24} style={{ marginBottom: 24 }}>
        <Col xs={24} md={8}>
          <Card>
            <Statistic
              title="当前余额"
              value={balance}
              suffix="积分"
              prefix={<WalletOutlined style={{ color: brandColor }} />}
              valueStyle={{ color: brandColor, fontSize: 32 }}
            />
          </Card>
        </Col>
        
        <Col xs={24} md={8}>
          <Card>
            <Statistic
              title="累计收入"
              value={0}
              suffix="积分"
              prefix={<ArrowUpOutlined style={{ color: '#52c41a' }} />}
              valueStyle={{ color: '#52c41a', fontSize: 32 }}
            />
          </Card>
        </Col>
        
        <Col xs={24} md={8}>
          <Card>
            <Statistic
              title="累计消费"
              value={0}
              suffix="积分"
              prefix={<ArrowDownOutlined style={{ color: '#ff4d4f' }} />}
              valueStyle={{ color: '#ff4d4f', fontSize: 32 }}
            />
          </Card>
        </Col>
      </Row>

      {/* 快捷操作 */}
      <Card style={{ marginBottom: 24 }}>
        <Row gutter={24}>
          <Col xs={24} md={8}>
            <Button
              type="primary"
              size="large"
              block
              icon={<CreditCardOutlined />}
              style={{ backgroundColor: brandColor, borderColor: brandColor }}
              onClick={() => router.push('/topup')}
            >
              充值积分
            </Button>
          </Col>
          <Col xs={24} md={8}>
            <Button
              size="large"
              block
              icon={<HistoryOutlined />}
              style={{ borderColor: brandColor, color: brandColor }}
              onClick={() => router.push('/assets')}
            >
              浏览资源
            </Button>
          </Col>
          <Col xs={24} md={8}>
            <Button
              size="large"
              block
              style={{ borderColor: brandColor, color: brandColor }}
              onClick={() => router.push('/creator-center')}
            >
              创作者中心
            </Button>
          </Col>
        </Row>
      </Card>

      {/* 选项卡 */}
      <Tabs
        items={[
          {
            key: 'transactions',
            label: '积分明细',
            children: (
              <Table
                columns={columns}
                dataSource={transactions}
                pagination={{ pageSize: 10 }}
                loading={loading}
                rowKey="id"
              />
            ),
          },
          {
            key: 'payments',
            label: '充值记录',
            children: (
              <Table
                dataSource={payments}
                pagination={{ pageSize: 10 }}
                loading={loading}
                rowKey="id"
              />
            ),
          },
        ]}
      />
    </div>
  );
}
