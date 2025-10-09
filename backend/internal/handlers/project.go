package handlers

import (
	"net/http"

	"portfolio-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// GetProjects 获取所有项目
func GetProjects(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: 实现获取项目列表逻辑
		c.JSON(http.StatusOK, gin.H{"projects": []interface{}{}})
	}
}

// GetProject 获取单个项目
func GetProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		// TODO: 实现获取单个项目逻辑
		c.JSON(http.StatusOK, gin.H{"id": id, "message": "Project not implemented yet"})
	}
}

// CreateProject 创建项目
func CreateProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: 实现创建项目逻辑
		c.JSON(http.StatusCreated, gin.H{"message": "Project creation not implemented yet"})
	}
}

// UpdateProject 更新项目
func UpdateProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		// TODO: 实现更新项目逻辑
		c.JSON(http.StatusOK, gin.H{"id": id, "message": "Project update not implemented yet"})
	}
}

// DeleteProject 删除项目
func DeleteProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		// TODO: 实现删除项目逻辑
		c.JSON(http.StatusOK, gin.H{"id": id, "message": "Project deletion not implemented yet"})
	}
}
