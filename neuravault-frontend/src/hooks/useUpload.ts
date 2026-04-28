'use client';

import { useState, useCallback } from 'react';
import apiClient from '@/services/api';

interface UploadOptions {
  filename: string;
  contentType: string;
  assetType: 'image' | 'video' | 'audio' | '3d' | 'prompt';
}

export function useUpload() {
  const [isUploading, setIsUploading] = useState(false);
  const [progress, setProgress] = useState(0);
  const [error, setError] = useState<string | null>(null);

  // 获取上传 URL
  const getUploadUrl = useCallback(async (options: UploadOptions) => {
    const response = await apiClient.post('/assets/upload-url', {
      filename: options.filename,
      content_type: options.contentType,
      asset_type: options.assetType,
    });
    return response.data.data;
  }, []);

  // 上传文件
  const uploadFile = useCallback(async (file: File, assetType: string) => {
    setIsUploading(true);
    setProgress(0);
    setError(null);

    try {
      // 1. 获取预签名上传 URL
      const { upload_url, file_url } = await getUploadUrl({
        filename: file.name,
        contentType: file.type,
        assetType: assetType as any,
      });

      // 2. 直接上传到对象存储
      await apiClient.put(upload_url, file, {
        headers: {
          'Content-Type': file.type,
        },
        onUploadProgress: (progressEvent) => {
          const percent = Math.round((progressEvent.loaded * 100) / (progressEvent.total || 1));
          setProgress(percent);
        },
      });

      // 3. 返回文件 URL
      return { file_url, success: true };
    } catch (err: any) {
      setError(err.message || 'Upload failed');
      return { file_url: null, success: false, error: err.message };
    } finally {
      setIsUploading(false);
    }
  }, [getUploadUrl]);

  // 批量上传
  const uploadMultiple = useCallback(async (files: File[], assetType: string) => {
    const results = await Promise.all(
      files.map(file => uploadFile(file, assetType))
    );
    return results;
  }, [uploadFile]);

  return {
    isUploading,
    progress,
    error,
    uploadFile,
    uploadMultiple,
    reset: () => {
      setIsUploading(false);
      setProgress(0);
      setError(null);
    },
  };
}
