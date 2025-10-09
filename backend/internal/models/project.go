package models

import "time"

// Project 项目模型
type Project struct {
	ID           string    `json:"id" firestore:"id"`
	Title        string    `json:"title" firestore:"title"`
	Description  string    `json:"description" firestore:"description"`
	Technologies []string  `json:"technologies" firestore:"technologies"`
	Images       []string  `json:"images" firestore:"images"`
	GithubURL    string    `json:"githubUrl" firestore:"githubUrl"`
	LiveURL      string    `json:"liveUrl" firestore:"liveUrl"`
	Featured     bool      `json:"featured" firestore:"featured"`
	CreatedAt    time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt" firestore:"updatedAt"`
}

// CreateProjectRequest 创建项目请求
type CreateProjectRequest struct {
	Title        string   `json:"title" binding:"required"`
	Description  string   `json:"description" binding:"required"`
	Technologies []string `json:"technologies"`
	Images       []string `json:"images"`
	GithubURL    string   `json:"githubUrl"`
	LiveURL      string   `json:"liveUrl"`
	Featured     bool     `json:"featured"`
}

// UpdateProjectRequest 更新项目请求
type UpdateProjectRequest struct {
	Title        *string  `json:"title,omitempty"`
	Description  *string  `json:"description,omitempty"`
	Technologies []string `json:"technologies,omitempty"`
	Images       []string `json:"images,omitempty"`
	GithubURL    *string  `json:"githubUrl,omitempty"`
	LiveURL      *string  `json:"liveUrl,omitempty"`
	Featured     *bool    `json:"featured,omitempty"`
}
