'use client';

import React, { useState, useEffect } from 'react';
import { Result, Button, Card, Spin, Typography, Space } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons';
import { useRouter, useSearchParams } from 'next/navigation';
import { api } from '@/lib/api';

const { Title, Paragraph } = Typography;

export default function PaymentSuccessPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [loading, setLoading] = useState(true);
  const [success, setSuccess] = useState<boolean | null>(null);
  const [message, setMessage] = useState('');
  const [credits, setCredits] = useState(0);

  useEffect(() => {
    verifyPayment();
  }, []);

  const verifyPayment = async () => {
    const sessionId = searchParams.get('session_id');
    
    if (!sessionId) {
      setSuccess(false);
      setMessage('无效的支付会话');
      setLoading(false);
      return;
    }

    try {
      const res = await api.get(`/payments/verify?session_id=${sessionId}`);
      
      if (res.data && res.data.status === 'success') {
        setSuccess(true);
        setMessage('支付成功！积分已到账');
        setCredits(res.data.credits_amount || 0);
      } else {
        setSuccess(false);
        setMessage('支付验证失败');
      }
    } catch (error: any) {
      setSuccess(false);
      setMessage(error.message || '验证失败，请联系客服');
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '100px 0' }}>
        <Spin size="large" tip="验证支付结果..." />
      </div>
    );
  }

  return (
    <div style={{ maxWidth: 600, margin: '100px auto', padding: '24px' }}>
      <Card>
        {success ? (
          <Result
            status="success"
            icon={<CheckCircleOutlined style={{ color: '#52c41a', fontSize: 64 }} />}
            title="支付成功！"
            subTitle={
              <div>
                <Paragraph style={{ fontSize: 16 }}>
                  恭喜！您已获得 <Text strong style={{ color: '#faad14', fontSize: 24 }}>{credits} 积分</Text>
                </Paragraph>
                <Paragraph type="secondary">
                  积分已添加到您的账户，现在可以购买更多资源了。
                </Paragraph>
              </div>
            }
            extra={[
              <Button
                type="primary"
                key="assets"
                size="large"
                onClick={() => router.push('/assets')}
              >
                浏览资源
              </Button>,
              <Button
                key="wallet"
                size="large"
                onClick={() => router.push('/wallet')}
              >
                查看钱包
              </Button>,
            ]}
          />
        ) : (
          <Result
            status="error"
            icon={<CloseCircleOutlined style={{ color: '#ff4d4f', fontSize: 64 }} />}
            title="支付失败"
            subTitle={message}
            extra={[
              <Button
                type="primary"
                key="retry"
                size="large"
                onClick={() => router.push('/topup')}
              >
                重新充值
              </Button>,
              <Button
                key="contact"
                size="large"
                onClick={() => window.location.href = 'mailto:support@neuravault.com'}
              >
                联系客服
              </Button>,
            ]}
          />
        )}

        {/* 温馨提示 */}
        <Card
          type="inner"
          title="温馨提示"
          style={{ marginTop: 24 }}
        >
          <Space direction="vertical" style={{ width: '100%' }}>
            <div>✅ 积分永久有效，不会过期</div>
            <div>✅ 所有资源购买后即可永久下载</div>
            <div>✅ 创作者可根据等级获得 50%-80% 分成</div>
          </Space>
        </Card>
      </Card>
    </div>
  );
}
