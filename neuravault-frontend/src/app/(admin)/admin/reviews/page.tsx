'use client';

import { useEffect, useState } from 'react';
import { Card, Table, Typography, Tag, Button, Space, Modal, Form, Input, message, Image, Drawer } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined, EyeOutlined } from '@ant-design/icons';

const { Title, Text } = Typography;
const { TextArea } = Input;

interface Asset {
  id: number;
  title: string;
  asset_type: string;
  file_url: string;
  thumbnail_url?: string;
  status: string;
  creator?: {
    username: string;
  };
  created_at: string;
}

export default function ReviewManagementPage() {
  const [reviews, setReviews] = useState<Asset[]>([]);
  const [loading, setLoading] = useState(true);
  const [reviewModalVisible, setReviewModalVisible] = useState(false);
  const [selectedAsset, setSelectedAsset] = useState<Asset | null>(null);
  const [form] = Form.useForm();

  useEffect(() => {
    loadPendingReviews();
  }, []);

  const loadPendingReviews = async () => {
    try {
      // TODO: 调用审核 API
      // const response = await apiClient.get('/admin/reviews/pending');
      // setReviews(response.data.data.assets || []);
      
      // Mock data
      setReviews([
        {
          id: 1,
          title: '精美的 AI 生成风景图片',
          asset_type: 'image',
          file_url: 'https://picsum.photos/400/300',
          thumbnail_url: 'https://picsum.photos/400/300',
          status: 'pending',
          creator: { username: 'creator1' },
          created_at: new Date().toISOString(),
        },
        {
          id: 2,
          title: '3D 游戏角色模型',
          asset_type: '3d',
          file_url: '',
          status: 'pending',
          creator: { username: 'creator2' },
          created_at: new Date().toISOString(),
        },
      ]);
    } catch (error: any) {
      console.error('Failed to load reviews:', error);
      message.error('加载审核列表失败');
    } finally {
      setLoading(false);
    }
  };

  const handleApprove = async (assetId: number) => {
    try {
      // TODO: 调用审核通过 API
      // await apiClient.post(`/admin/reviews/${assetId}/approve`, { reason: '审核通过' });
      
      message.success('审核通过');
      loadPendingReviews();
    } catch (error: any) {
      console.error('Approve failed:', error);
      message.error('审核失败');
    }
  };

  const handleReject = async (assetId: number, reason: string) => {
    try {
      // TODO: 调用审核拒绝 API
      // await apiClient.post(`/admin/reviews/${assetId}/reject`, { reason });
      
      message.success('已拒绝');
      setReviewModalVisible(false);
      loadPendingReviews();
    } catch (error: any) {
      console.error('Reject failed:', error);
      message.error('拒绝失败');
    }
  };

  const showRejectModal = (asset: Asset) => {
    setSelectedAsset(asset);
    setReviewModalVisible(true);
  };

  const getTypeText = (type: string) => {
    const texts: Record<string, string> = {
      image: '图片',
      video: '视频',
      audio: '音频',
      '3d': '3D 模型',
      prompt: '提示词',
    };
    return texts[type] || type;
  };

  const columns = [
    {
      title: '资源名称',
      dataIndex: 'title',
      key: 'title',
      render: (text: string, record: Asset) => (
        <Space>
          {record.asset_type === 'image' && record.thumbnail_url && (
            <Image
              src={record.thumbnail_url}
              width={50}
              height={50}
              className="object-cover rounded"
            />
          )}
          <Text>{text}</Text>
        </Space>
      ),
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
      render: (type: string) => <Tag>{getTypeText(type)}</Tag>,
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
        return <Tag color={colors[status as string]}>{status}</Tag>;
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
      render: (_: any, record: Asset) => (
        <Space>
          <Button
            type="link"
            icon={<EyeOutlined />}
            onClick={() => {
              setSelectedAsset(record);
              // TODO: 打开详情预览
            }}
          >
            查看
          </Button>
          <Button
            type="primary"
            icon={<CheckCircleOutlined />}
            onClick={() => handleApprove(record.id)}
          >
            通过
          </Button>
          <Button
            danger
            icon={<CloseCircleOutlined />}
            onClick={() => showRejectModal(record)}
          >
            拒绝
          </Button>
        </Space>
      ),
    },
  ];

  const handleRejectSubmit = (values: any) => {
    if (selectedAsset) {
      handleReject(selectedAsset.id, values.reason);
    }
  };

  return (
    <div>
      <Title level={4} className="mb-6">审核管理</Title>

      <Card>
        <Table
          columns={columns}
          dataSource={reviews}
          rowKey="id"
          loading={loading}
          pagination={{ pageSize: 10 }}
        />
      </Card>

      {/* 拒绝 Modal */}
      <Modal
        title="拒绝原因"
        open={reviewModalVisible}
        onCancel={() => {
          setReviewModalVisible(false);
          form.resetFields();
        }}
        onOk={() => form.submit()}
      >
        <Form form={form} layout="vertical" onFinish={handleRejectSubmit}>
          <Form.Item
            label="拒绝原因"
            name="reason"
            rules={[{ required: true, message: '请输入拒绝原因' }]}
          >
            <TextArea
              rows={4}
              placeholder="请详细说明拒绝原因，以便创作者改进"
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
