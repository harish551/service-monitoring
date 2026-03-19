package main

import (
	"log"

	"github.com/harish551/service-monitoring/internal/workers"
)

func main() {
	worker, err := workers.NewThumbnailWorker()
	if err != nil {
		log.Fatal(err)
	}

	if err := worker.Run(); err != nil {
		log.Fatal(err)
	}
}
