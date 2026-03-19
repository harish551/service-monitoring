setup:
	go mod tidy

run-api:
	go run ./cmd/api

run-metadata:
	go run ./cmd/metadata-consumer

run-thumbnail:
	go run ./cmd/thumbnail-consumer

up:
	docker compose -f deployments/docker-compose.yml up --build

down:
	docker compose -f deployments/docker-compose.yml down
