package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("=== 简单 Firebase 测试 ===")

	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		fmt.Printf("❌ .env 文件加载失败: %v\n", err)
	} else {
		fmt.Println("✅ .env 文件加载成功")
	}

	// 检查环境变量
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	fmt.Printf("FIREBASE_PROJECT_ID: %s\n", projectID)

	privateKey := os.Getenv("FIREBASE_PRIVATE_KEY")
	if privateKey == "" {
		fmt.Println("❌ FIREBASE_PRIVATE_KEY 未设置")
	} else {
		fmt.Printf("✅ FIREBASE_PRIVATE_KEY 已设置 (长度: %d)\n", len(privateKey))
	}

	clientEmail := os.Getenv("FIREBASE_CLIENT_EMAIL")
	fmt.Printf("FIREBASE_CLIENT_EMAIL: %s\n", clientEmail)

	fmt.Println("=== 测试完成 ===")
}
