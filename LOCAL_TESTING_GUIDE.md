# 本地测试指南

## 前置条件检查

### 1. 环境变量配置

确保 `backend/.env` 文件已创建并包含：

```env
# Firebase 配置
FIREBASE_PROJECT_ID=your-project-id
FIREBASE_PRIVATE_KEY_ID=your-private-key-id
FIREBASE_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----\nyour-private-key\n-----END PRIVATE KEY-----\n"
FIREBASE_CLIENT_EMAIL=your-service-account@your-project.iam.gserviceaccount.com
FIREBASE_CLIENT_ID=your-client-id
FIREBASE_AUTH_URI=https://accounts.google.com/o/oauth2/auth
FIREBASE_TOKEN_URI=https://oauth2.googleapis.com/token

# Milvus 配置（可选）
MILVUS_HOST=localhost
MILVUS_PORT=19530

# 其他配置
PORT=8080
GIN_MODE=debug
JWT_SECRET=your-jwt-secret
```

### 2. Firebase 数据准备

在 Firebase Console 中创建：

- 集合 `profile` → 文档 `me`（包含 name, title, bio, skills[], socialLinks{}）
- 集合 `projects` → 多个文档（包含 id, title, description, technologies[], featured, createdAt, updatedAt）

## 测试步骤

### 1. 启动 Milvus（可选）

```bash
# 在项目根目录
docker-compose up -d milvus etcd minio
```

### 2. 启动后端

```bash
cd backend
go run cmd/main.go
```

**期望输出：**

- 无 "firebase init failed" 错误
- 无 "firestore init failed" 错误
- 可能看到 "milvus init skipped"（如果未启动 Milvus）
- "Server starting on port 8080"

### 3. 启动前端（可选）

```bash
cd frontend
npm install
npm run dev
```

### 4. 使用 Bruno 测试 API

#### 健康检查

- 运行 `Health Check → health-check.bru`
- 期望：200 OK, `{"status": "ok"}`

#### 项目列表

- 运行 `Projects → Get All Projects → get-all-projects.bru`
- 期望：200 OK, 分页结构 `{data: [], total: 0, page: 1, limit: 10, hasMore: false}`

#### 精选项目

- 运行 `Projects → Get Featured → get-featured-projects.bru`
- 期望：200 OK, 数组格式，包含 `featured: true` 的项目

#### 项目搜索

- 运行 `Projects → Search → search-projects.bru`
- 期望：200 OK, 数组格式，包含匹配的项目

#### 个人资料

- 运行 `Profile → Get Profile → get-profile.bru`
- 期望：200 OK, 包含完整个人资料对象

### 5. 浏览器测试（如果启动了前端）

访问 `http://localhost:3000`，检查：

- 页面正常加载
- 无控制台错误
- 数据正确显示

## 故障排除

### Firebase 连接问题

- 检查 `.env` 文件中的 Firebase 配置
- 确认私钥格式正确（换行用 `\n`）
- 检查 Firebase 项目是否启用了 Firestore

### Milvus 连接问题

- 确认 Docker 容器正在运行：`docker ps`
- 检查端口 19530 是否被占用
- 查看 Milvus 日志：`docker logs portfolio_milvus`

### 数据问题

- 检查 Firestore 中是否有测试数据
- 确认字段名与代码模型匹配
- 检查 Firestore 安全规则是否允许读取

## 下一步

测试通过后，可以：

1. 部署到 Fly.io（后端）
2. 部署到 Cloudflare Pages（前端）
3. 设置生产环境变量
4. 添加更多测试数据

