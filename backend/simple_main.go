package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("=== 开始启动后端 ===")

	// 1. 测试环境变量加载
	fmt.Println("1. 测试环境变量加载...")
	if err := godotenv.Load(); err != nil {
		fmt.Printf("   ❌ .env 文件加载失败: %v\n", err)
	} else {
		fmt.Println("   ✅ .env 文件加载成功")
	}

	// 2. 测试基本环境变量
	fmt.Println("2. 检查环境变量...")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("   PORT: %s\n", port)

	// 3. 测试 Gin 初始化
	fmt.Println("3. 测试 Gin 初始化...")
	r := gin.Default()
	fmt.Println("   ✅ Gin 初始化成功")

	// 4. 添加简单路由
	fmt.Println("4. 添加路由...")
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "简化版后端运行正常"})
	})

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "测试成功",
			"env_vars": gin.H{
				"PORT":                os.Getenv("PORT"),
				"FIREBASE_PROJECT_ID": os.Getenv("FIREBASE_PROJECT_ID"),
			},
		})
	})
	fmt.Println("   ✅ 路由添加成功")

	// 5. 启动服务器
	fmt.Printf("5. 启动服务器在端口 %s...\n", port)
	fmt.Println("=== 后端启动完成，等待请求 ===")

	if err := r.Run(":" + port); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
