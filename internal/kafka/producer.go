package kafka

import (
	"encoding/json"

	"github.com/IBM/sarama"
	"github.com/harish551/service-monitoring/internal/metrics"
	"github.com/harish551/service-monitoring/internal/models"
)

type Producer struct {
	client sarama.SyncProducer
}

func NewProducer(brokers []string) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_6_0_0
	cfg.Producer.Return.Successes = true
	client, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}
	return &Producer{client: client}, nil
}

func (p *Producer) PublishUpload(topic string, event models.UploadEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		metrics.KafkaEventsTotal.WithLabelValues(topic, "producer", "error").Inc()
		return err
	}
	_, _, err = p.client.SendMessage(&sarama.ProducerMessage{Topic: topic, Key: sarama.StringEncoder(event.FileID), Value: sarama.ByteEncoder(payload)})
	if err != nil {
		metrics.KafkaEventsTotal.WithLabelValues(topic, "producer", "error").Inc()
		return err
	}
	metrics.KafkaEventsTotal.WithLabelValues(topic, "producer", "ok").Inc()
	return nil
}

func (p *Producer) Close() error { return p.client.Close() }
