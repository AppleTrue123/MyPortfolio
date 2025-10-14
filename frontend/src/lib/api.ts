const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export interface ApiResponse<T> {
  data: T;
  total: number;
  page: number;
  limit: number;
  hasMore: boolean;
}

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

export interface Profile {
  id: string;
  name: string;
  title: string;
  bio: string;
  skills: string[];
  socialLinks: {
    github?: string;
    linkedin?: string;
    email?: string;
    website?: string;
  };
  avatar: string;
}

class ApiClient {
  private baseURL: string;

  constructor(baseURL: string) {
    this.baseURL = baseURL;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseURL}${endpoint}`;

    const config: RequestInit = {
      headers: {
        "Content-Type": "application/json",
        ...options.headers,
      },
      ...options,
    };

    try {
      const response = await fetch(url, config);

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      return await response.json();
    } catch (error) {
      console.error("API request failed:", error);
      throw error;
    }
  }

  // 获取项目列表
  async getProjects(page = 1, limit = 10): Promise<ApiResponse<Project[]>> {
    return this.request<ApiResponse<Project[]>>(
      `/api/v1/public/projects?page=${page}&limit=${limit}`
    );
  }

  // 获取精选项目
  async getFeaturedProjects(): Promise<Project[]> {
    const response = await this.request<{ projects: Project[] }>(
      "/api/v1/public/projects/featured"
    );
    return response.projects;
  }

  // 获取单个项目
  async getProject(id: string): Promise<Project> {
    return this.request<Project>(`/api/v1/public/projects/${id}`);
  }

  // 获取个人资料
  async getProfile(): Promise<Profile> {
    return this.request<Profile>("/api/v1/public/profile");
  }

  // 健康检查
  async healthCheck(): Promise<{ status: string }> {
    return this.request<{ status: string }>("/health");
  }
}

export const apiClient = new ApiClient(API_BASE_URL);
