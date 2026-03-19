package repository

import "github.com/harish551/service-monitoring/internal/models"

type MemoryRepository struct {
	Files map[string]models.FileRecord
	Users map[string]models.User
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		Files: map[string]models.FileRecord{},
		Users: map[string]models.User{},
	}
}

func (r *MemoryRepository) SaveFile(file models.FileRecord) {
	r.Files[file.ID] = file
}

func (r *MemoryRepository) GetFile(id string) (models.FileRecord, bool) {
	f, ok := r.Files[id]
	return f, ok
}

func (r *MemoryRepository) ListFiles() []models.FileRecord {
	result := make([]models.FileRecord, 0, len(r.Files))
	for _, f := range r.Files {
		result = append(result, f)
	}
	return result
}
