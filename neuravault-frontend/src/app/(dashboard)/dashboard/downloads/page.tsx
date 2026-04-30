'use client';

import { useEffect, useState } from 'react';
import { Card, Table, Typography, Tag, Space, Image, Empty } from 'antd';
import { DownloadOutlined } from '@ant-design/icons';
import { transactionService } from '@/services';
import type { Transaction } from '@/types';

const { Title, Text } = Typography;

export default function DownloadsPage() {
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadTransactions();
  }, []);

  const loadTransactions = async () => {
    try {
      const response = await transactionService.getTransactions({ type: 'spend' });
      setTransactions(response.data || []);
    } catch (error: any) {
      console.error('Failed to load transactions:', error);
    } finally {
      setLoading(false);
    }
  };

  const getTypeText = (type: string) => {
    const texts: Record<string, string> = {
      spend: '支出',
      earn: '收入',
      withdraw: '提现',
      deposit: '充值',
      refund: '退款',
    };
    return texts[type] || type;
  };

  const getTypeColor = (type: string) => {
    const colors: Record<string, string> = {
      spend: 'orange',
      earn: 'green',
      withdraw: 'red',
      deposit: 'blue',
      refund: 'purple',
    };
    return colors[type] || 'default';
  };

  const columns = [
    {
      title: '类型',
      dataIndex: 'type',
      key: 'type',
      render: (type: string) => (
        <Tag color={getTypeColor(type)}>{getTypeText(type)}</Tag>
      ),
    },
    {
      title: '金额',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number) => (
        <Text className={amount > 0 ? 'text-green-600' : 'text-red-600'}>
          {amount > 0 ? '+' : ''}{amount} 积分
        </Text>
      ),
    },
    {
      title: '余额变化',
      key: 'balance_change',
      render: (_: any, record: Transaction) => (
        <Text type="secondary">
          {record.balance_before} → {record.balance_after}
        </Text>
      ),
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: '时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => new Date(date).toLocaleString('zh-CN'),
    },
  ];

  return (
    <div className="p-6">
      <Title level={4}>下载记录</Title>

      <Card>
        {transactions.length > 0 ? (
          <Table
            columns={columns}
            dataSource={transactions}
            rowKey="id"
            loading={loading}
            pagination={{ pageSize: 20 }}
          />
        ) : (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description="暂无下载记录"
          />
        )}
      </Card>
    </div>
  );
}
