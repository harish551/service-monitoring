package workers

import (
	"context"
	"log"

	"github.com/IBM/sarama"
	"github.com/harish551/service-monitoring/internal/metrics"
	"github.com/harish551/service-monitoring/internal/models"
)

type MetadataWorker struct{ *WorkerRuntime }

func NewMetadataWorker() (*MetadataWorker, error) {
	rt, err := newRuntime()
	if err != nil {
		return nil, err
	}
	return &MetadataWorker{WorkerRuntime: rt}, nil
}

func (w *MetadataWorker) Run() error {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_6_0_0
	cfg.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	group, err := sarama.NewConsumerGroup(w.cfg.KafkaBrokers, w.groupID+"-metadata", cfg)
	if err != nil {
		return err
	}
	defer group.Close()

	h := &consumerHandler{onEvent: w.process}
	for {
		if err := group.Consume(context.Background(), []string{w.cfg.MetadataTopic}, h); err != nil {
			return err
		}
		log.Printf("metadata consumer loop restarted")
	}
}

func (w *MetadataWorker) process(ctx context.Context, event models.UploadEvent) error {
	_ = ctx
	width, height, checksum, meta, err := w.store.ExtractMetadata(event.StoragePath)
	if err != nil {
		metrics.KafkaEventsTotal.WithLabelValues(w.cfg.MetadataTopic, "consumer", "error").Inc()
		return err
	}
	meta["mime_type"] = event.MimeType
	if err := w.repo.UpdateFileMetadata(event.FileID, width, height, checksum, meta); err != nil {
		metrics.KafkaEventsTotal.WithLabelValues(w.cfg.MetadataTopic, "consumer", "error").Inc()
		return err
	}
	metrics.KafkaEventsTotal.WithLabelValues(w.cfg.MetadataTopic, "consumer", "ok").Inc()
	return nil
}
