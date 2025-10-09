import api from './api';
import { Project, CreateProjectRequest, UpdateProjectRequest, PaginatedResponse } from '@/types';

export const projectService = {
  // 获取所有项目
  async getProjects(page = 1, limit = 10): Promise<PaginatedResponse<Project>> {
    const response = await api.get(`/api/v1/public/projects?page=${page}&limit=${limit}`);
    return response.data;
  },

  // 获取单个项目
  async getProject(id: string): Promise<Project> {
    const response = await api.get(`/api/v1/public/projects/${id}`);
    return response.data;
  },

  // 创建项目 (需要认证)
  async createProject(data: CreateProjectRequest): Promise<Project> {
    const response = await api.post('/api/v1/admin/projects', data);
    return response.data;
  },

  // 更新项目 (需要认证)
  async updateProject(id: string, data: UpdateProjectRequest): Promise<Project> {
    const response = await api.put(`/api/v1/admin/projects/${id}`, data);
    return response.data;
  },

  // 删除项目 (需要认证)
  async deleteProject(id: string): Promise<void> {
    await api.delete(`/api/v1/admin/projects/${id}`);
  },

  // 搜索项目
  async searchProjects(query: string): Promise<Project[]> {
    const response = await api.get(`/api/v1/public/projects/search?q=${encodeURIComponent(query)}`);
    return response.data;
  },

  // 获取精选项目
  async getFeaturedProjects(): Promise<Project[]> {
    const response = await api.get('/api/v1/public/projects/featured');
    return response.data;
  },
};
