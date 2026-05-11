'use client'

import { useState, useEffect } from 'react'
import { Card, Row, Col, Typography, Tag, Button, Form, Select, InputNumber } from 'antd'
import { ShoppingCartOutlined, EyeOutlined, LikeOutlined } from '@ant-design/icons'
import { useUserStore } from '@/stores/user'
import api from '@/services/api'
import Image from 'next/image'
import Link from 'next/link'

const { Text } = Typography

interface Asset {
  id: number
  title: string
  description: string
  asset_type: string
  thumbnail_url?: string
  file_url: string
  price_credits: number
  download_count: number
  view_count: number
  rating_avg: number
  creator: {
    id: number
    username: string
  }
}

export default function AssetsListPage() {
  const [assets, setAssets] = useState<Asset[]>([])
  const [loading, setLoading] = useState(true)
  const [filters, setFilters] = useState({
    asset_type: '',
    sort_by: 'created_at',
    sort_order: 'desc',
  })

  const fetchAssets = async () => {
    try {
      const params = new URLSearchParams()
      if (filters.asset_type) params.append('asset_type', filters.asset_type)
      params.append('sort_by', filters.sort_by)
      params.append('sort_order', filters.sort_order)

      const response = await api.get(`/assets?${params.toString()}`)
      if (response.data.code === 'OK') {
        setAssets(response.data.data.list)
      }
    } catch (error) {
      console.error('Failed to fetch assets:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchAssets()
  }, [filters])

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4">
        <div className="flex justify-between items-center mb-8">
          <h1 className="text-3xl font-bold text-gray-900">资源市场</h1>
          <Link href="/dashboard/assets/upload">
            <Button type="primary" size="large">
              上传资源
            </Button>
          </Link>
        </div>

        {/* 筛选栏 */}
        <div className="bg-white p-4 rounded-lg shadow-sm mb-6">
          <Form layout="inline" className="flex gap-4">
            <Form.Item label="类型">
              <Select
                value={filters.asset_type}
                onChange={(value) => setFilters({ ...filters, asset_type: value })}
                className="w-40"
              >
                <Select.Option value="">全部</Select.Option>
                <Select.Option value="image">图片</Select.Option>
                <Select.Option value="video">视频</Select.Option>
                <Select.Option value="audio">音频</Select.Option>
                <Select.Option value="3d">3D 模型</Select.Option>
                <Select.Option value="prompt">提示词</Select.Option>
              </Select>
            </Form.Item>

            <Form.Item label="排序">
              <Select
                value={filters.sort_by}
                onChange={(value) => setFilters({ ...filters, sort_by: value })}
                className="w-36"
              >
                <Select.Option value="created_at">最新上架</Select.Option>
                <Select.Option value="download_count">最多下载</Select.Option>
                <Select.Option value="price_credits">价格</Select.Option>
              </Select>
            </Form.Item>
          </Form>
        </div>

        {/* 资源列表 */}
        <Row gutter={[16, 16]}>
          {assets.map((asset) => (
            <Col xs={24} sm={12} md={8} lg={6} key={asset.id}>
              <Link href={`/assets/${asset.id}`}>
                <Card
                  hoverable
                  className="h-full"
                  cover={
                    <div className="h-48 bg-gray-200 relative overflow-hidden rounded-t-lg">
                      {asset.thumbnail_url ? (
                        <Image
                          src={asset.thumbnail_url}
                          alt={asset.title}
                          fill
                          className="object-cover"
                        />
                      ) : (
                        <div className="flex items-center justify-center h-full text-gray-400">
                          暂无预览
                        </div>
                      )}
                    </div>
                  }
                >
                  <Card.Meta
                    title={
                      <div className="flex justify-between items-start">
                        <Text ellipsis className="text-lg font-semibold">
                          {asset.title}
                        </Text>
                        <Tag color="blue">{asset.asset_type}</Tag>
                      </div>
                    }
                    description={
                      <div className="space-y-2 mt-2">
                        <div className="flex justify-between items-center">
                          <Text className="text-blue-600 font-bold">
                            {asset.price_credits} 积分
                          </Text>
                          <Tag color="green">
                            {asset.creator?.username || '匿名'}
                          </Tag>
                        </div>
                        <div className="flex justify-between text-gray-500 text-sm">
                          <span className="flex items-center gap-1">
                            <EyeOutlined /> {asset.view_count}
                          </span>
                          <span className="flex items-center gap-1">
                            <ShoppingCartOutlined /> {asset.download_count}
                          </span>
                        </div>
                      </div>
                    }
                  />
                </Card>
              </Link>
            </Col>
          ))}
        </Row>

        {!loading && assets.length === 0 && (
          <div className="text-center py-20">
            <p className="text-gray-500 text-lg">暂无资源</p>
          </div>
        )}
      </div>
    </div>
  )
}
