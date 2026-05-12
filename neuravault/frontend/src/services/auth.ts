import api from './api'

export interface LoginParams {
  email: string
  password: string
}

export interface RegisterParams {
  username: string
  email: string
  password: string
}

export interface AuthResponse {
  token: string
  user: {
    id: number
    username: string
    email: string
    user_type: string
    creator_level: number
    credit_balance: number
    verification_status: string
  }
}

export const authService = {
  login: async (params: LoginParams): Promise<AuthResponse> => {
    const response = await api.post('/auth/login', params)
    return response.data.data
  },

  register: async (params: RegisterParams): Promise<AuthResponse> => {
    const response = await api.post('/auth/register', params)
    return response.data.data
  },

  logout: async (): Promise<void> => {
    await api.post('/auth/logout')
  },

  refreshToken: async (): Promise<string> => {
    const response = await api.post('/auth/refresh')
    return response.data.data.token
  },
}
