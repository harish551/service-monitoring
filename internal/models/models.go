package models

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type FileRecord struct {
	ID          string            `json:"id"`
	UserID      string            `json:"user_id,omitempty"`
	FileName    string            `json:"file_name"`
	MimeType    string            `json:"mime_type"`
	SizeBytes   int64             `json:"size_bytes"`
	StoragePath string            `json:"storage_path"`
	Width       int               `json:"width,omitempty"`
	Height      int               `json:"height,omitempty"`
	Checksum    string            `json:"checksum,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Thumbnails  map[string]string `json:"thumbnails,omitempty"`
}

type UploadEvent struct {
	FileID      string `json:"file_id"`
	UserID      string `json:"user_id,omitempty"`
	StoragePath string `json:"storage_path"`
	FileName    string `json:"file_name"`
	MimeType    string `json:"mime_type"`
	SizeBytes   int64  `json:"size_bytes"`
	JobType     string `json:"job_type,omitempty"`
	Size        string `json:"size,omitempty"`
	TargetWidth int    `json:"target_width,omitempty"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
