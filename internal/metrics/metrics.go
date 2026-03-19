package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	UploadsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "service_monitoring_uploads_total",
		Help: "Number of uploads received",
	}, []string{"status"})

	KafkaEventsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "service_monitoring_kafka_events_total",
		Help: "Kafka events published/consumed",
	}, []string{"topic", "direction", "status"})

	ThumbnailJobsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "service_monitoring_thumbnail_jobs_total",
		Help: "Thumbnail jobs processed",
	}, []string{"size", "status"})
)

func MustRegister() {
	prometheus.MustRegister(UploadsTotal, KafkaEventsTotal, ThumbnailJobsTotal)
}
