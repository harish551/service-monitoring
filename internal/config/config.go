package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppName         string
	HTTPPort        string
	JWTSecret       string
	StorageRoot     string
	KafkaBrokers    []string
	MetadataTopic   string
	ThumbnailTopic  string
	PostgresDSN     string
	KafkaGroupID    string
	ThumbnailSmall  int
	ThumbnailMedium int
	ThumbnailLarge  int
}

func Load() Config {
	return Config{
		AppName:         getenv("APP_NAME", "service-monitoring"),
		HTTPPort:        getenv("HTTP_PORT", "8080"),
		JWTSecret:       getenv("JWT_SECRET", "change-me"),
		StorageRoot:     getenv("STORAGE_ROOT", "./storage"),
		KafkaBrokers:    splitCSV(getenv("KAFKA_BROKERS", "localhost:9092")),
		MetadataTopic:   getenv("KAFKA_TOPIC_METADATA", "metadata"),
		ThumbnailTopic:  getenv("KAFKA_TOPIC_THUMBNAIL", "thumbnail-generation"),
		PostgresDSN:     getenv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/service_monitoring?sslmode=disable"),
		KafkaGroupID:    getenv("KAFKA_GROUP_ID", "service-monitoring"),
		ThumbnailSmall:  getenvInt("THUMBNAIL_SMALL", 200),
		ThumbnailMedium: getenvInt("THUMBNAIL_MEDIUM", 500),
		ThumbnailLarge:  getenvInt("THUMBNAIL_LARGE", 900),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
