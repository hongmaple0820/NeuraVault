'use client'

import { useState } from 'react'
import { useRouter, useSearchParams } from 'next/navigation'
import { Form, Input, Button, message } from 'antd'
import { UserOutlined, LockOutlined } from '@ant-design/icons'
import { useUserStore } from '@/stores/user'
import { authService } from '@/services/auth'

export default function LoginPage() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const redirect = searchParams.get('redirect') || '/dashboard'
  const login = useUserStore((state) => state.login)
  const [loading, setLoading] = useState(false)

  const onFinish = async (values: any) => {
    setLoading(true)
    try {
      const { token, user } = await authService.login({
        email: values.email,
        password: values.password,
      })
      
      login(token, user)
      message.success('登录成功')
      router.push(redirect)
    } catch (error: any) {
      message.error(error.response?.data?.message || '登录失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 to-indigo-100">
      <div className="max-w-md w-full space-y-8 p-8 bg-white rounded-xl shadow-lg">
        <div>
          <h2 className="text-center text-3xl font-bold text-gray-900">
            NeuraVault
          </h2>
          <p className="mt-2 text-center text-sm text-gray-600">
            AI 数字资产交易平台 - 登录
          </p>
        </div>

        <Form name="login" onFinish={onFinish} className="mt-8 space-y-6">
          <Form.Item
            name="email"
            rules={[{ required: true, type: 'email', message: '请输入有效的邮箱地址' }]}
          >
            <Input 
              size="large" 
              placeholder="邮箱地址" 
              prefix={<UserOutlined className="text-gray-400" />}
            />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password 
              size="large" 
              placeholder="密码" 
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
              className="bg-blue-600 hover:bg-blue-700"
            >
              登录
            </Button>
          </Form.Item>

          <div className="flex items-center justify-between">
            <a href="/forgot-password" className="text-sm text-blue-600 hover:text-blue-500">
              忘记密码？
            </a>
            <a href="/register" className="text-sm text-blue-600 hover:text-blue-500">
              还没有账号？立即注册
            </a>
          </div>
        </Form>
      </div>
    </div>
  )
}
