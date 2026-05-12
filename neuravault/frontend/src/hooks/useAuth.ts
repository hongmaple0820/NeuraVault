'use client'

import { useRouter, usePathname } from 'next/navigation'
import { useUserStore } from '@/stores/user'
import { useEffect } from 'react'

export function useAuth() {
  const router = useRouter()
  const pathname = usePathname()
  const { isAuthenticated, user } = useUserStore()

  const requireAuth = () => {
    if (!isAuthenticated) {
      router.push(`/login?redirect=${encodeURIComponent(pathname)}`)
      return false
    }
    return true
  }

  const requireRole = (roles: string[]) => {
    if (!isAuthenticated || !user) {
      requireAuth()
      return false
    }
    
    if (!roles.includes(user.user_type)) {
      router.push('/unauthorized')
      return false
    }
    return true
  }

  return {
    isAuthenticated,
    user,
    requireAuth,
    requireRole,
  }
}
