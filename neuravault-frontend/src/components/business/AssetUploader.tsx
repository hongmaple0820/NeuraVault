'use client';

import { Upload, message, Button } from 'antd';
import { UploadOutlined } from '@ant-design/icons';
import { useUpload } from '@/hooks/useUpload';
import type { UploadProps } from 'antd';

interface AssetUploaderProps {
  assetType: 'image' | 'video' | 'audio' | '3d' | 'prompt';
  onUploadComplete: (fileUrl: string) => void;
  maxCount?: number;
  multiple?: boolean;
}

export const AssetUploader: React.FC<AssetUploaderProps> = ({
  assetType,
  onUploadComplete,
  maxCount = 1,
  multiple = false,
}) => {
  const { uploadFile, isUploading, progress, reset } = useUpload();

  const getAcceptTypes = (type: string) => {
    const types: Record<string, string> = {
      image: 'image/*',
      video: 'video/*',
      audio: 'audio/*',
      '3d': '.obj,.fbx,.gltf,.glb,.stl',
      prompt: '.txt,.json',
    };
    return types[type] || '*';
  };

  const uploadProps: UploadProps = {
    maxCount,
    multiple,
    accept: getAcceptTypes(assetType),
    showUploadList: true,
    customRequest: async ({ file, onSuccess, onError }: any) => {
      const result = await uploadFile(file as File, assetType);
      if (result.success && result.file_url) {
        onUploadComplete(result.file_url);
        onSuccess(result);
      } else {
        onError(new Error(result.error || 'Upload failed'));
      }
    },
    onRemove: () => {
      reset();
    },
  };

  return (
    <Upload {...uploadProps}>
      <Button
        type="primary"
        icon={<UploadOutlined />}
        loading={isUploading}
        disabled={isUploading}
      >
        {isUploading ? `上传中... ${progress}%` : '选择文件'}
      </Button>
    </Upload>
  );
};
