package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("=== 开始调试后端 ===")

	// 1. 环境变量
	fmt.Println("1. 加载环境变量...")
	if err := godotenv.Load(); err != nil {
		fmt.Printf("   ❌ .env 文件加载失败: %v\n", err)
	} else {
		fmt.Println("   ✅ .env 文件加载成功")
	}

	// 2. 检查关键环境变量
	fmt.Println("2. 检查环境变量...")
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	fmt.Printf("   FIREBASE_PROJECT_ID: %s\n", projectID)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("   PORT: %s\n", port)

	// 3. 测试 Firebase 初始化（不导入 Firebase 包）
	fmt.Println("3. 跳过 Firebase 初始化...")
	fmt.Println("   ✅ 跳过 Firebase")

	// 4. 测试 Gin
	fmt.Println("4. 初始化 Gin...")
	r := gin.Default()
	fmt.Println("   ✅ Gin 初始化成功")

	// 5. 添加路由
	fmt.Println("5. 添加路由...")
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":              "ok",
			"message":             "调试版后端运行正常",
			"firebase_project_id": projectID,
		})
	})
	fmt.Println("   ✅ 路由添加成功")

	// 6. 启动
	fmt.Printf("6. 启动服务器在端口 %s...\n", port)
	fmt.Println("=== 调试版后端启动完成 ===")

	if err := r.Run(":" + port); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
