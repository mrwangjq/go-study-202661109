package model

import "time"

// User 表示 API 中的用户资源。
type User struct {
	ID        string    `json:"id" example:"user_1"`
	Name      string    `json:"name" example:"Alice"`
	Email     string    `json:"email" example:"alice@example.com"`
	CreatedAt time.Time `json:"created_at" example:"2026-12-14T13:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-12-14T13:00:00Z"`
}
