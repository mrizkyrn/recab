import type { LoginRequest, RegisterRequest, AuthResponse, User } from '../types/auth';
import { isAxiosError } from 'axios';
import { apiClient } from '../lib/api-client';

class AuthService {
  private static instance: AuthService;

  private constructor() {}

  static getInstance(): AuthService {
    if (!AuthService.instance) {
      AuthService.instance = new AuthService();
    }
    return AuthService.instance;
  }

  async register(data: RegisterRequest): Promise<AuthResponse> {
    return apiClient.post<AuthResponse, RegisterRequest>('/auth/register', data);
  }

  async login(data: LoginRequest): Promise<AuthResponse> {
    return apiClient.post<AuthResponse, LoginRequest>('/auth/login', data);
  }

  async logout(): Promise<void> {
    await apiClient.post<void>('/auth/logout');
  }

  async getCurrentUser(): Promise<User | null> {
    try {
      return await apiClient.get<User>('/auth/me');
    } catch (error) {
      if (isAxiosError(error) && error.response?.status === 401) {
        return null;
      }
      throw error;
    }
  }
}

export const authService = AuthService.getInstance();
