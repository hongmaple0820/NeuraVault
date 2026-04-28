export interface User {
  id: number;
  username: string;
  email: string;
  phone?: string;
  avatar_url?: string;
  bio?: string;
  user_type: string;
  creator_level: number;
  credit_balance: number;
  total_earned: number;
  total_downloaded: number;
  verification_status: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface Asset {
  id: number;
  creator_id: number;
  title: string;
  description: string;
  asset_type: string;
  category_id?: number;
  tags: string[];
  file_url: string;
  thumbnail_url?: string;
  preview_url?: string;
  file_size: number;
  file_format: string;
  price_credits: number;
  license_type: string;
  ai_model_used?: string;
  prompt_used?: string;
  download_count: number;
  view_count: number;
  rating_avg: number;
  rating_count: number;
  status: string;
  reject_reason?: string;
  created_at: string;
  updated_at: string;
}

export interface Category {
  id: number;
  name: string;
  parent_id?: number;
  icon_url?: string;
  sort_order: number;
}

export interface Transaction {
  id: number;
  user_id: number;
  type: string;
  amount: number;
  balance_before: number;
  balance_after: number;
  related_asset_id?: number;
  related_user_id?: number;
  description: string;
  created_at: string;
}

export interface Withdrawal {
  id: number;
  user_id: number;
  amount: number;
  fee: number;
  actual_amount: number;
  payment_method: string;
  account_info: any;
  status: string;
  processed_at?: string;
  reject_reason?: string;
  created_at: string;
}

export interface ApiResponse<T> {
  code: string;
  message: string;
  data?: T;
  timestamp: number;
}

export interface PageResponse<T> extends ApiResponse<T> {
  page: number;
  page_size: number;
  total: number;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  email: string;
  phone?: string;
  password: string;
}

export interface LoginResponse {
  user: User;
  tokens: {
    access_token: string;
    token_type: string;
    expires_in: number;
    refresh_token: string;
  };
}
