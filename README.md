# service-monitoring

Production-oriented Go + Gin image upload service with Kafka-driven post-processing, Postgres persistence, and an observability stack.

## What it does

- Registers and authenticates users with JWT
- Accepts image uploads over HTTP
- Stores originals on local disk (`storage/`) with a clear migration path to S3 later
- Publishes Kafka events after upload completes
- Extracts image metadata asynchronously
- Generates `small`, `medium`, and `large` thumbnails asynchronously
- Persists users, files, metadata, and thumbnail paths in Postgres
- Exposes Prometheus metrics and ships with Grafana/Prometheus/exporters

## Current API

### Auth
- `POST /auth/register`
- `POST /auth/login`

### Files
All file endpoints require `Authorization: Bearer <jwt>`.

- `POST /files`
- `GET /files`
- `GET /files/:id`
- `GET /files/:id/thumbnails`
- `GET /files/:id/thumbnails/:size`

## Security / access behavior

- JWT required for all `/files*` routes
- file listing is scoped to the authenticated user
- file fetch is scoped to the authenticated user
- thumbnail listing/download is scoped to the authenticated user

## Event flow

1. User uploads image through API
2. API stores original file on local disk
3. API publishes one metadata job to Kafka
4. API publishes three thumbnail jobs to Kafka (`small`, `medium`, `large`)
5. Metadata worker extracts width, height, checksum, format, mime details
6. Thumbnail workers generate image sizes independently
7. Results are persisted in Postgres and exposed via API

## Worker model

- Multiple metadata workers can run in the same consumer group
- Multiple thumbnail workers can run in the same consumer group
- Thumbnail jobs are split per size, so a single file can fan out into parallel work

## Observability

Included services:
- Prometheus
- Grafana
- Node Exporter
- Kafka Exporter
- Postgres Exporter

App metrics:
- request count
- request latency
- upload counters
- Kafka producer/consumer counters
- thumbnail job counters

## Local run with Docker Compose

From project root:

```bash
docker compose -f deployments/docker-compose.yml up --build
```

Detached:

```bash
docker compose -f deployments/docker-compose.yml up --build -d
```

Stop:

```bash
docker compose -f deployments/docker-compose.yml down
```

Reset volumes too:

```bash
docker compose -f deployments/docker-compose.yml down -v
```

## Endpoints

- API: `http://localhost:8080`
- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000`
- Kafka external listener: `localhost:9092`
- Postgres: `localhost:5432`

## Production notes

Before real deployment, change at least these values:

- `JWT_SECRET`
- `POSTGRES_PASSWORD`
- `GRAFANA_ADMIN_PASSWORD`

Recommended next production improvements:

- move storage from local disk to S3-compatible object storage
- put API behind TLS/reverse proxy
- add structured request logging
- add topic bootstrap/init step instead of relying only on auto-create
- add DB migrations tool (`golang-migrate` or similar)
- add refresh tokens / token rotation if auth grows beyond internal use

## Smoke-tested flow

Verified successfully:
- register
- login
- upload image
- metadata extraction
- thumbnail generation
- fetch file
- fetch thumbnail list
- download thumbnail bytes
