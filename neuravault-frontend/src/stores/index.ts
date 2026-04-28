import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { UserProfile } from '@/services/auth';

interface UserState {
  user: UserProfile | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: (user: UserProfile) => void;
  logout: () => void;
  updateUser: (updates: Partial<UserProfile>) => void;
  setAuthenticated: (authenticated: boolean) => void;
  setLoading: (loading: boolean) => void;
}

export const useUserStore = create<UserState>()(
  persist(
    (set) => ({
      user: null,
      isAuthenticated: false,
      isLoading: true,

      login: (user) => set({ user, isAuthenticated: true, isLoading: false }),
      
      logout: () => set({ user: null, isAuthenticated: false, isLoading: false }),
      
      updateUser: (updates) =>
        set((state) => ({
          user: state.user ? { ...state.user, ...updates } : null,
        })),
      
      setAuthenticated: (authenticated) => set({ isAuthenticated: authenticated }),
      
      setLoading: (loading) => set({ isLoading: loading }),
    }),
    {
      name: 'user-storage',
      partialize: (state) => ({
        user: state.user,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
);

export const useCreditStore = create<{
  balance: number;
  totalEarned: number;
  updateBalance: (amount: number) => void;
  updateTotalEarned: (amount: number) => void;
}>((set) => ({
  balance: 0,
  totalEarned: 0,
  updateBalance: (amount) => set((state) => ({ balance: state.balance + amount })),
  updateTotalEarned: (amount) => set((state) => ({ totalEarned: state.totalEarned + amount })),
}));

export const useUploadStore = create<{
  isUploading: boolean;
  progress: number;
  setUploading: (uploading: boolean) => void;
  setProgress: (progress: number) => void;
}>((set) => ({
  isUploading: false,
  progress: 0,
  setUploading: (uploading) => set({ isUploading: uploading }),
  setProgress: (progress) => set({ progress }),
}));
