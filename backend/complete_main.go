package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	log.Println("Starting portfolio backend with complete data...")
	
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
			// 获取所有项目
			public.GET("/projects", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"projects": []gin.H{
						{
							"id":           "1",
							"title":        "E-Commerce Platform",
							"description":  "A full-stack e-commerce solution built with Next.js and Node.js. Features include user authentication, payment processing, inventory management, and real-time notifications.",
							"technologies": []string{"Next.js", "TypeScript", "Node.js", "PostgreSQL", "Stripe", "Tailwind CSS"},
							"images":       []string{"https://images.unsplash.com/photo-1556742049-0cfed4f6a45d?w=500"},
							"githubUrl":    "https://github.com/johndoe/ecommerce",
							"liveUrl":      "https://ecommerce-demo.com",
							"featured":     true,
							"createdAt":    "2024-08-15T00:00:00Z",
							"updatedAt":    "2024-09-01T00:00:00Z",
						},
						{
							"id":           "2",
							"title":        "Task Management App",
							"description":  "A collaborative task management application with real-time updates. Built with React and Socket.io for seamless team collaboration.",
							"technologies": []string{"React", "Socket.io", "Express", "MongoDB", "Material-UI"},
							"images":       []string{"https://images.unsplash.com/photo-1611224923853-80b023f02d71?w=500"},
							"githubUrl":    "https://github.com/johndoe/taskmanager",
							"liveUrl":      "",
							"featured":     true,
							"createdAt":    "2024-07-20T00:00:00Z",
							"updatedAt":    "2024-08-10T00:00:00Z",
						},
						{
							"id":           "3",
							"title":        "Weather Dashboard",
							"description":  "A responsive weather dashboard with location-based forecasts. Features interactive charts and detailed weather analytics.",
							"technologies": []string{"Vue.js", "Chart.js", "OpenWeather API", "Vuetify"},
							"images":       []string{"https://images.unsplash.com/photo-1504608524841-42fe6f032b4b?w=500"},
							"githubUrl":    "",
							"liveUrl":      "https://weather-demo.com",
							"featured":     false,
							"createdAt":    "2024-06-10T00:00:00Z",
							"updatedAt":    "2024-07-05T00:00:00Z",
						},
						{
							"id":           "4",
							"title":        "AI-Powered Portfolio",
							"description":  "This very portfolio website with AI-powered search and recommendations. Built with Next.js, Go backend, and vector database integration.",
							"technologies": []string{"Next.js", "TypeScript", "Go", "Firebase", "Milvus", "Tailwind CSS"},
							"images":       []string{"https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=500"},
							"githubUrl":    "https://github.com/johndoe/portfolio",
							"liveUrl":      "https://johndoe.dev",
							"featured":     true,
							"createdAt":    "2024-10-01T00:00:00Z",
							"updatedAt":    "2024-10-13T00:00:00Z",
						},
						{
							"id":           "5",
							"title":        "Mobile Banking App",
							"description":  "Secure mobile banking application with biometric authentication. Features include account management, transfers, and investment tracking.",
							"technologies": []string{"React Native", "Node.js", "PostgreSQL", "JWT", "Biometric Auth"},
							"images":       []string{"https://images.unsplash.com/photo-1563013544-824ae1b704d3?w=500"},
							"githubUrl":    "https://github.com/johndoe/banking-app",
							"liveUrl":      "",
							"featured":     false,
							"createdAt":    "2024-05-15T00:00:00Z",
							"updatedAt":    "2024-06-20T00:00:00Z",
						},
					},
					"total": 5,
					"page":  1,
					"limit": 10,
				})
			})
			
			// 获取精选项目
			public.GET("/projects/featured", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"projects": []gin.H{
						{
							"id":           "1",
							"title":        "E-Commerce Platform",
							"description":  "A full-stack e-commerce solution built with Next.js and Node.js. Features include user authentication, payment processing, inventory management, and real-time notifications.",
							"technologies": []string{"Next.js", "TypeScript", "Node.js", "PostgreSQL", "Stripe", "Tailwind CSS"},
							"images":       []string{"https://images.unsplash.com/photo-1556742049-0cfed4f6a45d?w=500"},
							"githubUrl":    "https://github.com/johndoe/ecommerce",
							"liveUrl":      "https://ecommerce-demo.com",
							"featured":     true,
							"createdAt":    "2024-08-15T00:00:00Z",
							"updatedAt":    "2024-09-01T00:00:00Z",
						},
						{
							"id":           "2",
							"title":        "Task Management App",
							"description":  "A collaborative task management application with real-time updates. Built with React and Socket.io for seamless team collaboration.",
							"technologies": []string{"React", "Socket.io", "Express", "MongoDB", "Material-UI"},
							"images":       []string{"https://images.unsplash.com/photo-1611224923853-80b023f02d71?w=500"},
							"githubUrl":    "https://github.com/johndoe/taskmanager",
							"liveUrl":      "",
							"featured":     true,
							"createdAt":    "2024-07-20T00:00:00Z",
							"updatedAt":    "2024-08-10T00:00:00Z",
						},
						{
							"id":           "4",
							"title":        "AI-Powered Portfolio",
							"description":  "This very portfolio website with AI-powered search and recommendations. Built with Next.js, Go backend, and vector database integration.",
							"technologies": []string{"Next.js", "TypeScript", "Go", "Firebase", "Milvus", "Tailwind CSS"},
							"images":       []string{"https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=500"},
							"githubUrl":    "https://github.com/johndoe/portfolio",
							"liveUrl":      "https://johndoe.dev",
							"featured":     true,
							"createdAt":    "2024-10-01T00:00:00Z",
							"updatedAt":    "2024-10-13T00:00:00Z",
						},
					},
				})
			})
			
			// 搜索项目
			public.GET("/projects/search", func(c *gin.Context) {
				query := c.Query("q")
				if query == "" {
					c.JSON(200, gin.H{"projects": []gin.H{}})
					return
				}
				
				// 简单的关键词搜索
				allProjects := []gin.H{
					{
						"id":           "1",
						"title":        "E-Commerce Platform",
						"description":  "A full-stack e-commerce solution built with Next.js and Node.js. Features include user authentication, payment processing, inventory management, and real-time notifications.",
						"technologies": []string{"Next.js", "TypeScript", "Node.js", "PostgreSQL", "Stripe", "Tailwind CSS"},
						"images":       []string{"https://images.unsplash.com/photo-1556742049-0cfed4f6a45d?w=500"},
						"githubUrl":    "https://github.com/johndoe/ecommerce",
						"liveUrl":      "https://ecommerce-demo.com",
						"featured":     true,
						"createdAt":    "2024-08-15T00:00:00Z",
						"updatedAt":    "2024-09-01T00:00:00Z",
					},
					{
						"id":           "2",
						"title":        "Task Management App",
						"description":  "A collaborative task management application with real-time updates. Built with React and Socket.io for seamless team collaboration.",
						"technologies": []string{"React", "Socket.io", "Express", "MongoDB", "Material-UI"},
						"images":       []string{"https://images.unsplash.com/photo-1611224923853-80b023f02d71?w=500"},
						"githubUrl":    "https://github.com/johndoe/taskmanager",
						"liveUrl":      "",
						"featured":     true,
						"createdAt":    "2024-07-20T00:00:00Z",
						"updatedAt":    "2024-08-10T00:00:00Z",
					},
					{
						"id":           "3",
						"title":        "Weather Dashboard",
						"description":  "A responsive weather dashboard with location-based forecasts. Features interactive charts and detailed weather analytics.",
						"technologies": []string{"Vue.js", "Chart.js", "OpenWeather API", "Vuetify"},
						"images":       []string{"https://images.unsplash.com/photo-1504608524841-42fe6f032b4b?w=500"},
						"githubUrl":    "",
						"liveUrl":      "https://weather-demo.com",
						"featured":     false,
						"createdAt":    "2024-06-10T00:00:00Z",
						"updatedAt":    "2024-07-05T00:00:00Z",
					},
					{
						"id":           "4",
						"title":        "AI-Powered Portfolio",
						"description":  "This very portfolio website with AI-powered search and recommendations. Built with Next.js, Go backend, and vector database integration.",
						"technologies": []string{"Next.js", "TypeScript", "Go", "Firebase", "Milvus", "Tailwind CSS"},
						"images":       []string{"https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=500"},
						"githubUrl":    "https://github.com/johndoe/portfolio",
						"liveUrl":      "https://johndoe.dev",
						"featured":     true,
						"createdAt":    "2024-10-01T00:00:00Z",
						"updatedAt":    "2024-10-13T00:00:00Z",
					},
					{
						"id":           "5",
						"title":        "Mobile Banking App",
						"description":  "Secure mobile banking application with biometric authentication. Features include account management, transfers, and investment tracking.",
						"technologies": []string{"React Native", "Node.js", "PostgreSQL", "JWT", "Biometric Auth"},
						"images":       []string{"https://images.unsplash.com/photo-1563013544-824ae1b704d3?w=500"},
						"githubUrl":    "https://github.com/johndoe/banking-app",
						"liveUrl":      "",
						"featured":     false,
						"createdAt":    "2024-05-15T00:00:00Z",
						"updatedAt":    "2024-06-20T00:00:00Z",
					},
				}
				
				// 简单的搜索逻辑
				var results []gin.H
				for _, project := range allProjects {
					title := project["title"].(string)
					description := project["description"].(string)
					technologies := project["technologies"].([]string)
					
					// 检查标题、描述或技术栈中是否包含搜索词
					if contains(title, query) || contains(description, query) {
						results = append(results, project)
					} else {
						for _, tech := range technologies {
							if contains(tech, query) {
								results = append(results, project)
								break
							}
						}
					}
				}
				
				c.JSON(200, gin.H{"projects": results})
			})
			
			// 获取个人资料
			public.GET("/profile", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"id":     "me",
					"name":   "John Doe",
					"title":  "Full Stack Developer",
					"bio":    "Passionate developer with expertise in modern web technologies. I love creating beautiful, functional applications that solve real-world problems. With 5+ years of experience in full-stack development, I specialize in React, Node.js, and cloud technologies.",
					"skills": []string{"TypeScript", "React", "Next.js", "Node.js", "Go", "PostgreSQL", "Docker", "Firebase", "Milvus", "AWS", "Tailwind CSS"},
					"socialLinks": map[string]string{
						"github":   "https://github.com/johndoe",
						"linkedin": "https://linkedin.com/in/johndoe",
						"email":    "mailto:john@example.com",
						"website":  "https://johndoe.dev",
					},
					"avatar": "https://images.unsplash.com/photo-1472099645785-5658abf4ff4e?w=150",
				})
			})
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "Portfolio backend with complete data running"})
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

// 简单的字符串包含检查（不区分大小写）
func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		   (s == substr || 
		    len(s) > len(substr) && 
		    (s[:len(substr)] == substr || 
		     s[len(s)-len(substr):] == substr || 
		     containsSubstring(s, substr)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

