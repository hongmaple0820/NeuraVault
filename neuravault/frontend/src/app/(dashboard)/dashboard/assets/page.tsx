'use client'

import { useState, useEffect } from 'react'
import { Card, Row, Col, Statistic, Table, Typography, Tag, Button } from 'antd'
import { ArrowUpOutlined, ArrowDownOutlined, DownloadOutlined } from '@ant-design/icons'
import { useUserStore } from '@/stores/user'
import api from '@/services/api'
import Link from 'next/link'

const { Title, Text } = Typography

interface Asset {
  id: number
  title: string
  asset_type: string
  price_credits: number
  status: string
  download_count: number
  created_at: string
}

interface Stats {
  total_assets: number
  approved_assets: number
  pending_assets: number
  total_downloads: number
  total_earnings: number
}

export default function DashboardAssetsPage() {
  const { user } = useUserStore()
  const [assets, setAssets] = useState<Asset[]>([])
  const [loading, setLoading] = useState(false)
  const [stats, setStats] = useState<Stats>({
    total_assets: 0,
    approved_assets: 0,
    pending_assets: 0,
    total_downloads: 0,
    total_earnings: 0,
  })

  const fetchAssets = async () => {
    setLoading(true)
    try {
      const response = await api.get('/users/assets')
      if (response.data.code === 'OK') {
        setAssets(response.data.data.list)
        setStats(response.data.data.stats || {})
      }
    } catch (error) {
      console.error('Failed to fetch assets:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchAssets()
  }, [])

  const columns = [
    {
      title: '资源标题',
      dataIndex: 'title',
      key: 'title',
      render: (text: string, record: Asset) => (
        <Link href={`/assets/${record.id}`} className="text-blue-600 hover:underline">
          {text}
        </Link>
      ),
    },
    {
      title: '类型',
      dataIndex: 'asset_type',
      key: 'asset_type',
      render: (type: string) => <Tag color="blue">{type}</Tag>,
    },
    {
      title: '价格',
      dataIndex: 'price_credits',
      key: 'price_credits',
      render: (price: number) => `${price} 积分`,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const colorMap: Record<string, string> = {
          pending: 'orange',
          approved: 'green',
          rejected: 'red',
        }
        const textMap: Record<string, string> = {
          pending: '审核中',
          approved: '已通过',
          rejected: '已拒绝',
        }
        return <Tag color={colorMap[status]}>{textMap[status] || status}</Tag>
      },
    },
    {
      title: '下载量',
      dataIndex: 'download_count',
      key: 'download_count',
      sorter: (a: Asset, b: Asset) => a.download_count - b.download_count,
      render: (count: number) => (
        <span className="flex items-center gap-1">
          <DownloadOutlined /> {count}
        </span>
      ),
    },
    {
      title: '上传时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => new Date(date).toLocaleDateString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: Asset) => (
        <Link href={`/dashboard/assets/${record.id}/edit`}>
          <Button type="link" size="small">编辑</Button>
        </Link>
      ),
    },
  ]

  return (
    <div className="p-6">
      <div className="flex justify-between items-center mb-6">
        <div>
          <Title level={2}>我的资源</Title>
          <Text type="secondary">管理您上传的 AI 数字资产</Text>
        </div>
        <Link href="/dashboard/assets/upload">
          <Button type="primary" size="large">
            上传资源
          </Button>
        </Link>
      </div>

      {/* 统计卡片 */}
      <Row gutter={[16, 16]} className="mb-6">
        <Col xs={24} sm={12} md={4}>
          <Card>
            <Statistic
              title="总资源数"
              value={stats.total_assets}
              suffix="个"
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={4}>
          <Card>
            <Statistic
              title="已通过"
              value={stats.approved_assets}
              suffix="个"
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={4}>
          <Card>
            <Statistic
              title="审核中"
              value={stats.pending_assets}
              suffix="个"
              valueStyle={{ color: '#faad14' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={4}>
          <Card>
            <Statistic
              title="总下载"
              value={stats.total_downloads}
              suffix="次"
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={4}>
          <Card>
            <Statistic
              title="总收益"
              value={stats.total_earnings}
              suffix="积分"
              valueStyle={{ color: '#fa8c16' }}
            />
          </Card>
        </Col>
      </Row>

      {/* 资源列表 */}
      <Card>
        <Table
          columns={columns}
          dataSource={assets}
          loading={loading}
          rowKey="id"
          pagination={{
            pageSize: 10,
            showTotal: (total) => `共 ${total} 条`,
          }}
        />
      </Card>
    </div>
  )
}
