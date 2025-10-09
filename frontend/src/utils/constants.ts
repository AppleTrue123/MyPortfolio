// 应用常量
export const APP_CONFIG = {
  name: 'MyPortfolio',
  description: '个人作品集网站',
  version: '1.0.0',
  author: 'Your Name',
} as const;

// API端点
export const API_ENDPOINTS = {
  projects: '/api/v1/public/projects',
  project: (id: string) => `/api/v1/public/projects/${id}`,
  profile: '/api/v1/public/profile',
  health: '/health',
} as const;

// 技术栈标签
export const TECH_STACK = [
  'TypeScript',
  'JavaScript',
  'React',
  'Next.js',
  'Go',
  'Gin',
  'Firebase',
  'Milvus',
  'Tailwind CSS',
  'Framer Motion',
] as const;

// 社交媒体平台
export const SOCIAL_PLATFORMS = [
  'github',
  'linkedin',
  'twitter',
  'email',
] as const;

// 分页配置
export const PAGINATION = {
  defaultPageSize: 10,
  maxPageSize: 50,
} as const;
