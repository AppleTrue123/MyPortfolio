package main

import (
	"context"
	"fmt"
	"os"
	"time"

	fbcli "portfolio-backend/pkg/firebase"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("=== Firebase 调试 ===")

	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		fmt.Printf("❌ .env 文件加载失败: %v\n", err)
	} else {
		fmt.Println("✅ .env 文件加载成功")
	}

	// 检查环境变量
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	fmt.Printf("FIREBASE_PROJECT_ID: %s\n", projectID)

	if projectID == "" {
		fmt.Println("❌ FIREBASE_PROJECT_ID 未设置")
		return
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("正在初始化 Firebase...")
	start := time.Now()

	fbApp, err := fbcli.NewApp(ctx)
	if err != nil {
		fmt.Printf("❌ Firebase 初始化失败: %v\n", err)
		return
	}

	elapsed := time.Since(start)
	fmt.Printf("✅ Firebase 初始化成功，耗时: %v\n", elapsed)

	// 测试 Firestore
	fmt.Println("正在初始化 Firestore...")
	start = time.Now()

	fsClient, err := fbApp.Firestore(ctx)
	if err != nil {
		fmt.Printf("❌ Firestore 初始化失败: %v\n", err)
		return
	}
	defer fsClient.Close()

	elapsed = time.Since(start)
	fmt.Printf("✅ Firestore 初始化成功，耗时: %v\n", elapsed)

	// 测试读取数据
	fmt.Println("正在测试读取数据...")
	start = time.Now()

	// 测试读取 profile
	doc, err := fsClient.Collection("profile").Doc("me").Get(ctx)
	if err != nil {
		fmt.Printf("❌ 读取 profile 失败: %v\n", err)
		return
	}

	elapsed = time.Since(start)
	fmt.Printf("✅ 读取 profile 成功，耗时: %v\n", elapsed)
	fmt.Printf("Profile 数据: %v\n", doc.Data())

	fmt.Println("=== Firebase 调试完成 ===")
}
