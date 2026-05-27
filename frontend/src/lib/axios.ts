import axios from 'axios';
import type { AxiosError, AxiosResponse, InternalAxiosRequestConfig } from 'axios';
import type { ApiResponse, ApiError } from '../types/api';

const baseURL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

export const axiosInstance = axios.create({
  baseURL,
  headers: {
    'Content-Type': 'application/json',
  },
  withCredentials: true,
  timeout: 10000, // 10 seconds
});

// Request interceptor
axiosInstance.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => config,
  (error: AxiosError) => Promise.reject(error)
);

// Response interceptor
axiosInstance.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    // If the response is successful but API indicates failure
    if (!response.data.success) {
      return Promise.reject(response.data);
    }
    return response;
  },
  async (error: AxiosError<ApiError>) => {
    // If we have an API error response, return it directly
    if (error.response?.data) {
      // Handle 401 Unauthorized errors
      if (error.response.status === 401) {
        if (typeof window !== 'undefined') {
          window.dispatchEvent(new Event('unauthorized'));
        }
      }
      return Promise.reject(error.response.data);
    }

    // For network errors or other non-API errors, create an API error format
    const apiError: ApiError = {
      success: false,
      error: {
        code: 'NETWORK_ERROR',
        message: error.message || 'Network error occurred',
      },
    };
    return Promise.reject(apiError);
  }
);