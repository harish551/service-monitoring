package http

import (
	"database/sql"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/harish551/service-monitoring/internal/auth"
	"github.com/harish551/service-monitoring/internal/config"
	"github.com/harish551/service-monitoring/internal/kafka"
	"github.com/harish551/service-monitoring/internal/metrics"
	"github.com/harish551/service-monitoring/internal/models"
	"github.com/harish551/service-monitoring/internal/repository"
	"github.com/harish551/service-monitoring/internal/storage"
)

type Handler struct {
	cfg      config.Config
	repo     repository.Repository
	storage  *storage.LocalStorage
	producer *kafka.Producer
}

func NewHandler(cfg config.Config, repo repository.Repository, storage *storage.LocalStorage, producer *kafka.Producer) *Handler {
	return &Handler{cfg: cfg, repo: repo, storage: storage, producer: producer}
}

func (h *Handler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	user, err := h.repo.CreateUser(req.Email, hash)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": user.ID, "email": user.Email, "created_at": user.CreatedAt})
}

func (h *Handler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.repo.GetUserByEmail(req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := auth.VerifyPassword(user.PasswordHash, req.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	token, err := auth.IssueToken(h.cfg.JWTSecret, user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *Handler) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		metrics.UploadsTotal.WithLabelValues("error").Inc()
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	userID := c.GetString("userID")
	fileID := uuid.NewString()
	path, err := h.storage.SaveOriginal(fileID, file)
	if err != nil {
		metrics.UploadsTotal.WithLabelValues("error").Inc()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := c.SaveUploadedFile(file, path); err != nil {
		metrics.UploadsTotal.WithLabelValues("error").Inc()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	record := models.FileRecord{
		ID:          fileID,
		UserID:      userID,
		FileName:    filepath.Base(file.Filename),
		MimeType:    file.Header.Get("Content-Type"),
		SizeBytes:   file.Size,
		StoragePath: path,
		Metadata:    map[string]string{},
		Thumbnails:  map[string]string{},
		CreatedAt:   time.Now().UTC(),
	}
	if err := h.repo.CreateFile(record); err != nil {
		metrics.UploadsTotal.WithLabelValues("error").Inc()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	metaEvent := models.UploadEvent{FileID: record.ID, UserID: record.UserID, StoragePath: record.StoragePath, FileName: record.FileName, MimeType: record.MimeType, SizeBytes: record.SizeBytes, JobType: "metadata"}
	if err := h.producer.PublishUpload(h.cfg.MetadataTopic, metaEvent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	thumbJobs := []models.UploadEvent{
		{FileID: record.ID, UserID: record.UserID, StoragePath: record.StoragePath, FileName: record.FileName, MimeType: record.MimeType, SizeBytes: record.SizeBytes, JobType: "thumbnail", Size: "small", TargetWidth: h.cfg.ThumbnailSmall},
		{FileID: record.ID, UserID: record.UserID, StoragePath: record.StoragePath, FileName: record.FileName, MimeType: record.MimeType, SizeBytes: record.SizeBytes, JobType: "thumbnail", Size: "medium", TargetWidth: h.cfg.ThumbnailMedium},
		{FileID: record.ID, UserID: record.UserID, StoragePath: record.StoragePath, FileName: record.FileName, MimeType: record.MimeType, SizeBytes: record.SizeBytes, JobType: "thumbnail", Size: "large", TargetWidth: h.cfg.ThumbnailLarge},
	}
	for _, job := range thumbJobs {
		if err := h.producer.PublishUpload(h.cfg.ThumbnailTopic, job); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	metrics.UploadsTotal.WithLabelValues("ok").Inc()
	c.JSON(http.StatusAccepted, record)
}

func (h *Handler) ListFiles(c *gin.Context) {
	files, err := h.repo.ListFilesByUser(c.GetString("userID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, files)
}

func (h *Handler) GetFile(c *gin.Context) {
	file, err := h.repo.GetFileForUser(c.Param("id"), c.GetString("userID"))
	if err != nil {
		if repository.IsNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, file)
}

func (h *Handler) ListThumbnails(c *gin.Context) {
	thumbs, err := h.repo.ListThumbnailsForUser(c.Param("id"), c.GetString("userID"))
	if err != nil {
		if repository.IsNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, thumbs)
}

func (h *Handler) GetThumbnail(c *gin.Context) {
	thumbs, err := h.repo.ListThumbnailsForUser(c.Param("id"), c.GetString("userID"))
	if err != nil {
		if repository.IsNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	path, exists := thumbs[c.Param("size")]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "thumbnail not found"})
		return
	}
	c.File(path)
}
