'use client'

import { useState } from 'react'
import { Form, Input, Button, Select, Upload, message, Progress } from 'antd'
import { UploadOutlined } from '@ant-design/icons'
import { useRouter } from 'next/navigation'
import api from '@/services/api'

const { TextArea } = Input

interface AssetUploaderProps {
  assetType: string
  onUploadComplete: (url: string) => void
}

const AssetUploader: React.FC<AssetUploaderProps> = ({ assetType, onUploadComplete }) => {
  const [uploading, setUploading] = useState(false)
  const [progress, setProgress] = useState(0)

  const uploadProps = {
    name: 'file',
    action: '/api/v1/assets/upload',
    showUploadList: false,
    beforeUpload: (file: File) => {
      // 验证文件类型
      const allowedTypes: Record<string, string[]> = {
        image: ['image/jpeg', 'image/png', 'image/gif', 'image/webp'],
        video: ['video/mp4', 'video/quicktime', 'video/webm'],
        audio: ['audio/mpeg', 'audio/wav', 'audio/flac'],
        '3d': ['model/obj', 'model/gltf+json', 'model/gltf-binary'],
        prompt: ['text/plain', 'application/json'],
      }

      const maxSizes: Record<string, number> = {
        image: 50 * 1024 * 1024,
        video: 500 * 1024 * 1024,
        audio: 50 * 1024 * 1024,
        '3d': 200 * 1024 * 1024,
        prompt: 1 * 1024 * 1024,
      }

      if (!allowedTypes[assetType]?.includes(file.type)) {
        message.error('文件类型不支持')
        return false
      }

      if (file.size > (maxSizes[assetType] || 50 * 1024 * 1024)) {
        message.error('文件过大')
        return false
      }

      return true
    },
    onChange: (info: any) => {
      if (info.file.status === 'uploading') {
        setUploading(true)
        return
      }
      if (info.file.status === 'done') {
        setUploading(false)
        if (info.file.response.code === 'OK') {
          onUploadComplete(info.file.response.data.url)
          message.success('上传成功')
        } else {
          message.error('上传失败')
        }
      }
      if (info.file.status === 'error') {
        setUploading(false)
        message.error('上传失败')
      }
    },
    onProgress: (percent: any) => {
      setProgress(percent.percent)
    },
  }

  return (
    <div className="space-y-4">
      <Upload.Dragger {...uploadProps}>
        <p className="ant-upload-drag-icon">
          <UploadOutlined />
        </p>
        <p className="ant-upload-text">点击或拖拽文件到此区域上传</p>
        <p className="ant-upload-hint">
          支持的文件类型根据选择的资源类型而定
        </p>
      </Upload.Dragger>
      {uploading && <Progress percent={progress} />}
    </div>
  )
}

export default function UploadAssetPage() {
  const router = useRouter()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [uploadedFileUrl, setUploadedFileUrl] = useState<string>('')

  const onFinish = async (values: any) => {
    if (!uploadedFileUrl) {
      message.error('请先上传文件')
      return
    }

    setLoading(true)
    try {
      const response = await api.post('/assets', {
        ...values,
        file_url: uploadedFileUrl,
      })

      if (response.data.code === 'OK') {
        message.success('资源创建成功，等待审核')
        router.push('/dashboard/assets')
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '创建失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-3xl mx-auto px-4">
        <h1 className="text-3xl font-bold text-gray-900 mb-8">上传资源</h1>

        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          className="bg-white p-6 rounded-lg shadow-md"
        >
          <Form.Item
            label="资源类型"
            name="asset_type"
            rules={[{ required: true, message: '请选择资源类型' }]}
          >
            <Select placeholder="选择资源类型">
              <Select.Option value="image">图片</Select.Option>
              <Select.Option value="video">视频</Select.Option>
              <Select.Option value="audio">音频</Select.Option>
              <Select.Option value="3d">3D 模型</Select.Option>
              <Select.Option value="prompt">提示词</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="文件上传"
            required
          >
            <AssetUploader 
              assetType={form.getFieldValue('asset_type') || 'image'}
              onUploadComplete={setUploadedFileUrl}
            />
          </Form.Item>

          <Form.Item
            label="标题"
            name="title"
            rules={[
              { required: true, message: '请输入标题' },
              { min: 5, max: 100, message: '标题长度 5-100 个字符' }
            ]}
          >
            <Input placeholder="请输入资源标题" />
          </Form.Item>

          <Form.Item
            label="描述"
            name="description"
            rules={[
              { required: true, message: '请输入描述' },
              { min: 10, max: 1000, message: '描述长度 10-1000 个字符' }
            ]}
          >
            <TextArea rows={4} placeholder="请详细描述您的资源" />
          </Form.Item>

          <Form.Item
            label="标签"
            name="tags"
            rules={[
              { required: true, message: '请输入标签' },
              { min: 3, message: '至少输入 3 个标签' }
            ]}
            help="用逗号分隔多个标签"
          >
            <Input placeholder="例如：AI 生成，风景，高质量" />
          </Form.Item>

          <Form.Item
            label="积分价格"
            name="price_credits"
            rules={[{ required: true, type: 'number', min: 1, message: '请输入有效价格' }]}
          >
            <Input type="number" placeholder="设置积分价格" addonAfter="积分" />
          </Form.Item>

          <Form.Item
            label="授权类型"
            name="license_type"
            rules={[{ required: true, message: '请选择授权类型' }]}
          >
            <Select placeholder="选择授权类型">
              <Select.Option value="personal">个人使用</Select.Option>
              <Select.Option value="commercial">商业使用</Select.Option>
              <Select.Option value="exclusive">独家授权</Select.Option>
              <Select.Option value="free">免费开源</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="使用的 AI 模型"
            name="ai_model_used"
          >
            <Input placeholder="例如：Midjourney, Stable Diffusion, DALL-E 3" />
          </Form.Item>

          <Form.Item>
            <Button 
              type="primary" 
              htmlType="submit" 
              loading={loading}
              disabled={!uploadedFileUrl}
              block
              size="large"
            >
              提交审核
            </Button>
          </Form.Item>
        </Form>
      </div>
    </div>
  )
}
