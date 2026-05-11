'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { Form, Input, Button, message } from 'antd'
import { UserOutlined, LockOutlined, MailOutlined } from '@ant-design/icons'
import { useUserStore } from '@/stores/user'
import { authService } from '@/services/auth'

export default function RegisterPage() {
  const router = useRouter()
  const login = useUserStore((state) => state.login)
  const [loading, setLoading] = useState(false)

  const onFinish = async (values: any) => {
    setLoading(true)
    try {
      const { token, user } = await authService.register({
        username: values.username,
        email: values.email,
        password: values.password,
      })
      
      login(token, user)
      message.success('注册成功')
      router.push('/dashboard')
    } catch (error: any) {
      message.error(error.response?.data?.message || '注册失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-purple-50 to-pink-100">
      <div className="max-w-md w-full space-y-8 p-8 bg-white rounded-xl shadow-lg">
        <div>
          <h2 className="text-center text-3xl font-bold text-gray-900">
            注册 NeuraVault
          </h2>
          <p className="mt-2 text-center text-sm text-gray-600">
            创建账号，开始交易 AI 数字资产 - 注册即送 100 积分
          </p>
        </div>

        <Form name="register" onFinish={onFinish} className="mt-8 space-y-4">
          <Form.Item
            name="username"
            rules={[{ required: true, min: 3, max: 50, message: '用户名长度为 3-50 个字符' }]}
          >
            <Input 
              size="large" 
              placeholder="用户名" 
              prefix={<UserOutlined className="text-gray-400" />}
            />
          </Form.Item>

          <Form.Item
            name="email"
            rules={[{ required: true, type: 'email', message: '请输入有效的邮箱地址' }]}
          >
            <Input 
              size="large" 
              placeholder="邮箱地址" 
              prefix={<MailOutlined className="text-gray-400" />}
            />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[{ required: true, min: 6, message: '密码至少 6 位' }]}
          >
            <Input.Password 
              size="large" 
              placeholder="密码" 
              prefix={<LockOutlined className="text-gray-400" />}
            />
          </Form.Item>

          <Form.Item
            name="confirm_password"
            dependencies={['password']}
            rules={[
              { required: true, message: '请确认密码' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('password') === value) {
                    return Promise.resolve()
                  }
                  return Promise.reject(new Error('两次输入的密码不一致'))
                },
              }),
            ]}
          >
            <Input.Password 
              size="large" 
              placeholder="确认密码" 
              prefix={<LockOutlined className="text-gray-400" />}
            />
          </Form.Item>

          <Form.Item>
            <Button 
              type="primary" 
              htmlType="submit" 
              loading={loading} 
              block 
              size="large"
              className="bg-purple-600 hover:bg-purple-700"
            >
              注册
            </Button>
          </Form.Item>

          <div className="text-center">
            <a href="/login" className="text-sm text-purple-600 hover:text-purple-500">
              已有账号？立即登录
            </a>
          </div>
        </Form>
      </div>
    </div>
  )
}
