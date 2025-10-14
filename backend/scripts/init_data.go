package main

import (
	"context"
	"log"
	"os"
	"time"

	"portfolio-backend/internal/models"
	fbcli "portfolio-backend/pkg/firebase"

	"github.com/joho/godotenv"

	"cloud.google.com/go/firestore"
)

func main() {
	ctx := context.Background()
	log.Println("Starting data initialization...")

	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found: %v", err)
	} else {
		log.Println(".env file loaded successfully")
	}

	// 检查关键环境变量
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		log.Fatal("FIREBASE_PROJECT_ID environment variable is not set")
	}
	log.Printf("Using Firebase project ID: %s", projectID)

	// 初始化 Firebase
	fbApp, err := fbcli.NewApp(ctx)
	if err != nil {
		log.Fatal("Firebase init failed:", err)
	}
	log.Println("Firebase app initialized successfully")

	fsClient, err := fbApp.Firestore(ctx)
	if err != nil {
		log.Fatal("Firestore init failed:", err)
	}
	defer fsClient.Close()
	log.Println("Firestore client initialized successfully")

	// 创建测试数据
	initProfile(ctx, fsClient)
	initProjects(ctx, fsClient)

	log.Println("Data initialization completed successfully!")
}

func initProfile(ctx context.Context, client *firestore.Client) {
	profile := models.Profile{
		ID:     "me",
		Name:   "John Doe",
		Title:  "Full Stack Developer",
		Bio:    "Passionate developer with expertise in modern web technologies. I love creating beautiful, functional applications that solve real-world problems.",
		Skills: []string{"TypeScript", "React", "Next.js", "Node.js", "Go", "PostgreSQL", "Docker", "Firebase", "Milvus"},
		SocialLinks: map[string]string{
			"github":   "https://github.com/johndoe",
			"linkedin": "https://linkedin.com/in/johndoe",
			"email":    "mailto:john@example.com",
		},
		Avatar: "https://images.unsplash.com/photo-1472099645785-5658abf4ff4e?w=150",
	}

	_, err := client.Collection("profile").Doc("me").Set(ctx, profile)
	if err != nil {
		log.Printf("Error creating profile: %v", err)
	} else {
		log.Println("Profile created successfully")
	}
}

func initProjects(ctx context.Context, client *firestore.Client) {
	projects := []models.Project{
		{
			ID:           "1",
			Title:        "E-Commerce Platform",
			Description:  "A full-stack e-commerce solution built with Next.js and Node.js",
			Technologies: []string{"Next.js", "TypeScript", "Node.js", "PostgreSQL", "Stripe", "Tailwind CSS"},
			Images:       []string{"https://images.unsplash.com/photo-1556742049-0cfed4f6a45d?w=500"},
			GithubURL:    "https://github.com/johndoe/ecommerce",
			LiveURL:      "https://ecommerce-demo.com",
			Featured:     true,
			CreatedAt:    time.Now().AddDate(0, -2, 0),
			UpdatedAt:    time.Now().AddDate(0, -1, 0),
		},
		{
			ID:           "2",
			Title:        "Task Management App",
			Description:  "A collaborative task management application with real-time updates",
			Technologies: []string{"React", "Socket.io", "Express", "MongoDB", "Material-UI"},
			Images:       []string{"https://images.unsplash.com/photo-1611224923853-80b023f02d71?w=500"},
			GithubURL:    "https://github.com/johndoe/taskmanager",
			Featured:     true,
			CreatedAt:    time.Now().AddDate(0, -1, -15),
			UpdatedAt:    time.Now().AddDate(0, 0, -10),
		},
		{
			ID:           "3",
			Title:        "Weather Dashboard",
			Description:  "A responsive weather dashboard with location-based forecasts",
			Technologies: []string{"Vue.js", "Chart.js", "OpenWeather API", "Vuetify"},
			Images:       []string{"https://images.unsplash.com/photo-1504608524841-42fe6f032b4b?w=500"},
			LiveURL:      "https://weather-demo.com",
			Featured:     false,
			CreatedAt:    time.Now().AddDate(0, 0, -20),
			UpdatedAt:    time.Now().AddDate(0, 0, -5),
		},
		{
			ID:           "4",
			Title:        "AI-Powered Portfolio",
			Description:  "This very portfolio website with AI-powered search and recommendations",
			Technologies: []string{"Next.js", "TypeScript", "Go", "Firebase", "Milvus", "Tailwind CSS"},
			Images:       []string{"https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=500"},
			GithubURL:    "https://github.com/johndoe/portfolio",
			LiveURL:      "https://johndoe.dev",
			Featured:     true,
			CreatedAt:    time.Now().AddDate(0, 0, -10),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           "5",
			Title:        "Mobile Banking App",
			Description:  "Secure mobile banking application with biometric authentication",
			Technologies: []string{"React Native", "Node.js", "PostgreSQL", "JWT", "Biometric Auth"},
			Images:       []string{"https://images.unsplash.com/photo-1563013544-824ae1b704d3?w=500"},
			GithubURL:    "https://github.com/johndoe/banking-app",
			Featured:     false,
			CreatedAt:    time.Now().AddDate(0, -3, 0),
			UpdatedAt:    time.Now().AddDate(0, -2, 0),
		},
	}

	for _, project := range projects {
		_, err := client.Collection("projects").Doc(project.ID).Set(ctx, project)
		if err != nil {
			log.Printf("Error creating project %s: %v", project.Title, err)
		} else {
			log.Printf("Project '%s' created successfully", project.Title)
		}
	}
}
