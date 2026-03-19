package workers

import (
	"context"
	"encoding/json"
	"log"

	"github.com/IBM/sarama"
	"github.com/harish551/service-monitoring/internal/config"
	"github.com/harish551/service-monitoring/internal/models"
	"github.com/harish551/service-monitoring/internal/repository"
	"github.com/harish551/service-monitoring/internal/storage"
)

type EventHandler func(context.Context, models.UploadEvent) error

type WorkerRuntime struct {
	cfg     config.Config
	store   *storage.LocalStorage
	repo    *repository.PostgresRepository
	groupID string
}

func newRuntime() (*WorkerRuntime, error) {
	cfg := config.Load()
	store := storage.NewLocalStorage(cfg.StorageRoot)
	if err := store.EnsureLayout(); err != nil {
		return nil, err
	}
	repo, err := repository.NewPostgresRepository(cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}
	return &WorkerRuntime{cfg: cfg, store: store, repo: repo, groupID: cfg.KafkaGroupID}, nil
}

type consumerHandler struct {
	onEvent EventHandler
}

func (h *consumerHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *consumerHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }
func (h *consumerHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var event models.UploadEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("decode error: %v", err)
			sess.MarkMessage(msg, "decode_error")
			continue
		}
		if err := h.onEvent(sess.Context(), event); err != nil {
			log.Printf("worker error: %v", err)
			continue
		}
		sess.MarkMessage(msg, "ok")
	}
	return nil
}
