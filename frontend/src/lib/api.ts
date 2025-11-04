const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
// Debug: log base URL once on module load
// Note: will be inlined at build time for static export
// eslint-disable-next-line no-console
console.log("[api] API_BASE_URL =", API_BASE_URL);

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

    const maxAttempts = 6;
    let attempt = 0;
    const backoff = (n: number) => Math.min(8000, 500 * Math.pow(2, n));

    // eslint-disable-next-line no-constant-condition
    while (true) {
      try {
        // eslint-disable-next-line no-console
        console.log(`[api] fetch → ${url} (attempt ${attempt + 1})`);
        const response = await fetch(url, config);
        if (!response.ok) {
          let errorMessage = `HTTP error! status: ${response.status}`;
          try {
            const errorData = await response.json();
            // @ts-ignore
            errorMessage =
              errorData?.message || errorData?.error || errorMessage;
          } catch {}

          if (
            [502, 503, 504, 522, 524].includes(response.status) &&
            attempt < maxAttempts
          ) {
            const delay = backoff(attempt);
            await new Promise((r) => setTimeout(r, delay));
            attempt++;
            continue;
          }
          throw new Error(errorMessage);
        }
        return await response.json();
      } catch (error) {
        const isNetworkError =
          error instanceof TypeError ||
          (error as any)?.message?.includes("Network error");
        if (isNetworkError && attempt < maxAttempts) {
          const delay = backoff(attempt);
          await new Promise((r) => setTimeout(r, delay));
          attempt++;
          continue;
        }
        console.error("API request failed:", error);
        if (isNetworkError) {
          throw new Error(
            "Network error: server may be waking up. Please wait and try again."
          );
        }
        throw error as Error;
      }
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
