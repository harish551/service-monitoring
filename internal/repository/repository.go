package repository

import "github.com/harish551/service-monitoring/internal/models"

type Repository interface {
	CreateUser(email, passwordHash string) (models.User, error)
	GetUserByEmail(email string) (models.User, error)
	CreateFile(file models.FileRecord) error
	GetFile(id string) (models.FileRecord, error)
	GetFileForUser(id, userID string) (models.FileRecord, error)
	ListFilesByUser(userID string) ([]models.FileRecord, error)
	UpdateFileMetadata(id string, width, height int, checksum string, metadata map[string]string) error
	UpsertThumbnail(fileID, size, path string) error
	ListThumbnails(fileID string) (map[string]string, error)
	ListThumbnailsForUser(fileID, userID string) (map[string]string, error)
}
