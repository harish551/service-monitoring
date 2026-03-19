package main

import (
	"log"

	"github.com/harish551/service-monitoring/internal/workers"
)

func main() {
	worker, err := workers.NewMetadataWorker()
	if err != nil {
		log.Fatal(err)
	}

	if err := worker.Run(); err != nil {
		log.Fatal(err)
	}
}
