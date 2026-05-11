'use client';

import React from 'react';
import { Result, Button } from 'antd';
import { useRouter } from 'next/navigation';

interface ErrorBoundaryProps {
  error?: Error;
  reset?: () => void;
  title?: string;
  description?: string;
}

export const ErrorBoundary: React.FC<ErrorBoundaryProps> = ({
  error,
  reset,
  title = '出错了',
  description,
}) => {
  const router = useRouter();

  const handleRetry = () => {
    if (reset) {
      reset();
    } else {
      router.refresh();
    }
  };

  return (
    <Result
      status="error"
      title={title}
      subTitle={description || error?.message || '请稍后重试'}
      extra={[
        <Button type="primary" key="retry" onClick={handleRetry}>
          重试
        </Button>,
        <Button key="home" onClick={() => router.push('/')}>
          返回首页
        </Button>,
      ]}
    />
  );
};

interface ErrorDisplayProps {
  message?: string;
  onRetry?: () => void;
  showRetry?: boolean;
}

export const ErrorDisplay: React.FC<ErrorDisplayProps> = ({
  message = '加载失败',
  onRetry,
  showRetry = true,
}) => {
  return (
    <div style={{
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center',
      justifyContent: 'center',
      padding: '40px',
      minHeight: '300px',
    }}>
      <Result
        status="500"
        title="500"
        subTitle={message}
        extra={showRetry && onRetry && (
          <Button type="primary" onClick={onRetry}>
            重试
          </Button>
        )}
      />
    </div>
  );
};

export default ErrorBoundary;
