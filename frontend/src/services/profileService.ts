import api from './api';
import { Profile, UpdateProfileRequest } from '@/types';

export const profileService = {
  // 获取个人资料
  async getProfile(): Promise<Profile> {
    const response = await api.get('/api/v1/public/profile');
    return response.data;
  },

  // 更新个人资料 (需要认证)
  async updateProfile(data: UpdateProfileRequest): Promise<Profile> {
    const response = await api.put('/api/v1/admin/profile', data);
    return response.data;
  },
};
