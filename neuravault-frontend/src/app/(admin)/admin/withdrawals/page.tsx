'use client';

import { useEffect, useState } from 'react';
import { Card, Table, Typography, Tag, Button, Space, Modal, Form, Input, message, Descriptions } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons';

const { Title } = Typography;
const { TextArea } = Input;

interface Withdrawal {
  id: number;
  user?: {
    username: string;
    email: string;
  };
  amount: number;
  fee: number;
  actual_amount: number;
  payment_method: string;
  account_info: any;
  status: string;
  created_at: string;
  processed_at?: string;
  reject_reason?: string;
}

export default function WithdrawalManagementPage() {
  const [withdrawals, setWithdrawals] = useState<Withdrawal[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedWithdrawal, setSelectedWithdrawal] = useState<Withdrawal | null>(null);
  const [approveModalVisible, setApproveModalVisible] = useState(false);
  const [rejectModalVisible, setRejectModalVisible] = useState(false);
  const [form] = Form.useForm();

  useEffect(() => {
    loadWithdrawals();
  }, []);

  const loadWithdrawals = async () => {
    try {
      // TODO: 调用提现列表 API
      // const response = await apiClient.get('/admin/withdrawals?status=pending');
      // setWithdrawals(response.data.data.withdrawals || []);
      
      // Mock data
      setWithdrawals([
        {
          id: 1,
          user: { username: 'user123', email: 'user@example.com' },
          amount: 1000,
          fee: 100,
          actual_amount: 900,
          payment_method: 'alipay',
          account_info: { alipay_account: 'test@example.com', alipay_name: '张三' },
          status: 'pending',
          created_at: new Date().toISOString(),
        },
        {
          id: 2,
          user: { username: 'creator456', email: 'creator@example.com' },
          amount: 5000,
          fee: 500,
          actual_amount: 4500,
          payment_method: 'bank_transfer',
          account_info: { bank_name: '工商银行', account_number: '6222****1234', account_name: '李四' },
          status: 'pending',
          created_at: new Date().toISOString(),
        },
      ]);
    } catch (error: any) {
      console.error('Failed to load withdrawals:', error);
      message.error('加载提现列表失败');
    } finally {
      setLoading(false);
    }
  };

  const handleApprove = async () => {
    if (!selectedWithdrawal) return;

    try {
      // TODO: 调用审核通过 API
      // await apiClient.post(`/admin/withdrawals/${selectedWithdrawal.id}/approve`);
      
      message.success('提现申请已批准');
      setApproveModalVisible(false);
      loadWithdrawals();
    } catch (error: any) {
      console.error('Approve failed:', error);
      message.error('批准失败');
    }
  };

  const handleReject = async (values: any) => {
    if (!selectedWithdrawal) return;

    try {
      // TODO: 调用审核拒绝 API
      // await apiClient.post(`/admin/withdrawals/${selectedWithdrawal.id}/reject`, { reason: values.reason });
      
      message.success('已拒绝提现申请');
      setRejectModalVisible(false);
      form.resetFields();
      loadWithdrawals();
    } catch (error: any) {
      console.error('Reject failed:', error);
      message.error('拒绝失败');
    }
  };

  const showApproveModal = (withdrawal: Withdrawal) => {
    setSelectedWithdrawal(withdrawal);
    setApproveModalVisible(true);
  };

  const showRejectModal = (withdrawal: Withdrawal) => {
    setSelectedWithdrawal(withdrawal);
    setRejectModalVisible(true);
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

  const getPaymentMethodText = (method: string) => {
    const texts: Record<string, string> = {
      alipay: '支付宝',
      wechat: '微信',
      bank_transfer: '银行转账',
      stripe: 'Stripe',
    };
    return texts[method] || method;
  };

  const columns = [
    {
      title: '用户',
      dataIndex: ['user', 'username'],
      key: 'user',
      render: (username: string, record: Withdrawal) => (
        <div>
          <div>{username}</div>
          <div className="text-xs text-gray-500">{record.user?.email}</div>
        </div>
      ),
    },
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
      render: (amount: number) => <span className="font-bold text-green-600">¥{amount.toFixed(2)}</span>,
    },
    {
      title: '提现方式',
      dataIndex: 'payment_method',
      key: 'payment_method',
      render: (method: string, record: Withdrawal) => (
        <div>
          <div>{getPaymentMethodText(method)}</div>
          {record.account_info?.alipay_account && (
            <div className="text-xs text-gray-500">{record.account_info.alipay_account}</div>
          )}
        </div>
      ),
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
      title: '操作',
      key: 'action',
      render: (_: any, record: Withdrawal) => {
        if (record.status !== 'pending') {
          return <Tag color={getStatusColor(record.status)}>{getStatusText(record.status)}</Tag>;
        }
        return (
          <Space>
            <Button
              type="primary"
              icon={<CheckCircleOutlined />}
              onClick={() => showApproveModal(record)}
            >
              批准
            </Button>
            <Button
              danger
              icon={<CloseCircleOutlined />}
              onClick={() => showRejectModal(record)}
            >
              拒绝
            </Button>
          </Space>
        );
      },
    },
  ];

  return (
    <div>
      <Title level={4} className="mb-6">提现管理</Title>

      <Card>
        <Table
          columns={columns}
          dataSource={withdrawals}
          rowKey="id"
          loading={loading}
          pagination={{ pageSize: 10 }}
        />
      </Card>

      {/* 批准 Modal */}
      <Modal
        title="批准确认"
        open={approveModalVisible}
        onCancel={() => setApproveModalVisible(false)}
        onOk={handleApprove}
      >
        {selectedWithdrawal && (
          <div>
            <p>确认批准以下提现申请？</p>
            <Descriptions column={1} size="small" className="mt-4">
              <Descriptions.Item label="用户">{selectedWithdrawal.user?.username}</Descriptions.Item>
              <Descriptions.Item label="提现金额">¥{selectedWithdrawal.amount.toFixed(2)}</Descriptions.Item>
              <Descriptions.Item label="实际到账">¥{selectedWithdrawal.actual_amount.toFixed(2)}</Descriptions.Item>
              <Descriptions.Item label="提现方式">{getPaymentMethodText(selectedWithdrawal.payment_method)}</Descriptions.Item>
            </Descriptions>
          </div>
        )}
      </Modal>

      {/* 拒绝 Modal */}
      <Modal
        title="拒绝原因"
        open={rejectModalVisible}
        onCancel={() => {
          setRejectModalVisible(false);
          form.resetFields();
        }}
        onOk={() => form.submit()}
      >
        <Form form={form} layout="vertical" onFinish={handleReject}>
          <Form.Item
            label="拒绝原因"
            name="reason"
            rules={[{ required: true, message: '请输入拒绝原因' }]}
          >
            <TextArea
              rows={4}
              placeholder="请详细说明拒绝原因"
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
