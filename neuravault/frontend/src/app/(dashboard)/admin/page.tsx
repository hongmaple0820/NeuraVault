'use client'

import { useState, useEffect } from 'react'
import { Card, Row, Col, Statistic, Table, Typography, Tag, Avatar, Button } from 'antd'
import { 
  UserOutlined, 
  AppstoreOutlined, 
  CheckCircleOutlined, 
  ShoppingCartOutlined,
  DollarOutlined,
  WarningOutlined 
} from '@ant-design/icons'
import api from '@/services/api'

const { Title } = Typography

interface Stats {
  total_users: number
  total_assets: number
  pending_reviews: number
  today_downloads: number
  total_revenue: number
  withdrawals: number
}

interface User {
  id: number
  username: string
  email: string
  user_type: string
  credit_balance: number
  status: string
  created_at: string
}

export default function AdminDashboardPage() {
  const [stats, setStats] = useState<Stats>({
    total_users: 0,
    total_assets: 0,
    pending_reviews: 0,
    today_downloads: 0,
    total_revenue: 0,
    withdrawals: 0,
  })
  const [users, setUsers] = useState<User[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    const fetchDashboard = async () => {
      try {
        const response = await api.get('/admin/dashboard')
        if (response.data.code === 'OK') {
          setStats(response.data.data)
        }
      } catch (error) {
        console.error('Failed to fetch dashboard:', error)
      }
    }

    const fetchUsers = async () => {
      setLoading(true)
      try {
        const response = await api.get('/admin/users')
        if (response.data.code === 'OK') {
          setUsers(response.data.data.list)
        }
      } catch (error) {
        console.error('Failed to fetch users:', error)
      } finally {
        setLoading(false)
      }
    }

    fetchDashboard()
    fetchUsers()
  }, [])

  const userColumns = [
    {
      title: '用户',
      key: 'user',
      render: (_: any, record: User) => (
        <div className="flex items-center gap-2">
          <Avatar>{record.username?.[0]?.toUpperCase()}</Avatar>
          <div>
            <div className="font-medium">{record.username}</div>
            <div className="text-gray-500 text-sm">{record.email}</div>
          </div>
        </div>
      ),
    },
    {
      title: '类型',
      dataIndex: 'user_type',
      key: 'user_type',
      render: (type: string) => {
        const colorMap: Record<string, string> = {
          user: 'blue',
          creator: 'green',
          vip: 'purple',
          admin: 'red',
        }
        return <Tag color={colorMap[type] || 'default'}>{type}</Tag>
      },
    },
    {
      title: '积分',
      dataIndex: 'credit_balance',
      key: 'credit_balance',
      render: (balance: number) => <Tag color="gold">{balance}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const colorMap: Record<string, string> = {
          active: 'green',
          disabled: 'orange',
          banned: 'red',
        }
        const textMap: Record<string, string> = {
          active: '正常',
          disabled: '禁用',
          banned: '封禁',
        }
        return <Tag color={colorMap[status]}>{textMap[status] || status}</Tag>
      },
    },
    {
      title: '注册时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => new Date(date).toLocaleDateString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: User) => (
        <Button type="link" size="small">管理</Button>
      ),
    },
  ]

  return (
    <div className="p-6">
      <div className="mb-6">
        <Title level={2}>管理后台</Title>
        <Typography.Text type="secondary">NeuraVault 平台运营监控</Typography.Text>
      </div>

      {/* 统计卡片 */}
      <Row gutter={[16, 16]} className="mb-6">
        <Col xs={24} sm={12} md={8} lg={4}>
          <Card>
            <Statistic
              title="总用户数"
              value={stats.total_users}
              prefix={<UserOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8} lg={4}>
          <Card>
            <Statistic
              title="总资源数"
              value={stats.total_assets}
              prefix={<AppstoreOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8} lg={4}>
          <Card>
            <Statistic
              title="待审核"
              value={stats.pending_reviews}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#faad14' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8} lg={4}>
          <Card>
            <Statistic
              title="今日下载"
              value={stats.today_downloads}
              prefix={<ShoppingCartOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8} lg={4}>
          <Card>
            <Statistic
              title="总收益"
              value={stats.total_revenue}
              prefix={<DollarOutlined />}
              suffix="积分"
              valueStyle={{ color: '#fa8c16' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8} lg={4}>
          <Card>
            <Statistic
              title="待审批提现"
              value={stats.withdrawals}
              prefix={<WarningOutlined />}
              valueStyle={{ color: '#f5222d' }}
            />
          </Card>
        </Col>
      </Row>

      {/* 用户列表 */}
      <Card title="用户管理" className="mb-6">
        <Table
          columns={userColumns}
          dataSource={users}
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
