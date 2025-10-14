package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	log.Println("Starting portfolio backend (no Firebase)...")

	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	} else {
		log.Println(".env file loaded successfully")
	}

	// 设置路由
	r := gin.Default()

	// 中间件
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 公开路由
		public := api.Group("/public")
		{
			public.GET("/projects", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"projects": []gin.H{
						{
							"id":           "1",
							"title":        "测试项目",
							"description":  "这是一个测试项目",
							"technologies": []string{"Go", "Gin"},
							"featured":     true,
						},
					},
					"total": 1,
					"page":  1,
					"limit": 10,
				})
			})

			public.GET("/projects/featured", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"projects": []gin.H{
						{
							"id":           "1",
							"title":        "精选项目",
							"description":  "这是一个精选项目",
							"technologies": []string{"Go", "Gin"},
							"featured":     true,
						},
					},
				})
			})

			public.GET("/profile", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"id":     "me",
					"name":   "John Doe",
					"title":  "Full Stack Developer",
					"bio":    "测试开发者",
					"skills": []string{"Go", "Gin", "TypeScript"},
					"socialLinks": map[string]string{
						"github":   "https://github.com/johndoe",
						"linkedin": "https://linkedin.com/in/johndoe",
						"email":    "mailto:john@example.com",
					},
					"avatar": "https://images.unsplash.com/photo-1472099645785-5658abf4ff4e?w=150",
				})
			})
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "无 Firebase 版本运行正常"})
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
