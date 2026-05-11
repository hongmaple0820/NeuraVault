import { create } from 'zustand'
import { persist } from 'zustand/middleware'

export interface User {
  id: number
  username: string
  email: string
  avatar_url?: string
  user_type: 'user' | 'creator' | 'vip' | 'admin'
  creator_level?: number
  credit_balance: number
  verification_status: 'unverified' | 'pending' | 'verified'
}

interface UserStore {
  user: User | null
  isAuthenticated: boolean
  login: (token: string, user: User) => void
  logout: () => void
  updateCreditBalance: (amount: number) => void
}

export const useUserStore = create<UserStore>()(
  persist(
    (set) => ({
      user: null,
      isAuthenticated: false,
      
      login: (token, user) => {
        if (typeof window !== 'undefined') {
          localStorage.setItem('token', token)
        }
        set({ user, isAuthenticated: true })
      },
      
      logout: () => {
        if (typeof window !== 'undefined') {
          localStorage.removeItem('token')
        }
        set({ user: null, isAuthenticated: false })
      },
      
      updateCreditBalance: (amount) =>
        set((state) => ({
          user: state.user
            ? { ...state.user, credit_balance: state.user.credit_balance + amount }
            : null,
        })),
    }),
    { name: 'user-storage' }
  )
)
