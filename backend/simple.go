package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Hello from Go!")
	log.Println("This is a log message")
	
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found: %v", err)
	} else {
		log.Println(".env file loaded successfully")
	}
	
	// 检查环境变量
	fmt.Printf("PORT: %s\n", os.Getenv("PORT"))
	fmt.Printf("FIREBASE_PROJECT_ID: %s\n", os.Getenv("FIREBASE_PROJECT_ID"))
}
