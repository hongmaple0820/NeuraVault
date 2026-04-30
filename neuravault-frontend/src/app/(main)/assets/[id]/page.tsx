'use client';

import { useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import { Image, Button, Card, Typography, Tag, Descriptions, Skeleton, message, Rate } from 'antd';
import { DownloadOutlined, HeartOutlined, ShareAltOutlined, UserOutlined } from '@ant-design/icons';
import { assetService } from '@/services';
import type { Asset } from '@/types';

const { Title, Text, Paragraph } = Typography;

export default function AssetDetailPage() {
  const params = useParams();
  const id = params.id as string;
  
  const [asset, setAsset] = useState<Asset | null>(null);
  const [loading, setLoading] = useState(true);
  const [downloading, setDownloading] = useState(false);

  useEffect(() => {
    loadAsset();
  }, [id]);

  const loadAsset = async () => {
    try {
      const response = await assetService.getAsset(parseInt(id));
      setAsset(response.data);
    } catch (error: any) {
      console.error('Failed to load asset:', error);
      message.error('加载资源失败');
    } finally {
      setLoading(false);
    }
  };

  const handleDownload = async () => {
    setDownloading(true);
    try {
      const response = await assetService.downloadAsset(parseInt(id));
      if (response.data.download_url) {
        window.open(response.data.download_url, '_blank');
        message.success('下载已开始');
      }
    } catch (error: any) {
      console.error('Download failed:', error);
      message.error(error.response?.data?.message || '下载失败，积分不足');
    } finally {
      setDownloading(false);
    }
  };

  if (loading) {
    return (
      <div className="max-w-7xl mx-auto px-4 py-8">
        <Skeleton active />
      </div>
    );
  }

  if (!asset) {
    return (
      <div className="max-w-7xl mx-auto px-4 py-8 text-center">
        <Text type="secondary">资源不存在</Text>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 py-4">
          <a href="/assets" className="text-blue-600 hover:underline">
            ← 返回资源广场
          </a>
        </div>
      </div>

      <div className="max-w-7xl mx-auto px-4 py-8">
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Left: Preview */}
          <div className="lg:col-span-2">
            <Card className="mb-6">
              {asset.asset_type === 'image' && asset.file_url && (
                <Image
                  src={asset.file_url}
                  alt={asset.title}
                  className="w-full"
                  preview
                />
              )}
              
              {asset.asset_type === 'video' && (
                <video
                  controls
                  className="w-full rounded-lg"
                  poster={asset.thumbnail_url || ''}
                >
                  <source src={asset.file_url} />
                  您的浏览器不支持视频
                </video>
              )}

              {asset.asset_type === 'audio' && (
                <div className="p-8 text-center">
                  <audio controls className="w-full">
                    <source src={asset.file_url} />
                    您的浏览器不支持音频
                  </audio>
                </div>
              )}

              {asset.asset_type === '3d' && (
                <div className="p-8 text-center bg-gray-100 rounded-lg">
                  <Text type="secondary">3D 模型预览 (待实现)</Text>
                  <p className="mt-2 text-sm text-gray-500">
                    文件格式：{asset.file_format}
                  </p>
                </div>
              )}

              {asset.asset_type === 'prompt' && (
                <div className="p-8">
                  <Title level={5}>AI 提示词</Title>
                  <Paragraph className="bg-gray-50 p-4 rounded">
                    {asset.prompt_used || '无提示词信息'}
                  </Paragraph>
                </div>
              )}
            </Card>

            {/* Description */}
            <Card title="资源详情">
              <Paragraph className="text-base leading-relaxed">
                {asset.description}
              </Paragraph>
              
              <div className="mt-6">
                <Text strong>标签：</Text>
                <div className="mt-2 flex gap-2">
                  {asset.tags?.map((tag: string, i: number) => (
                    <Tag key={i} color="blue">{tag}</Tag>
                  ))}
                </div>
              </div>

              <div className="mt-6">
                <Text strong>技术参数：</Text>
                <Descriptions column={2} className="mt-2">
                  <Descriptions.Item label="文件类型">{asset.asset_type}</Descriptions.Item>
                  <Descriptions.Item label="文件格式">{asset.file_format}</Descriptions.Item>
                  <Descriptions.Item label="文件大小">{(asset.file_size / 1024 / 1024).toFixed(2)} MB</Descriptions.Item>
                  <Descriptions.Item label="授权类型">
                    {asset.license_type === 'personal' && '个人使用'}
                    {asset.license_type === 'commercial' && '商业使用'}
                    {asset.license_type === 'exclusive' && '独家授权'}
                    {asset.license_type === 'free' && '免费开源'}
                  </Descriptions.Item>
                </Descriptions>
              </div>

              {asset.ai_model_used && (
                <div className="mt-6">
                  <Text strong>AI 模型：</Text>
                  <Text className="ml-2">{asset.ai_model_used}</Text>
                </div>
              )}
            </Card>
          </div>

          {/* Right: Info & Actions */}
          <div className="lg:col-span-1">
            <Card className="sticky top-24">
              <div className="mb-6">
                <Title level={3} className="!mb-2">{asset.title}</Title>
                <div className="flex items-center gap-2">
                  <Rate defaultValue={5} disabled value={asset.rating_avg / 2} />
                  <Text type="secondary">({asset.rating_count} 个评价)</Text>
                </div>
              </div>

              <div className="mb-6">
                <Text className="text-3xl font-bold text-green-600">
                  ¥{asset.price_credits} 积分
                </Text>
              </div>

              <Button
                type="primary"
                size="large"
                icon={<DownloadOutlined />}
                className="w-full mb-3"
                loading={downloading}
                onClick={handleDownload}
              >
                立即下载
              </Button>

              <div className="flex gap-2">
                <Button className="flex-1" icon={<HeartOutlined />}>
                  收藏
                </Button>
                <Button className="flex-1" icon={<ShareAltOutlined />}>
                  分享
                </Button>
              </div>

              <div className="mt-8 pt-8 border-t">
                <div className="flex items-center gap-3 mb-4">
                  <div className="w-12 h-12 rounded-full bg-blue-100 flex items-center justify-center">
                    <UserOutlined className="text-2xl text-blue-600" />
                  </div>
                  <div>
                    <Text className="block font-medium">
                      {asset.creator?.username || '创作者'}
                    </Text>
                    <Text type="secondary" className="text-sm">
                      Lv.{asset.creator?.creator_level || 1} 创作者
                    </Text>
                  </div>
                </div>

                <div className="grid grid-cols-3 gap-4 text-center">
                  <div>
                    <div className="text-lg font-bold">
                      {asset.download_count || 0}
                    </div>
                    <Text type="secondary" className="text-xs">下载</Text>
                  </div>
                  <div>
                    <div className="text-lg font-bold">
                      {asset.view_count || 0}
                    </div>
                    <Text type="secondary" className="text-xs">浏览</Text>
                  </div>
                  <div>
                    <div className="text-lg font-bold">
                      {new Date(asset.created_at).toLocaleDateString()}
                    </div>
                    <Text type="secondary" className="text-xs">上传</Text>
                  </div>
                </div>
              </div>
            </Card>
          </div>
        </div>

        {/* Related Assets */}
        <div className="mt-8">
          <Title level={4}>相关资源</Title>
          <Card>
            <Text type="secondary" className="text-center block py-8">
              暂无相关资源推荐
            </Text>
          </Card>
        </div>
      </div>
    </div>
  );
}
