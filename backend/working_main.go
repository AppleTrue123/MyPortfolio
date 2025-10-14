package main

import (
	"context"
	"log"
	"os"
	"time"

	"portfolio-backend/internal/handlers"
	"portfolio-backend/internal/middleware"
	"portfolio-backend/internal/repository"
	"portfolio-backend/internal/services"
	"portfolio-backend/internal/vector"
	fbcli "portfolio-backend/pkg/firebase"

	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	log.Println("Starting portfolio backend...")

	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	} else {
		log.Println(".env file loaded successfully")
	}

	// 初始化 Firebase (带超时)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("正在初始化 Firebase...")
	fbApp, err := fbcli.NewApp(ctx)
	if err != nil {
		log.Printf("firebase init failed: %v", err)
		log.Println("继续使用模拟数据...")
		fbApp = nil
	} else {
		log.Println("Firebase 初始化成功")
	}

	var fsClient *firestore.Client
	if fbApp != nil {
		log.Println("正在初始化 Firestore...")
		fsCtx, fsCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer fsCancel()

		if c, err := fbApp.Firestore(fsCtx); err == nil {
			fsClient = c
			defer fsClient.Close()
			log.Println("Firestore 初始化成功")
		} else {
			log.Printf("firestore init failed: %v", err)
			log.Println("继续使用模拟数据...")
		}
	}

	var projectService *services.ProjectService
	var profileService *services.ProfileService
	if fsClient != nil {
		log.Println("使用 Firebase 数据源...")
		r := repository.NewFirebaseRepo(fsClient)
		projectService = services.NewProjectService(r)
		profileService = services.NewProfileService(r)
	} else {
		log.Println("使用模拟数据源...")
		// 退化处理：无 Firestore 时返回空数据（handlers 已有占位）
		projectService = services.NewProjectService(nil)
		profileService = services.NewProfileService(nil)
	}

	// 初始化 Milvus（可选）
	var milvusClient *vector.MilvusClient
	var embedder *vector.EmbedderStub
	if mc, err := vector.NewMilvusClient(ctx); err == nil {
		milvusClient = mc
		_ = mc.EnsureCollection(ctx, vector.DefaultDim)
		embedder = vector.NewEmbedderStub()
		defer mc.Close()
		log.Println("Milvus 初始化成功")
	} else {
		log.Printf("milvus init skipped: %v", err)
	}
	if projectService != nil && milvusClient != nil && embedder != nil {
		projectService = projectService.WithVector(milvusClient, embedder)
	}

	// 设置路由
	r := gin.Default()

	// 中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 公开路由
		public := api.Group("/public")
		{
			public.GET("/projects", handlers.GetProjects(projectService))
			public.GET("/projects/featured", handlers.GetFeaturedProjects(projectService))
			public.GET("/projects/search", handlers.SearchProjects(projectService))
			public.GET("/projects/:id", handlers.GetProject(projectService))
			public.GET("/profile", handlers.GetProfile(profileService))
		}

		// 受保护的路由
		protected := api.Group("/admin")
		protected.Use(middleware.AuthRequired())
		{
			protected.POST("/projects", handlers.CreateProject(projectService))
			protected.PUT("/projects/:id", handlers.UpdateProject(projectService))
			protected.DELETE("/projects/:id", handlers.DeleteProject(projectService))
			protected.PUT("/profile", handlers.UpdateProfile(profileService))
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "后端运行正常"})
	})

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
