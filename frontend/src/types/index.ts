// 项目相关类型
export interface Project {
  id: string;
  title: string;
  description: string;
  technologies: string[];
  images: string[];
  githubUrl?: string;
  liveUrl?: string;
  featured: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface CreateProjectRequest {
  title: string;
  description: string;
  technologies: string[];
  images: string[];
  githubUrl?: string;
  liveUrl?: string;
  featured: boolean;
}

export interface UpdateProjectRequest {
  title?: string;
  description?: string;
  technologies?: string[];
  images?: string[];
  githubUrl?: string;
  liveUrl?: string;
  featured?: boolean;
}

// 个人资料相关类型
export interface Profile {
  id: string;
  name: string;
  title: string;
  bio: string;
  skills: string[];
  socialLinks: {
    github?: string;
    linkedin?: string;
    twitter?: string;
    email?: string;
  };
  avatar?: string;
}

export interface UpdateProfileRequest {
  name?: string;
  title?: string;
  bio?: string;
  skills?: string[];
  socialLinks?: {
    github?: string;
    linkedin?: string;
    twitter?: string;
    email?: string;
  };
  avatar?: string;
}

// API响应类型
export interface ApiResponse<T> {
  data: T;
  message?: string;
  success: boolean;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  limit: number;
  hasMore: boolean;
}
