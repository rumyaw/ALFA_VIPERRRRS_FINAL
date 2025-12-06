package models

import "time"

type User struct {
	ID             string    `json:"id"`
	Login          string    `json:"login"`           // Уникальный логин для входа (не меняется)
	Username       string    `json:"username"`       // Имя для обращения бота (можно менять)
	PasswordHash   string    `json:"-"`
	BusinessName   string    `json:"business_name"`
	Specialization string    `json:"specialization"`
	AvatarPath     string    `json:"avatar_path"`    // Путь к аватару
	CreatedAt      time.Time `json:"created_at"`
}

type File struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	Filename         string    `json:"filename"`
	FilePath         string    `json:"file_path"`
	FileType         string    `json:"file_type"`
	FileSize         int64     `json:"file_size"`
	Deleted          int       `json:"deleted"` // 0 = не удален, 1 = удален
	ImageDescription string    `json:"image_description"` // Описание изображения от llama3.2-vision:11b
	UploadedAt       time.Time `json:"uploaded_at"`
}

type Chat struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Message struct {
	ID        string    `json:"id"`
	ChatID    string    `json:"chat_id"`
	UserID    string    `json:"user_id"`
	Message   string    `json:"message"`
	Response  string    `json:"response"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Login          string `json:"login" binding:"required"`           // Уникальный логин для входа
	Username       string `json:"username" binding:"required"`        // Имя для обращения бота
	Password       string `json:"password" binding:"required,min=6"`
	BusinessName   string `json:"business_name" binding:"required"`
	Specialization string `json:"specialization" binding:"required"`
}

type LoginRequest struct {
	Login    string `json:"login" binding:"required"`    // Вход по login, а не username
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	Username       string `json:"username"`       // Можно менять
	BusinessName   string `json:"business_name"` // Можно менять
	Specialization string `json:"specialization"` // Можно менять
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type ChatRequest struct {
	Message  string `json:"message" binding:"required"`
	Category string `json:"category"`
	ChatID   string `json:"chat_id"`
}

type CreateChatRequest struct {
	Title string `json:"title"`
}

