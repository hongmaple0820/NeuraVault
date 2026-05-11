'use client'

import { useUserStore } from '@/stores/user'
import { useEffect } from 'react'
import { useRouter } from 'next/navigation'

export default function DashboardPage() {
  const router = useRouter()
  const { user, isAuthenticated } = useUserStore()

  useEffect(() => {
    if (!isAuthenticated) {
      router.push('/login')
    }
  }, [isAuthenticated, router])

  if (!isAuthenticated || !user) {
    return null
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="px-4 py-6 sm:px-0">
          <h1 className="text-2xl font-bold text-gray-900">
            欢迎，{user.username}
          </h1>
          
          <div className="mt-6 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
            <div className="bg-white overflow-hidden shadow rounded-lg">
              <div className="px-4 py-5 sm:p-6">
                <dt className="text-sm font-medium text-gray-500 truncate">
                  积分余额
                </dt>
                <dd className="mt-1 text-3xl font-semibold text-blue-600">
                  {user.credit_balance}
                </dd>
              </div>
            </div>

            <div className="bg-white overflow-hidden shadow rounded-lg">
              <div className="px-4 py-5 sm:p-6">
                <dt className="text-sm font-medium text-gray-500 truncate">
                  累计收益
                </dt>
                <dd className="mt-1 text-3xl font-semibold text-green-600">
                  ¥{user.total_earned?.toFixed(2) || '0.00'}
                </dd>
              </div>
            </div>

            <div className="bg-white overflow-hidden shadow rounded-lg">
              <div className="px-4 py-5 sm:p-6">
                <dt className="text-sm font-medium text-gray-500 truncate">
                  累计下载
                </dt>
                <dd className="mt-1 text-3xl font-semibold text-purple-600">
                  {user.total_downloaded || 0}
                </dd>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
