package models

// Profile 个人资料模型
type Profile struct {
	ID          string            `json:"id" firestore:"id"`
	Name        string            `json:"name" firestore:"name"`
	Title       string            `json:"title" firestore:"title"`
	Bio         string            `json:"bio" firestore:"bio"`
	Skills      []string          `json:"skills" firestore:"skills"`
	SocialLinks map[string]string `json:"socialLinks" firestore:"socialLinks"`
	Avatar      string            `json:"avatar" firestore:"avatar"`
}

// UpdateProfileRequest 更新个人资料请求
type UpdateProfileRequest struct {
	Name        *string           `json:"name,omitempty"`
	Title       *string           `json:"title,omitempty"`
	Bio         *string           `json:"bio,omitempty"`
	Skills      []string          `json:"skills,omitempty"`
	SocialLinks map[string]string `json:"socialLinks,omitempty"`
	Avatar      *string           `json:"avatar,omitempty"`
}
