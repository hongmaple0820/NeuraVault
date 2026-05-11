'use client'

import { useState, useEffect } from 'react'
import { useParams } from 'next/navigation'
import { Typography, Tag, Button, Descriptions, Tabs, Avatar, Rate, Spin, message } from 'antd'
import { DownloadOutlined, LikeOutlined, StarOutlined } from '@ant-design/icons'
import api from '@/services/api'
import { useUserStore } from '@/stores/user'
import ReviewSection from '@/components/reviews/ReviewSection'

const { Title, Text, Paragraph } = Typography

interface Asset {
  id: number
  title: string
  description: string
  asset_type: string
  file_url: string
  price_credits: number
  license_type: string
  ai_model_used?: string
  prompt_used?: string
  download_count: number
  view_count: number
  rating_avg: number
  rating_count: number
  status: string
  creator: {
    id: number
    username: string
    avatar_url?: string
  }
}

export default function AssetDetailPage() {
  const params = useParams()
  const assetId = params.id as string
  const [asset, setAsset] = useState<Asset | null>(null)
  const [loading, setLoading] = useState(true)
  const { isAuthenticated } = useUserStore()

  useEffect(() => {
    const fetchAsset = async () => {
      try {
        const response = await api.get(`/assets/${assetId}`)
        if (response.data.code === 'OK') {
          setAsset(response.data.data)
        }
      } catch (error: any) {
        message.error('资源不存在或无法访问')
      } finally {
        setLoading(false)
      }
    }

    fetchAsset()
  }, [assetId])

  const handleDownload = async () => {
    if (!isAuthenticated) {
      window.location.href = '/login?redirect=' + encodeURIComponent(window.location.pathname)
      return
    }

    try {
      const response = await api.post(`/assets/${assetId}/download`)
      if (response.data.code === 'OK') {
        window.location.href = response.data.data.download_url
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '下载失败')
    }
  }

  const handleLike = async () => {
    if (!isAuthenticated) {
      window.location.href = '/login'
      return
    }

    try {
      await api.post(`/assets/${assetId}/like`)
      message.success('已点赞')
    } catch (error) {
      message.error('点赞失败')
    }
  }

  if (loading) {
    return (
      <div className="flex justify-center items-center min-h-screen">
        <Spin size="large" />
      </div>
    )
  }

  if (!asset) {
    return null
  }

  const renderMediaPreview = () => {
    switch (asset.asset_type) {
      case 'image':
        return (
          <div className="w-full h-96 bg-gray-100 rounded-lg overflow-hidden">
            <img src={asset.file_url} alt={asset.title} className="w-full h-full object-contain" />
          </div>
        )
      case 'video':
        return (
          <video controls className="w-full rounded-lg">
            <source src={asset.file_url} />
            您的浏览器不支持视频播放
          </video>
        )
      case 'audio':
        return (
          <audio controls className="w-full">
            <source src={asset.file_url} />
            您的浏览器不支持音频播放
          </audio>
        )
      default:
        return (
          <div className="w-full h-96 bg-gray-100 rounded-lg flex items-center justify-center">
            <Text type="secondary">预览暂不支持此类型</Text>
          </div>
        )
    }
  }

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4">
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* 左侧：媒体预览 */}
          <div className="lg:col-span-2">
            <div className="bg-white rounded-lg shadow-md p-6 mb-6">
              {renderMediaPreview()}
              
              <div className="mt-6 flex justify-between items-center">
                <div>
                  <Title level={2} className="mb-2">{asset.title}</Title>
                  <div className="flex gap-2 items-center">
                    <Tag color="blue">{asset.asset_type}</Tag>
                    <Tag color="green">{asset.license_type}</Tag>
                  </div>
                </div>
                <div className="text-right">
                  <Text className="text-3xl font-bold text-blue-600 block">
                    {asset.price_credits} 积分
                  </Text>
                  <div className="flex items-center gap-2 mt-2 justify-end">
                    <Rate disabled defaultValue={asset.rating_avg || 5} />
                    <Text type="secondary">({asset.rating_count}人评价)</Text>
                  </div>
                </div>
              </div>
            </div>

            {/*  Tabs 详情 */}
            <div className="bg-white rounded-lg shadow-md p-6">
              <Tabs
                items={[
                  {
                    key: 'description',
                    label: '资源描述',
                    children: <Paragraph>{asset.description}</Paragraph>,
                  },
                  {
                    key: 'details',
                    label: '技术参数',
                    children: (
                      <Descriptions column={2}>
                        <Descriptions.Item label="文件类型">{asset.asset_type}</Descriptions.Item>
                        <Descriptions.Item label="授权类型">{asset.license_type}</Descriptions.Item>
                        {asset.ai_model_used && (
                          <Descriptions.Item label="AI 模型">{asset.ai_model_used}</Descriptions.Item>
                        )}
                        <Descriptions.Item label="下载次数">{asset.download_count}</Descriptions.Item>
                        <Descriptions.Item label="浏览次数">{asset.view_count}</Descriptions.Item>
                      </Descriptions>
                    ),
                  },
                  {
                    key: 'comments',
                    label: '评论',
                    children: <ReviewSection assetId={parseInt(assetId)} />,
                  },
                ]}
              />
            </div>
          </div>

          {/* 右侧：购买和作者信息 */}
          <div>
            <div className="bg-white rounded-lg shadow-md p-6 mb-6 sticky top-4">
              <Button
                type="primary"
                block
                size="large"
                icon={<DownloadOutlined />}
                onClick={handleDownload}
                className="mb-4"
              >
                下载资源
              </Button>

              <Button
                block
                size="large"
                icon={<LikeOutlined />}
                onClick={handleLike}
              >
                点赞 ({asset.rating_count})
              </Button>

              <div className="mt-6 pt-6 border-t">
                <Text type="secondary" className="text-sm">
                  本资源受平台保护，仅限个人使用。商业使用请选择对应的授权类型。
                </Text>
              </div>
            </div>

            <div className="bg-white rounded-lg shadow-md p-6">
              <Title level={4} className="mb-4">创作者信息</Title>
              <div className="flex items-center gap-4">
                <Avatar size={64} src={asset.creator?.avatar_url} className="text-xl">
                  {asset.creator?.username?.[0]?.toUpperCase()}
                </Avatar>
                <div>
                  <Text strong className="block text-lg">{asset.creator?.username}</Text>
                  <Text type="secondary" className="text-sm">AI 创作者</Text>
                </div>
              </div>
              
              <div className="mt-4 grid grid-cols-3 gap-2 text-center">
                <div>
                  <Text className="block text-xl font-bold text-blue-600">--</Text>
                  <Text type="secondary" className="text-xs">作品数</Text>
                </div>
                <div>
                  <Text className="block text-xl font-bold text-green-600">{asset.download_count}</Text>
                  <Text type="secondary" className="text-xs">总下载</Text>
                </div>
                <div>
                  <Text className="block text-xl font-bold text-purple-600">{asset.rating_avg || '--'}</Text>
                  <Text type="secondary" className="text-xs">平均评分</Text>
                </div>
              </div>

              <Button block className="mt-4">
                关注作者
              </Button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
