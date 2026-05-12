/** @type {import('next').NextConfig} */
const nextConfig = {
  // 反向代理配置
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: 'http://localhost:8080/api/:path*',
      },
    ]
  },
  
  // 图片优化
  images: {
    domains: ['localhost', 'minio.neuravault.local'],
    remotePatterns: [
      {
        protocol: 'http',
        hostname: 'localhost',
        port: '9000',
      },
    ],
  },
  
  // 环境变量
  env: {
    NEXT_PUBLIC_API_URL: process.env.API_URL || '/api/v1',
    NEXT_PUBLIC_APP_URL: process.env.APP_URL || 'http://localhost:3000',
  },
}

module.exports = nextConfig
