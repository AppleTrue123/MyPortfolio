package services

import (
	"strings"
	"time"

	"portfolio-backend/internal/models"
)

type ProjectService struct {
	projects []models.Project
}

func NewProjectService() *ProjectService {
	// 初始化一些示例数据，后续可替换为 Firebase/Milvus 数据
	now := time.Now()
	demo := []models.Project{
		{
			ID:           "project-1",
			Title:        "个人网站",
			Description:  "使用 Next.js、TypeScript 和 Go 构建的个人作品集网站",
			Technologies: []string{"Next.js", "TypeScript", "Go", "Tailwind"},
			Images:       []string{},
			GithubURL:    "https://github.com/your/repo1",
			LiveURL:      "",
			Featured:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:           "project-2",
			Title:        "后端API服务",
			Description:  "使用 Gin 实现的轻量级REST API",
			Technologies: []string{"Go", "Gin"},
			Images:       []string{},
			GithubURL:    "https://github.com/your/repo2",
			LiveURL:      "",
			Featured:     false,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}

	return &ProjectService{projects: demo}
}

func (s *ProjectService) GetProjects(page, limit int) (items []models.Project, total int) {
	total = len(s.projects)
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * limit
	if start >= total {
		return []models.Project{}, total
	}
	end := start + limit
	if end > total {
		end = total
	}
	return s.projects[start:end], total
}

func (s *ProjectService) GetProject(id string) (*models.Project, bool) {
	for i := range s.projects {
		if s.projects[i].ID == id {
			return &s.projects[i], true
		}
	}
	return nil, false
}

func (s *ProjectService) GetFeatured() []models.Project {
	var res []models.Project
	for _, p := range s.projects {
		if p.Featured {
			res = append(res, p)
		}
	}
	return res
}

func (s *ProjectService) Search(query string) []models.Project {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return []models.Project{}
	}
	var res []models.Project
	for _, p := range s.projects {
		if strings.Contains(strings.ToLower(p.Title), q) ||
			strings.Contains(strings.ToLower(p.Description), q) {
			res = append(res, p)
		}
	}
	return res
}
