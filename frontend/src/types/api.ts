export interface ValidationError {
  field: string;
  value: string;
  tag: string;
  message: string;
}

export interface ApiErrorDetails {
  code: string;
  message: string;
  details?: string;
  validation_errors?: ValidationError[];
}

export interface ApiError {
  success: false;
  error: ApiErrorDetails;
}

export interface ApiSuccess<T = unknown> {
  success: true;
  message: string;
  data: T;
}

export type ApiResponse<T = unknown> = ApiSuccess<T> | ApiError;

export interface PaginatedResponse<T> {
  entries: T[];
  totalData: number;
  totalPage: number;
}

// Type guards
export const isApiError = (response: ApiResponse): response is ApiError => !response.success;
export const isApiSuccess = <T>(response: ApiResponse<T>): response is ApiSuccess<T> => response.success;