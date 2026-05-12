'use client';

import React, { useState, useEffect } from 'react';
import { Card, Button, Col, Row, message, Typography, Tag, Space, Modal } from 'antd';
import { CheckCircleOutlined, WalletOutlined, RocketOutlined } from '@ant-design/icons';
import { api } from '@/lib/api';
import { useRouter } from 'next/navigation';

const { Title, Text, Paragraph } = Typography;

interface PaymentPackage {
  id: number;
  name: string;
  description: string;
  credits: number;
  price: number;
  currency: string;
  discount: number;
  is_active: boolean;
}

export default function TopupPage() {
  const router = useRouter();
  const [packages, setPackages] = useState<PaymentPackage[]>([]);
  const [loading, setLoading] = useState(false);
  const [selectedPackage, setSelectedPackage] = useState<PaymentPackage | null>(null);
  const [ordering, setOrdering] = useState(false);

  const brandColor = '#1890ff';
  const brandGold = '#faad14';

  useEffect(() => {
    loadPackages();
  }, []);

  const loadPackages = async () => {
    try {
      setLoading(true);
      const res = await api.get('/payments/packages');
      setPackages(res.data || []);
    } catch (error: any) {
      message.error('加载套餐失败');
    } finally {
      setLoading(false);
    }
  };

  const handlePurchase = async (pkg: PaymentPackage) => {
    setSelectedPackage(pkg);
    
    Modal.confirm({
      title: `购买 ${pkg.name}`,
      content: (
        <div>
          <Paragraph>将获得：<Text strong style={{ color: '#faad14' }}>{pkg.credits} 积分</Text></Paragraph>
          <Paragraph>
            价格：<Text strong style={{ color: '#1890ff' }}>${pkg.price.toFixed(2)}</Text>
            {pkg.discount > 0 && (
              <Tag color="red" style={{ marginLeft: 8 }}>
                省 {(pkg.discount * 100).toFixed(0)}%
              </Tag>
            )}
          </Paragraph>
        </div>
      ),
      onOk: async () => {
        try {
          setOrdering(true);
          const res = await api.post('/payments/order', {
            package_id: pkg.id,
            provider: 'stripe',
            success_url: `${window.location.origin}/payment/success`,
            cancel_url: `${window.location.origin}/topup`,
          });
          
          // 跳转到 Stripe 支付
          if (res.data?.payment_url) {
            window.location.href = res.data.payment_url;
          } else {
            message.error('获取支付链接失败');
          }
        } catch (error: any) {
          message.error(error.message || '创建订单失败');
        } finally {
          setOrdering(false);
        }
      },
      okText: '立即支付',
      cancelText: '取消',
    });
  };

  return (
    <div style={{ maxWidth: 1200, margin: '0 auto', padding: '24px' }}>
      <div style={{ textAlign: 'center', marginBottom: 48 }}>
        <WalletOutlined style={{ fontSize: 48, color: brandColor, marginBottom: 16 }} />
        <h2 style={{ fontSize: 32, fontWeight: 'bold', marginBottom: 16, color: '#1f1f1f' }}>积分充值</h2>
        <p style={{ fontSize: 16, color: '#666' }}>
          购买积分，下载更多优质 AI 资源
        </p>
      </div>

      {/* 套餐选择 */}
      <Row gutter={[24, 24]}>
        {loading ? (
          <div style={{ textAlign: 'center', width: '100%', padding: 48 }}>
            加载套餐中...
          </div>
        ) : (
          packages.map((pkg, index) => (
            <Col xs={24} sm={12} md={6} key={pkg.id}>
              <Card
                hoverable
                style={{
                  height: '100%',
                  border: selectedPackage?.id === pkg.id ? `2px solid ${brandColor}` : undefined,
                  position: 'relative',
                }}
                onClick={() => setSelectedPackage(pkg)}
              >
                {pkg.discount > 0 && (
                  <Tag
                    color="red"
                    style={{
                      position: 'absolute',
                      top: 12,
                      right: 12,
                      fontWeight: 'bold',
                    }}
                  >
                    省 {(pkg.discount * 100).toFixed(0)}%
                  </Tag>
                )}
                
                <div style={{ textAlign: 'center', padding: '16px 0' }}>
                  <h3 style={{ fontSize: 20, fontWeight: 'bold', marginBottom: 8 }}>
                    {pkg.name}
                  </h3>
                  
                  <div style={{ marginBottom: 16 }}>
                    <div style={{ fontSize: 24, fontWeight: 'bold', color: brandColor }}>
                      {pkg.credits.toLocaleString()} 积分
                    </div>
                    
                    <div style={{ fontSize: 32, fontWeight: 'bold', color: brandGold, margin: '16px 0' }}>
                      ${pkg.price.toFixed(2)}
                      {pkg.discount > 0 && (
                        <span
                          style={{
                            fontSize: 16,
                            marginLeft: 8,
                            textDecoration: 'line-through',
                            color: '#999',
                          }}
                        >
                          ${(pkg.price / (1 - pkg.discount)).toFixed(2)}
                        </span>
                      )}
                    </div>
                  </div>
                  
                  <p style={{ minHeight: 40, color: '#666', marginBottom: 16 }}>
                    {pkg.description}
                  </p>
                  
                  <Space direction="vertical" style={{ width: '100%' }} size="small">
                    <div style={{ color: '#52c41a' }}>✅ 永久有效</div>
                    <div style={{ color: '#52c41a' }}>✅ 即时到账</div>
                    <div style={{ color: '#52c41a' }}>✅ 支持所有资源</div>
                    {index >= 2 && (
                      <div style={{ color: brandGold }}>
                        <CheckCircleOutlined /> 超值推荐
                      </div>
                    )}
                  </Space>
                  
                  <Button
                    type={selectedPackage?.id === pkg.id ? 'primary' : 'default'}
                    block
                    size="large"
                    style={{ marginTop: 24, backgroundColor: selectedPackage?.id === pkg.id ? brandColor : undefined, borderColor: brandColor }}
                    loading={ordering}
                    icon={<RocketOutlined />}
                    onClick={() => handlePurchase(pkg)}
                  >
                    立即购买
                  </Button>
                </div>
              </Card>
            </Col>
          ))
        )}
      </Row>

      {/* 常见问题 */}
      <Card title="常见问题" style={{ marginTop: 48 }}>
        <Space direction="vertical" style={{ width: '100%' }}>
          <div>
            <Text strong>Q: 积分如何获取？</Text>
            <Paragraph>
              A: 积分可以通过充值获得，也可以通过上传资源并成功售出获得分成。
            </Paragraph>
          </div>
          
          <div>
            <Text strong>Q: 积分有效期？</Text>
            <Paragraph>
              A: 积分永久有效，不会过期。
            </Paragraph>
          </div>
          
          <div>
            <Text strong>Q: 支持退款吗？</Text>
            <Paragraph>
              A: 在积分未使用的情况下支持退款，请联系客服处理。
            </Paragraph>
          </div>
        </Space>
      </Card>
    </div>
  );
}
