'use client'

import { useState, useEffect } from 'react'
import { List, Typography, Tag, Button, Badge, Tabs, message } from 'antd'
import { 
  BellOutlined, 
  CheckOutlined, 
  ShoppingOutlined, 
  MessageOutlined,
  WarningOutlined 
} from '@ant-design/icons'
import api from '@/services/api'

const { Text, Paragraph } = Typography

interface Notification {
  id: number
  type: string
  title: string
  content: string
  read: boolean
  created_at: string
  data: any
}

export default function NotificationsPage() {
  const [notifications, setNotifications] = useState<Notification[]>([])
  const [loading, setLoading] = useState(false)
  const [unreadCount, setUnreadCount] = useState(0)

  const fetchNotifications = async () => {
    setLoading(true)
    try {
      const response = await api.get('/notifications')
      if (response.data.code === 'OK') {
        setNotifications(response.data.data.list)
      }
    } catch (error) {
      message.error('获取通知失败')
    } finally {
      setLoading(false)
    }
  }

  const fetchUnreadCount = async () => {
    try {
      const response = await api.get('/notifications/unread-count')
      if (response.data.code === 'OK') {
        setUnreadCount(response.data.data.unread_count)
      }
    } catch (error) {
      console.error('Failed to fetch unread count:', error)
    }
  }

  useEffect(() => {
    fetchNotifications()
    fetchUnreadCount()
  }, [])

  const handleMarkAsRead = async (id: number) => {
    try {
      await api.post(`/notifications/${id}/read`)
      fetchNotifications()
      fetchUnreadCount()
    } catch (error) {
      message.error('操作失败')
    }
  }

  const handleMarkAllAsRead = async () => {
    try {
      await api.post('/notifications/read-all')
      fetchNotifications()
      fetchUnreadCount()
      message.success('已全部标记为已读')
    } catch (error) {
      message.error('操作失败')
    }
  }

  const getTypeIcon = (type: string) => {
    switch (type) {
      case 'system':
        return <BellOutlined className="text-blue-500" />
      case 'transaction':
        return <ShoppingOutlined className="text-green-500" />
      case 'interaction':
        return <MessageOutlined className="text-purple-500" />
      default:
        return <WarningOutlined />
    }
  }

  const getTypeColor = (type: string) => {
    const colors: Record<string, string> = {
      system: 'blue',
      transaction: 'green',
      interaction: 'purple',
    }
    return colors[type] || 'default'
  }

  const getTypeName = (type: string) => {
    const names: Record<string, string> = {
      system: '系统通知',
      transaction: '交易通知',
      interaction: '互动通知',
    }
    return names[type] || type
  }

  return (
    <div className="p-6">
      <div className="flex justify-between items-center mb-6">
        <div>
          <Text className="text-2xl font-bold">通知中心</Text>
          <br />
          <Text type="secondary">
            您有 {unreadCount} 条未读通知
          </Text>
        </div>
        <Button onClick={handleMarkAllAsRead} icon={<CheckOutlined />}>
          全部已读
        </Button>
      </div>

      <Tabs
        items={[
          {
            key: 'all',
            label: '全部通知',
            children: (
              <List
                loading={loading}
                dataSource={notifications}
                renderItem={(item) => (
                  <List.Item
                    className={`p-4 rounded-lg ${item.read ? 'bg-white' : 'bg-blue-50'}`}
                    actions={[
                      !item.read && (
                        <Button 
                          type="link" 
                          size="small"
                          onClick={() => handleMarkAsRead(item.id)}
                        >
                          标记为已读
                        </Button>
                      ),
                    ]}
                  >
                    <List.Item.Meta
                      avatar={
                        <Badge dot={!item.read} size="small">
                          <div className="w-10 h-10 rounded-full bg-gray-100 flex items-center justify-center">
                            {getTypeIcon(item.type)}
                          </div>
                        </Badge>
                      }
                      title={
                        <div className="flex items-center gap-2">
                          <Text strong>{item.title}</Text>
                          <Tag color={getTypeColor(item.type)}>
                            {getTypeName(item.type)}
                          </Tag>
                          {!item.read && <Tag color="red">未读</Tag>}
                        </div>
                      }
                      description={
                        <div>
                          <Paragraph className="mb-2">{item.content}</Paragraph>
                          <Text type="secondary" className="text-sm">
                            {new Date(item.created_at).toLocaleString('zh-CN')}
                          </Text>
                        </div>
                      }
                    />
                  </List.Item>
                )}
              />
            ),
          },
          {
            key: 'unread',
            label: `未读 (${unreadCount})`,
            children: (
              <List
                loading={loading}
                dataSource={notifications.filter(n => !n.read)}
                renderItem={(item) => (
                  <List.Item
                    className="p-4 rounded-lg bg-blue-50"
                    actions={[
                      <Button 
                        type="link" 
                        size="small"
                        onClick={() => handleMarkAsRead(item.id)}
                      >
                        标记为已读
                      </Button>,
                    ]}
                  >
                    <List.Item.Meta
                      avatar={
                        <div className="w-10 h-10 rounded-full bg-gray-100 flex items-center justify-center">
                          {getTypeIcon(item.type)}
                        </div>
                      }
                      title={
                        <div className="flex items-center gap-2">
                          <Text strong>{item.title}</Text>
                          <Tag color={getTypeColor(item.type)}>
                            {getTypeName(item.type)}
                          </Tag>
                        </div>
                      }
                      description={
                        <div>
                          <Paragraph className="mb-2">{item.content}</Paragraph>
                          <Text type="secondary" className="text-sm">
                            {new Date(item.created_at).toLocaleString('zh-CN')}
                          </Text>
                        </div>
                      }
                    />
                  </List.Item>
                )}
              />
            ),
          },
        ]}
      />
    </div>
  )
}
