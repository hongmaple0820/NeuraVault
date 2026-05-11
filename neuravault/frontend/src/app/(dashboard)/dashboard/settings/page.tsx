'use client'

import { useState, useEffect } from 'react'
import { Card, Form, Input, Button, message, Avatar, Upload, Descriptions, Divider, Row, Col } from 'antd'
import { UserOutlined, UploadOutlined, MailOutlined, PhoneOutlined } from '@ant-design/icons'
import { useUserStore } from '@/stores/user'
import api from '@/services/api'

export default function SettingsPage() {
  const { user, setUser } = useUserStore()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (user) {
      form.setFieldsValue({
        username: user.username,
        email: user.email,
        phone: user.phone || '',
        bio: user.bio || '',
      })
    }
  }, [user, form])

  const onFinish = async (values: any) => {
    setLoading(true)
    try {
      const response = await api.put('/users/profile', {
        username: values.username,
        bio: values.bio,
        phone: values.phone,
      })
      if (response.data?.code === 'OK') {
        setUser({ ...user, ...values })
        message.success('资料更新成功')
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '更新失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={{ maxWidth: 800, margin: '0 auto' }}>
      <h2 style={{ fontSize: 24, fontWeight: 'bold', marginBottom: 24 }}>账户设置</h2>

      <Row gutter={24}>
        <Col xs={24} md={8}>
          <Card style={{ textAlign: 'center' }}>
            <Avatar
              size={96}
              src={user?.avatar_url}
              style={{ backgroundColor: '#1890ff', fontSize: 36, marginBottom: 16 }}
            >
              {user?.username?.[0]?.toUpperCase()}
            </Avatar>
            <div style={{ fontSize: 18, fontWeight: 'bold', marginBottom: 4 }}>
              {user?.username}
            </div>
            <div style={{ color: '#999', marginBottom: 16 }}>
              {user?.user_type === 'admin' ? '管理员' : user?.user_type === 'creator' ? '创作者' : '普通用户'}
            </div>
            <Upload showUploadList={false} accept="image/*">
              <Button icon={<UploadOutlined />}>更换头像</Button>
            </Upload>

            <Divider />

            <Descriptions column={1} size="small">
              <Descriptions.Item label="注册时间">
                {user?.created_at ? new Date(user.created_at).toLocaleDateString('zh-CN') : '--'}
              </Descriptions.Item>
              <Descriptions.Item label="认证状态">
                {user?.verification_status === 'verified' ? '已认证' : '未认证'}
              </Descriptions.Item>
              <Descriptions.Item label="创作者等级">
                Level {user?.creator_level || 1}
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>

        <Col xs={24} md={16}>
          <Card>
            <h3 style={{ marginBottom: 24 }}>基本信息</h3>
            <Form
              form={form}
              layout="vertical"
              onFinish={onFinish}
            >
              <Form.Item
                name="username"
                label="用户名"
                rules={[{ required: true, message: '请输入用户名' }]}
              >
                <Input prefix={<UserOutlined />} placeholder="用户名" />
              </Form.Item>

              <Form.Item
                name="email"
                label="邮箱"
                rules={[
                  { required: true, message: '请输入邮箱' },
                  { type: 'email', message: '邮箱格式不正确' },
                ]}
              >
                <Input prefix={<MailOutlined />} placeholder="邮箱" />
              </Form.Item>

              <Form.Item name="phone" label="手机号">
                <Input prefix={<PhoneOutlined />} placeholder="手机号（选填）" />
              </Form.Item>

              <Form.Item name="bio" label="个人简介">
                <Input.TextArea rows={4} placeholder="介绍一下自己..." maxLength={500} showCount />
              </Form.Item>

              <Form.Item>
                <Button type="primary" htmlType="submit" loading={loading} size="large">
                  保存修改
                </Button>
              </Form.Item>
            </Form>
          </Card>

          <Card style={{ marginTop: 24 }}>
            <h3 style={{ marginBottom: 24 }}>修改密码</h3>
            <Form layout="vertical">
              <Form.Item
                name="old_password"
                label="当前密码"
                rules={[{ required: true, message: '请输入当前密码' }]}
              >
                <Input.Password placeholder="当前密码" />
              </Form.Item>
              <Form.Item
                name="new_password"
                label="新密码"
                rules={[
                  { required: true, message: '请输入新密码' },
                  { min: 6, message: '密码至少 6 位' },
                ]}
              >
                <Input.Password placeholder="新密码" />
              </Form.Item>
              <Form.Item
                name="confirm_password"
                label="确认新密码"
                dependencies={['new_password']}
                rules={[
                  { required: true, message: '请确认新密码' },
                ]}
              >
                <Input.Password placeholder="确认新密码" />
              </Form.Item>
              <Form.Item>
                <Button type="primary" htmlType="submit" size="large">
                  修改密码
                </Button>
              </Form.Item>
            </Form>
          </Card>
        </Col>
      </Row>
    </div>
  )
}
