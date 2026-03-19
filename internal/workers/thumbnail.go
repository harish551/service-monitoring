package workers

import (
	"context"
	"log"

	"github.com/IBM/sarama"
	"github.com/harish551/service-monitoring/internal/metrics"
	"github.com/harish551/service-monitoring/internal/models"
)

type ThumbnailWorker struct{ *WorkerRuntime }

func NewThumbnailWorker() (*ThumbnailWorker, error) {
	rt, err := newRuntime()
	if err != nil {
		return nil, err
	}
	return &ThumbnailWorker{WorkerRuntime: rt}, nil
}

func (w *ThumbnailWorker) Run() error {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_6_0_0
	cfg.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	group, err := sarama.NewConsumerGroup(w.cfg.KafkaBrokers, w.groupID+"-thumbnail", cfg)
	if err != nil {
		return err
	}
	defer group.Close()

	h := &consumerHandler{onEvent: w.process}
	for {
		if err := group.Consume(context.Background(), []string{w.cfg.ThumbnailTopic}, h); err != nil {
			return err
		}
		log.Printf("thumbnail consumer loop restarted")
	}
}

func (w *ThumbnailWorker) process(ctx context.Context, event models.UploadEvent) error {
	_ = ctx
	size := event.Size
	if size == "" {
		size = "medium"
	}
	width := event.TargetWidth
	if width <= 0 {
		switch size {
		case "small":
			width = w.cfg.ThumbnailSmall
		case "large":
			width = w.cfg.ThumbnailLarge
		default:
			size = "medium"
			width = w.cfg.ThumbnailMedium
		}
	}
	path := w.store.ThumbnailPath(event.FileID, size)
	if err := w.store.GenerateThumbnail(event.StoragePath, path, width); err != nil {
		metrics.ThumbnailJobsTotal.WithLabelValues(size, "error").Inc()
		metrics.KafkaEventsTotal.WithLabelValues(w.cfg.ThumbnailTopic, "consumer", "error").Inc()
		return err
	}
	if err := w.repo.UpsertThumbnail(event.FileID, size, path); err != nil {
		metrics.ThumbnailJobsTotal.WithLabelValues(size, "error").Inc()
		metrics.KafkaEventsTotal.WithLabelValues(w.cfg.ThumbnailTopic, "consumer", "error").Inc()
		return err
	}
	metrics.ThumbnailJobsTotal.WithLabelValues(size, "ok").Inc()
	metrics.KafkaEventsTotal.WithLabelValues(w.cfg.ThumbnailTopic, "consumer", "ok").Inc()
	return nil
}
