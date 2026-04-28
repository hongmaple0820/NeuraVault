import apiClient from './api';
import type { User, LoginRequest, RegisterRequest, LoginResponse } from '@/types';

export interface UserProfile {
  id: number;
  username: string;
  email: string;
  avatar_url?: string;
  bio?: string;
  user_type: string;
  credit_balance: number;
}

export const authService = {
  // 用户注册
  async register(data: RegisterRequest) {
    const response = await apiClient.post('/auth/register', data);
    return response.data;
  },

  // 用户登录
  async login(data: LoginRequest): Promise<LoginResponse> {
    const response = await apiClient.post('/auth/login', data);
    return response.data;
  },

  // 用户登出
  async logout() {
    const response = await apiClient.post('/auth/logout');
    return response.data;
  },

  // 刷新 Token
  async refreshToken(refreshToken: string) {
    const response = await apiClient.post('/auth/refresh', { refresh_token: refreshToken });
    return response.data;
  },

  // 获取个人 Profile
  async getProfile(): Promise<UserProfile> {
    const response = await apiClient.get('/users/profile');
    return response.data.data;
  },

  // 更新个人信息
  async updateProfile(data: Partial<UserProfile>) {
    const response = await apiClient.put('/users/profile', data);
    return response.data;
  },

  // 获取积分余额
  async getCredits() {
    const response = await apiClient.get('/users/credits');
    return response.data.data;
  },
};

export const assetService = {
  // 获取资源列表
  async getAssets(params?: {
    page?: number;
    pageSize?: number;
    type?: string;
    category?: number;
    sort?: string;
  }) {
    const response = await apiClient.get('/assets', { params });
    return response.data;
  },

  // 获取资源详情
  async getAsset(id: number) {
    const response = await apiClient.get(`/assets/${id}`);
    return response.data;
  },

  // 创建资源
  async createAsset(data: any) {
    const response = await apiClient.post('/assets', data);
    return response.data;
  },

  // 更新资源
  async updateAsset(id: number, data: any) {
    const response = await apiClient.put(`/assets/${id}`, data);
    return response.data;
  },

  // 删除资源
  async deleteAsset(id: number) {
    const response = await apiClient.delete(`/assets/${id}`);
    return response.data;
  },

  // 获取上传 URL
  async getUploadUrl(filename: string, contentType: string, assetType: string) {
    const response = await apiClient.post('/assets/upload-url', {
      filename,
      contentType,
      asset_type: assetType,
    });
    return response.data;
  },

  // 下载资源
  async downloadAsset(id: number) {
    const response = await apiClient.post(`/assets/${id}/download`);
    return response.data;
  },
};

export const transactionService = {
  // 获取交易记录
  async getTransactions(params?: { page?: number; type?: string }) {
    const response = await apiClient.get('/transactions', { params });
    return response.data;
  },

  // 购买积分
  async buyCredits(packageId: number) {
    const response = await apiClient.post('/credits/buy', { package_id: packageId });
    return response.data;
  },

  // 申请提现
  async withdraw(data: { amount: number; payment_method: string; account_info: any }) {
    const response = await apiClient.post('/withdrawals', data);
    return response.data;
  },

  // 获取提现记录
  async getWithdrawals() {
    const response = await apiClient.get('/withdrawals');
    return response.data;
  },

  // 获取收益统计
  async getEarnings() {
    const response = await apiClient.get('/earnings');
    return response.data;
  },
};
