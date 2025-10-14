package main

import (
	"context"
	"log"
	"os"

	fbcli "portfolio-backend/pkg/firebase"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()
	
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found: %v", err)
	} else {
		log.Println(".env file loaded successfully")
	}
	
	// 检查环境变量
	log.Println("Checking environment variables...")
	log.Printf("FIREBASE_PROJECT_ID: %s", os.Getenv("FIREBASE_PROJECT_ID"))
	log.Printf("FIREBASE_CLIENT_EMAIL: %s", os.Getenv("FIREBASE_CLIENT_EMAIL"))
	
	// 初始化 Firebase
	log.Println("Initializing Firebase...")
	fbApp, err := fbcli.NewApp(ctx)
	if err != nil {
		log.Printf("Firebase init failed: %v", err)
		return
	}
	log.Println("Firebase app initialized successfully!")

	// 测试 Firestore 连接
	fsClient, err := fbApp.Firestore(ctx)
	if err != nil {
		log.Printf("Firestore init failed: %v", err)
		return
	}
	defer fsClient.Close()
	log.Println("Firestore client initialized successfully!")

	// 测试写入
	_, err = fsClient.Collection("test").Doc("test").Set(ctx, map[string]interface{}{
		"message": "Hello from Go!",
		"timestamp": "2024-01-01",
	})
	if err != nil {
		log.Printf("Test write failed: %v", err)
		return
	}
	log.Println("Test data written successfully!")
}
