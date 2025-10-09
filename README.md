# MyPortfolio - 个人作品集网站

一个使用 TypeScript、JavaScript 和 Go 构建的现代化作品集网站。

## 技术栈

### 前端

- **Next.js 14** - React 框架
- **TypeScript** - 类型安全
- **Tailwind CSS** - 样式框架
- **Framer Motion** - 动画库
- **Cloudflare Pages** - 部署平台

### 后端

- **Go** - 编程语言
- **Gin** - Web 框架
- **JWT** - 身份验证
- **Fly.io** - 部署平台

### 数据存储

- **Firebase** - 实时数据库和文件存储
- **Milvus** - 向量数据库
- **Firebase Authentication** - 用户认证

### 开发工具

- **Bruno** - API 测试工具

## 项目结构

```
MyPortfolio/
├── frontend/                 # Next.js 前端
├── backend/                  # Go 后端
├── database/                 # 数据库相关文件
├── docker-compose.yml        # 开发环境容器
└── README.md
```

## 开发环境设置

### 前置要求

- Node.js 18+
- Go 1.21+
- Docker (可选)
- Bruno (API 测试)

### 快速开始

1. 克隆项目

```bash
git clone <repository-url>
cd MyPortfolio
```

2. 启动开发环境

```bash
# 使用 Docker Compose
docker-compose up -d

# 或分别启动
cd frontend && npm install && npm run dev
cd backend && go mod tidy && go run cmd/main.go
```

## 部署

- **前端**: Cloudflare Pages
- **后端**: Fly.io

## 许可证

MIT License
