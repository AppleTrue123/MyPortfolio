package main

import (
	"log"
	"os"

	"portfolio-backend/internal/handlers"
	"portfolio-backend/internal/middleware"
	"portfolio-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// 初始化服务
	projectService := services.NewProjectService()
	profileService := services.NewProfileService()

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
		c.JSON(200, gin.H{"status": "ok"})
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
