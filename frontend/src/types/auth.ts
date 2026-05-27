export interface User {
  id: number;
  username: string;
  full_name: string;
  created_at: string;
  updated_at: string;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  full_name: string;
  password: string;
}

export interface AuthResponse {
  user: User;
}
