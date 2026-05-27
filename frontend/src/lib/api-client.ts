import type { AxiosResponse } from 'axios';
import type { ApiResponse, ApiSuccess } from '../types/api';
import { axiosInstance } from './axios';

export class ApiClient {
  private static instance: ApiClient;

  private constructor() {}

  static getInstance(): ApiClient {
    if (!ApiClient.instance) {
      ApiClient.instance = new ApiClient();
    }
    return ApiClient.instance;
  }

  // Generic request methods
  async get<T>(url: string): Promise<T> {
    const response: AxiosResponse<ApiSuccess<T>> = await axiosInstance.get(url);
    return response.data.data;
  }

  async post<T, D = unknown>(url: string, data?: D): Promise<T> {
    const response: AxiosResponse<ApiSuccess<T>> = await axiosInstance.post(url, data);
    return response.data.data;
  }

  async put<T, D = unknown>(url: string, data?: D): Promise<T> {
    const response: AxiosResponse<ApiSuccess<T>> = await axiosInstance.put(url, data);
    return response.data.data;
  }

  async patch<T, D = unknown>(url: string, data?: D): Promise<T> {
    const response: AxiosResponse<ApiSuccess<T>> = await axiosInstance.patch(url, data);
    return response.data.data;
  }

  async delete<T>(url: string): Promise<T> {
    const response: AxiosResponse<ApiSuccess<T>> = await axiosInstance.delete(url);
    return response.data.data;
  }

  // Raw response methods (when you need access to the full response)
  async getRaw<T>(url: string): Promise<AxiosResponse<ApiResponse<T>>> {
    return axiosInstance.get(url);
  }

  async postRaw<T, D = unknown>(url: string, data?: D): Promise<AxiosResponse<ApiResponse<T>>> {
    return axiosInstance.post(url, data);
  }
}

export const apiClient = ApiClient.getInstance();
