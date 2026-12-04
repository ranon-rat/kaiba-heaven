import type { Role } from "./roles.js";

export interface User {
  id: number;
  username: string;
  name: string;
  role_id: Role;
  role_name: string;
  profile_picture_url: string | null;
  profile_banner_url: string | null;
  public_key: string | null;
  disable: boolean;
  created_at: string;
}

export interface Music {
  id: number;
  title: string;
  subtitle: string;
  description: string;
  music_url: string;
  thumbnail_url: string;
  original_url: string;
  created_by: number | null;
  created_by_username: string | null;
  categories: string | null;
  keywords: string | null;
  created_at: string;
}

export interface Post {
  id: number;
  title: string;
  content: string;
  thumbnail_url: string | null;
  created_by: number | null;
  created_by_username: string | null;
  categories: string | null;
  keywords: string | null;
  created_at: string;
}

export interface Comment {
  id: number;
  user_id: number | null;
  username: string | null;
  content: string;
  created_at: string;
}

export interface Catkey {
  id: number;
  content: string;
  is_keyword: boolean;
}

export interface PasswordRequest {
  id: number;
  username: string;
  user_id: number;
  created_at: string;
  expires_at: string;
}

export interface KeyInfo {
  id: number;
  public_key: string | null;
  encrypted_private_key: string | null;
}
