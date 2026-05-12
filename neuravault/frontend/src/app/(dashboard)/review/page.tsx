'use client'

import { useState, useEffect } from 'react'
import { Table, Button, Typography, Tag, Space, Modal, Form, Input, message, Avatar } from 'antd'
import { CheckOutlined, CloseOutlined, EyeOutlined } from '@ant-design/icons'
import api from '@/services/api'

const { Text } = Typography

interface Asset {
  id: number
  title: string
  asset_type: string
  price_credits: number
  status: string
  created_at: string
  creator: {
    id: number
    username: string
  }
}

export default function ReviewAssetsPage() {
  const [assets, setAssets] = useState<Asset[]>([])
  const [loading, setLoading] = useState(false)
  const [previewVisible, setPreviewVisible] = useState(false)
  const [currentAsset, setCurrentAsset] = useState<Asset | null>(null)
  const [rejectModal, setRejectModal] = useState(false)
  const [rejectReason, setRejectReason] = useState('')
  const [form] = Form.useForm()

  const fetchPendingAssets = async () => {
    setLoading(true)
    try {
      const response = await api.get('/review/pending')
      if (response.data.code === 'OK') {
        setAssets(response.data.data.list)
      }
    } catch (error) {
      message.error('获取待审核列表失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchPendingAssets()
  }, [])

  const handleApprove = async (id: number) => {
    try {
      await api.post(`/review/${id}/approve`)
      message.success('审核通过')
      fetchPendingAssets()
    } catch (error) {
      message.error('审核失败')
    }
  }

  const handleReject = async () => {
    if (!currentAsset) return
    
    try {
      await api.post(`/review/${currentAsset.id}/reject`, {
        reason: rejectReason,
      })
      message.success('已拒绝')
      setRejectModal(false)
      setRejectReason('')
      fetchPendingAssets()
    } catch (error) {
      message.error('操作失败')
    }
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '资源信息',
      key: 'asset',
      render: (_: any, record: Asset) => (
        <div>
          <Text strong>{record.title}</Text>
          <br />
          <Tag color="blue">{record.asset_type}</Tag>
          <Tag color="green">{record.price_credits} 积分</Tag>
        </div>
      ),
    },
    {
      title: '创作者',
      key: 'creator',
      render: (_: any, record: Asset) => (
        <div className="flex items-center gap-2">
          <Avatar size="small">{record.creator?.username?.[0]?.toUpperCase()}</Avatar>
          <Text>{record.creator?.username}</Text>
        </div>
      ),
    },
    {
      title: '上传时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => new Date(date).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      width: 200,
      render: (_: any, record: Asset) => (
        <Space>
          <Button
            icon={<EyeOutlined />}
            size="small"
            onClick={() => {
              setCurrentAsset(record)
              setPreviewVisible(true)
            }}
          >
            预览
          </Button>
          <Button
            type="primary"
            icon={<CheckOutlined />}
            size="small"
            onClick={() => handleApprove(record.id)}
          >
            通过
          </Button>
          <Button
            danger
            icon={<CloseOutlined />}
            size="small"
            onClick={() => {
              setCurrentAsset(record)
              setRejectModal(true)
            }}
          >
            拒绝
          </Button>
        </Space>
      ),
    },
  ]

  return (
    <div className="p-6">
      <div className="mb-6">
        <h1 className="text-2xl font-bold">资源审核</h1>
        <Text type="secondary">审核用户提交的 AI 数字资源</Text>
      </div>

      <Table
        columns={columns}
        dataSource={assets}
        loading={loading}
        rowKey="id"
        pagination={{
          pageSize: 20,
          showTotal: (total) => `共 ${total} 条`,
        }}
      />

      {/* 预览弹窗 */}
      <Modal
        title={currentAsset?.title}
        open={previewVisible}
        onCancel={() => setPreviewVisible(false)}
        footer={[
          <Button
            key="approve"
            type="primary"
            icon={<CheckOutlined />}
            onClick={() => {
              if (currentAsset) handleApprove(currentAsset.id)
              setPreviewVisible(false)
            }}
          >
            通过审核
          </Button>,
          <Button
            key="reject"
            danger
            icon={<CloseOutlined />}
            onClick={() => {
              setPreviewVisible(false)
              setRejectModal(true)
            }}
          >
            拒绝
          </Button>,
        ]}
      >
        {currentAsset && (
          <div className="space-y-4">
            <div className="bg-gray-100 h-64 flex items-center justify-center rounded">
              <Text type="secondary">资源预览 (根据类型动态渲染)</Text>
            </div>
            <div>
              <Text strong>创作者：</Text>
              <Tag color="blue">{currentAsset.creator?.username}</Tag>
            </div>
            <div>
              <Text strong>价格：</Text>
              <Tag color="green">{currentAsset.price_credits} 积分</Tag>
            </div>
            <div>
              <Text strong>上传时间：</Text>
              <Text>{new Date(currentAsset.created_at).toLocaleString('zh-CN')}</Text>
            </div>
          </div>
        )}
      </Modal>

      {/* 拒绝原因弹窗 */}
      <Modal
        title="拒绝原因"
        open={rejectModal}
        onOk={handleReject}
        onCancel={() => {
          setRejectModal(false)
          setRejectReason('')
        }}
        okText="确认"
        cancelText="取消"
      >
        <Form form={form} layout="vertical">
          <Form.Item
            label="拒绝原因"
            required
          >
            <Input.TextArea
              value={rejectReason}
              onChange={(e) => setRejectReason(e.target.value)}
              placeholder="请说明拒绝原因"
              rows={4}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
