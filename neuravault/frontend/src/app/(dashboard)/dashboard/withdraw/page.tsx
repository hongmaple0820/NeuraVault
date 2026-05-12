'use client'

import { useState } from 'react'
import { Card, Form, Input, InputNumber, Select, Button, message, Descriptions, Statistic, Row, Col, Divider, Alert } from 'antd'
import { DollarOutlined, BankOutlined, AlipayCircleOutlined, ArrowUpOutlined } from '@ant-design/icons'
import { useUserStore } from '@/stores/user'
import api from '@/services/api'

const { Option } = Select

export default function WithdrawPage() {
  const { user } = useUserStore()
  const [form] = Form.useForm()
  const [submitting, setSubmitting] = useState(false)

  const availableBalance = user?.credit_balance || 0
  const minWithdraw = 1000
  const exchangeRate = 100
  const feeRate = 0.05

  const onFinish = async (values: any) => {
    if (values.amount < minWithdraw) {
      message.error(`最低提现 ${minWithdraw} 积分`)
      return
    }
    if (values.amount > availableBalance) {
      message.error('余额不足')
      return
    }

    setSubmitting(true)
    try {
      await api.post('/users/withdraw', values)
      message.success('提现申请已提交，请等待审核')
      form.resetFields()
    } catch (error: any) {
      message.error(error.response?.data?.message || '提交失败')
    } finally {
      setSubmitting(false)
    }
  }

  const calculateActual = (amount: number) => {
    if (!amount || amount <= 0) return { cny: 0, fee: 0, actual: 0 }
    const cny = amount / exchangeRate
    const fee = cny * feeRate
    const actual = cny - fee
    return { cny: Math.round(cny * 100) / 100, fee: Math.round(fee * 100) / 100, actual: Math.round(actual * 100) / 100 }
  }

  const watchAmount = Form.useWatch('amount', form)

  return (
    <div style={{ maxWidth: 800, margin: '0 auto' }}>
      <h2 style={{ fontSize: 24, fontWeight: 'bold', marginBottom: 24 }}>提现申请</h2>

      <Row gutter={24} style={{ marginBottom: 24 }}>
        <Col span={8}>
          <Card>
            <Statistic
              title="可提现积分"
              value={availableBalance}
              suffix="积分"
              prefix={<DollarOutlined style={{ color: '#1890ff' }} />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col span={8}>
          <Card>
            <Statistic
              title="兑换汇率"
              value={exchangeRate}
              suffix="积分/元"
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col span={8}>
          <Card>
            <Statistic
              title="手续费率"
              value={feeRate * 100}
              suffix="%"
              valueStyle={{ color: '#faad14' }}
            />
          </Card>
        </Col>
      </Row>

      <Card>
        <Alert
          message="提现说明"
          description={`最低提现 ${minWithdraw} 积分，按 ${exchangeRate} 积分 = 1 元人民币兑换，手续费 ${feeRate * 100}%。审核通过后 1-3 个工作日到账。`}
          type="info"
          showIcon
          style={{ marginBottom: 24 }}
        />

        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          initialValues={{ method: 'alipay' }}
        >
          <Form.Item
            name="amount"
            label="提现积分"
            rules={[{ required: true, message: '请输入提现积分' }]}
          >
            <InputNumber
              min={minWithdraw}
              max={availableBalance}
              step={100}
              style={{ width: '100%' }}
              placeholder={`最低 ${minWithdraw} 积分`}
              addonAfter="积分"
            />
          </Form.Item>

          {watchAmount && watchAmount > 0 && (
            <Descriptions bordered size="small" style={{ marginBottom: 24 }}>
              <Descriptions.Item label="兑换金额">{calculateActual(watchAmount).cny} 元</Descriptions.Item>
              <Descriptions.Item label="手续费">{calculateActual(watchAmount).fee} 元</Descriptions.Item>
              <Descriptions.Item label="实际到账">
                <span style={{ color: '#52c41a', fontWeight: 'bold' }}>{calculateActual(watchAmount).actual} 元</span>
              </Descriptions.Item>
            </Descriptions>
          )}

          <Form.Item
            name="method"
            label="提现方式"
            rules={[{ required: true, message: '请选择提现方式' }]}
          >
            <Select>
              <Option value="alipay">
                <AlipayCircleOutlined style={{ color: '#1677ff', marginRight: 8 }} />
                支付宝
              </Option>
              <Option value="bank">
                <BankOutlined style={{ color: '#52c41a', marginRight: 8 }} />
                银行卡
              </Option>
            </Select>
          </Form.Item>

          <Form.Item
            noStyle
            shouldUpdate={(prev, cur) => prev.method !== cur.method}
          >
            {({ getFieldValue }) => {
              const method = getFieldValue('method')
              if (method === 'alipay') {
                return (
                  <Form.Item
                    name="alipay_account"
                    label="支付宝账号"
                    rules={[{ required: true, message: '请输入支付宝账号' }]}
                  >
                    <Input placeholder="请输入支付宝账号" />
                  </Form.Item>
                )
              }
              return (
                <>
                  <Form.Item
                    name="bank_name"
                    label="银行名称"
                    rules={[{ required: true, message: '请输入银行名称' }]}
                  >
                    <Input placeholder="如：中国工商银行" />
                  </Form.Item>
                  <Form.Item
                    name="bank_account"
                    label="银行卡号"
                    rules={[{ required: true, message: '请输入银行卡号' }]}
                  >
                    <Input placeholder="请输入银行卡号" />
                  </Form.Item>
                  <Form.Item
                    name="account_name"
                    label="持卡人姓名"
                    rules={[{ required: true, message: '请输入持卡人姓名' }]}
                  >
                    <Input placeholder="请输入持卡人姓名" />
                  </Form.Item>
                </>
              )
            }}
          </Form.Item>

          <Divider />

          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              size="large"
              loading={submitting}
              icon={<ArrowUpOutlined />}
            >
              提交提现申请
            </Button>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}
