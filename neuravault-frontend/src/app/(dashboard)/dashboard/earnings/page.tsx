'use client';

import { useEffect, useState } from 'react';
import { Card, Table, Typography, Button, Modal, Form, Input, Select, message, Descriptions, Tag, Space, Popconfirm } from 'antd';
import { WalletOutlined, PlusOutlined } from '@ant-design/icons';
import { transactionService } from '@/services';
import type { Withdrawal } from '@/types';

const { Title, Text } = Typography;
const { TextArea } = Input;

export default function EarningsPage() {
  const [earnings, setEarnings] = useState({
    total_earned: 0,
    credit_balance: 0,
    creator_level: 1,
  });
  const [withdrawals, setWithdrawals] = useState<Withdrawal[]>([]);
  const [loading, setLoading] = useState(true);
  const [withdrawModalVisible, setWithdrawModalVisible] = useState(false);
  const [form] = Form.useForm();

  useEffect(() => {
    loadEarnings();
    loadWithdrawals();
  }, []);

  const loadEarnings = async () => {
    try {
      const response = await transactionService.getEarnings();
      setEarnings(response.data);
    } catch (error: any) {
      console.error('Failed to load earnings:', error);
      message.error('加载收益信息失败');
    } finally {
      setLoading(false);
    }
  };

  const loadWithdrawals = async () => {
    try {
      const response = await transactionService.getWithdrawals();
      setWithdrawals(response.data.withdrawals || []);
    } catch (error: any) {
      console.error('Failed to load withdrawals:', error);
    }
  };

  const handleWithdraw = async (values: any) => {
    try {
      await transactionService.withdraw({
        amount: parseFloat(values.amount),
        payment_method: values.payment_method,
        account_info: JSON.stringify({
          alipay_account: values.alipay_account,
          alipay_name: values.alipay_name,
        }),
      });
      
      message.success('提现申请已提交');
      setWithdrawModalVisible(false);
      form.resetFields();
      loadWithdrawals();
      loadEarnings();
    } catch (error: any) {
      console.error('Withdraw failed:', error);
      message.error(error.response?.data?.message || '提现失败');
    }
  };

  const getStatusColor = (status: string) => {
    const colors: Record<string, string> = {
      pending: 'orange',
      approved: 'green',
      rejected: 'red',
      processing: 'blue',
      completed: 'green',
    };
    return colors[status] || 'default';
  };

  const getStatusText = (status: string) => {
    const texts: Record<string, string> = {
      pending: '待审核',
      approved: '已通过',
      rejected: '已拒绝',
      processing: '处理中',
      completed: '已完成',
    };
    return texts[status] || status;
  };

  const columns = [
    {
      title: '提现金额',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number) => `¥${amount.toFixed(2)}`,
    },
    {
      title: '手续费',
      dataIndex: 'fee',
      key: 'fee',
      render: (fee: number) => `¥${fee.toFixed(2)}`,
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
        const texts: Record<string, string> = {
          alipay: '支付宝',
          wechat: '微信',
          bank_transfer: '银行转账',
          stripe: 'Stripe',
        };
        return texts[method] || method;
      },
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => <Tag color={getStatusColor(status)}>{getStatusText(status)}</Tag>,
    },
    {
      title: '申请时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => new Date(date).toLocaleString('zh-CN'),
    },
    {
      title: '审核时间',
      dataIndex: 'processed_at',
      key: 'processed_at',
      render: (date: string | null) => date ? new Date(date).toLocaleString('zh-CN') : '-',
    },
    {
      title: '备注',
      dataIndex: 'reject_reason',
      key: 'reject_reason',
      render: (reason: string, record: Withdrawal) => {
        if (record.status === 'rejected') {
          return <Text type="danger">{reason}</Text>;
        }
        return '-';
      },
    },
  ];

  const availableAmount = earnings.total_earned;

  return (
    <div className="p-6">
      <div className="flex justify-between items-center mb-6">
        <Title level={4}>收益管理</Title>
        <Button 
          type="primary" 
          icon={<PlusOutlined />}
          onClick={() => setWithdrawModalVisible(true)}
          disabled={availableAmount <= 0}
        >
          申请提现
        </Button>
      </div>

      {/* 收益概览 */}
      <Card className="mb-6">
        <Descriptions title="收益概览" bordered column={3}>
          <Descriptions.Item label="累计收益">
            <Text className="text-2xl font-bold text-green-600">
              ¥{earnings.total_earned.toFixed(2)}
            </Text>
          </Descriptions.Item>
          <Descriptions.Item label="可提现金额">
            <Text className="text-2xl font-bold text-blue-600">
              ¥{availableAmount.toFixed(2)}
            </Text>
          </Descriptions.Item>
          <Descriptions.Item label="积分余额">
            <Text className="text-2xl font-bold">
              {earnings.credit_balance}
            </Text>
          </Descriptions.Item>
          <Descriptions.Item label="创作者等级">
            Lv.{earnings.creator_level}
          </Descriptions.Item>
          <Descriptions.Item label="分成比例">
            {{
              1: '50%',
              2: '50%',
              3: '60%',
              4: '70%',
              5: '80%',
            }[earnings.creator_level] || '50%'}
          </Descriptions.Item>
          <Descriptions.Item label="提现手续费">
            10%
          </Descriptions.Item>
        </Descriptions>
      </Card>

      {/* 提现记录 */}
      <Card title="提现记录">
        <Table
          columns={columns}
          dataSource={withdrawals}
          rowKey="id"
          loading={loading}
          pagination={{ pageSize: 10 }}
        />
      </Card>

      {/* 提现 Modal */}
      <Modal
        title="申请提现"
        open={withdrawModalVisible}
        onCancel={() => {
          setWithdrawModalVisible(false);
          form.resetFields();
        }}
        onOk={() => form.submit()}
        destroyOnClose
      >
        <Form form={form} layout="vertical" onFinish={handleWithdraw}>
          <Form.Item
            label="提现金额"
            name="amount"
            rules={[
              { required: true, message: '请输入提现金额' },
              { type: 'number', min: 10, message: '最低提现金额为 ¥10' },
              { 
                validator: (_, value) => {
                  if (value && value > availableAmount) {
                    return Promise.reject('提现金额不能超过可提现金额');
                  }
                  return Promise.resolve();
                }
              },
            ]}
            extra={`可提现金额：¥${availableAmount.toFixed(2)}`}
          >
            <Input type="number" prefix="¥" placeholder="请输入提现金额" />
          </Form.Item>

          <Form.Item
            label="提现方式"
            name="payment_method"
            rules={[{ required: true, message: '请选择提现方式' }]}
          >
            <Select placeholder="请选择提现方式">
              <Select.Option value="alipay">支付宝</Select.Option>
              <Select.Option value="wechat">微信</Select.Option>
              <Select.Option value="bank_transfer">银行转账</Select.Option>
              <Select.Option value="stripe">Stripe</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="支付宝账号"
            name="alipay_account"
            rules={[{ required: true, message: '请输入支付宝账号' }]}
          >
            <Input placeholder="请输入支付宝账号" />
          </Form.Item>

          <Form.Item
            label="真实姓名"
            name="alipay_name"
            rules={[{ required: true, message: '请输入真实姓名' }]}
          >
            <Input placeholder="请输入真实姓名" />
          </Form.Item>

          <Form.Item label="手续费说明">
            <Text type="secondary" className="text-sm">
              提现手续费为提现金额的 10%，实际到账金额 = 提现金额 × 0.9
            </Text>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
