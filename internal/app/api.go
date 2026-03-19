package app

import (
	"fmt"

	"github.com/gin-gonic/gin"
	apphttp "github.com/harish551/service-monitoring/internal/http"
	"github.com/harish551/service-monitoring/internal/config"
	"github.com/harish551/service-monitoring/internal/kafka"
	"github.com/harish551/service-monitoring/internal/metrics"
	"github.com/harish551/service-monitoring/internal/repository"
	"github.com/harish551/service-monitoring/internal/storage"
)

type APIApplication struct {
	cfg    config.Config
	router interface{ Run(...string) error }
}

func NewAPIApplication() (*APIApplication, error) {
	cfg := config.Load()
	gin.SetMode(gin.ReleaseMode)
	metrics.MustRegister()

	store := storage.NewLocalStorage(cfg.StorageRoot)
	if err := store.EnsureLayout(); err != nil {
		return nil, err
	}

	repo, err := repository.NewPostgresRepository(cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}
	if err := repo.Migrate(); err != nil {
		return nil, err
	}

	producer, err := kafka.NewProducer(cfg.KafkaBrokers)
	if err != nil {
		return nil, err
	}

	handler := apphttp.NewHandler(cfg, repo, store, producer)
	router := apphttp.NewRouter(handler)
	router.SetTrustedProxies(nil)

	return &APIApplication{cfg: cfg, router: router}, nil
}

func (a *APIApplication) Run() error {
	return a.router.Run(fmt.Sprintf(":%s", a.cfg.HTTPPort))
}
